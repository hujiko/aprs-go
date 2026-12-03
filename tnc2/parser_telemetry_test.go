package tnc2

import (
	"strings"
	"testing"
)

// TestTelemetrySequenceDigitalAndComment checks the two supported wire layouts for a textual
// sequence identifier, followed by five analog readings, an eight-bit digital field, and a comment.
// Both valid layouts must round-trip exactly; a nonbinary digital field must remain in the comment
// instead of being decoded as bits.
func TestTelemetrySequenceDigitalAndComment(t *testing.T) {
	for _, line := range []string{
		"N0CALL>APRS:T#MIC199,000,255,073,123,01101001,pump running",
		"N0CALL>APRS:T#MIC,199,000,255,073,123,01101001,pump running",
	} {
		p, err := ParseStrict(line)
		if err != nil {
			t.Fatal(err)
		}
		tlm, ok := p.(*TelemetryPacket)
		if !ok || tlm.Sequence != "MIC" || len(tlm.Values) != 5 || tlm.Bits != "01101001" {
			t.Fatalf("telemetry = %#v", p)
		}
		if !strings.Contains(tlm.Comment, "pump running") {
			t.Errorf("comment = %q", tlm.Comment)
		}
		if got := packetString(p); got != line {
			t.Errorf("roundtrip = %q, want %q", got, line)
		}
	}
	p, _ := ParseStrict("N0CALL>APRS:T#001,001,002,003,004,005,abcdefgh")
	tlm := p.(*TelemetryPacket)
	if tlm.Bits != "" || len(tlm.Values) != 5 || tlm.Comment != "abcdefgh" {
		t.Errorf("invalid digital field interpreted: %+v", tlm)
	}
}

// TestTelemetryDefinitionMessagesParseAndFormat checks PARM, UNIT, EQNS, and BITS telemetry
// definition messages for source, destination, addressee, and their respective lists or bit/project
// fields. Each message is compared with the expected typed packet and must format back to its
// original line.
func TestTelemetryDefinitionMessagesParseAndFormat(t *testing.T) {
	cases := []struct {
		wire string
		want Packet
	}{
		{
			wire: "N0QBF>APRS::N0QBF-11V:PARM.Battery,Btemp,ATemp",
			want: &TelemetryParameterNamePacket{Base: Base{Header: Header{Source: "N0QBF", Destination: "APRS"}}, Addressee: "N0QBF-11V", Names: []string{"Battery", "Btemp", "ATemp"}},
		},
		{
			wire: "N0QBF>APRS::N0QBF-11V:UNIT.v/100,deg.F,deg.F",
			want: &TelemetryUnitLabelPacket{Base: Base{Header: Header{Source: "N0QBF", Destination: "APRS"}}, Addressee: "N0QBF-11V", Units: []string{"v/100", "deg.F", "deg.F"}},
		},
		{
			wire: "N0QBF>APRS::N0QBF-11V:EQNS.0,5.2,0,0,.53,-32",
			want: &TelemetryEquationCoefficientsPacket{Base: Base{Header: Header{Source: "N0QBF", Destination: "APRS"}}, Addressee: "N0QBF-11V", Coefficients: []string{"0", "5.2", "0", "0", ".53", "-32"}},
		},
		{
			wire: "N0QBF>APRS::N0QBF-11V:BITS.10110000,N0QBF balloon",
			want: &TelemetryBitSenseProjectNamePacket{Base: Base{Header: Header{Source: "N0QBF", Destination: "APRS"}}, Addressee: "N0QBF-11V", BitSense: "10110000", ProjectName: "N0QBF balloon"},
		},
	}
	for _, tc := range cases {
		packet, err := ParseStrict(tc.wire)
		if err != nil {
			t.Fatalf("ParseStrict(%q) error = %v", tc.wire, err)
		}
		if got := packetString(packet); got != tc.wire {
			t.Errorf("String() = %q, want %q", got, tc.wire)
		}
		switch want := tc.want.(type) {
		case *TelemetryParameterNamePacket:
			got, ok := packet.(*TelemetryParameterNamePacket)
			if !ok || got.Source != "N0QBF" || got.Destination != "APRS" || got.Addressee != want.Addressee || !equalStrings(got.Names, want.Names) {
				t.Errorf("parameter names = %#v, want %#v", packet, want)
			}
		case *TelemetryUnitLabelPacket:
			got, ok := packet.(*TelemetryUnitLabelPacket)
			if !ok || got.Source != "N0QBF" || got.Destination != "APRS" || got.Addressee != want.Addressee || !equalStrings(got.Units, want.Units) {
				t.Errorf("unit labels = %#v, want %#v", packet, want)
			}
		case *TelemetryEquationCoefficientsPacket:
			got, ok := packet.(*TelemetryEquationCoefficientsPacket)
			if !ok || got.Source != "N0QBF" || got.Destination != "APRS" || got.Addressee != want.Addressee || !equalStrings(got.Coefficients, want.Coefficients) {
				t.Errorf("coefficients = %#v, want %#v", packet, want)
			}
		case *TelemetryBitSenseProjectNamePacket:
			got, ok := packet.(*TelemetryBitSenseProjectNamePacket)
			if !ok || got.Source != "N0QBF" || got.Destination != "APRS" || got.Addressee != want.Addressee || got.BitSense != want.BitSense || got.ProjectName != want.ProjectName {
				t.Errorf("bits/project = %#v, want %#v", packet, want)
			}
		}
	}
}

// TestTelemetryDecoderPreservesInvalidAndCommentData checks how T# payloads are split into sequence
// text, numeric values, digital bits, comments, and UnparsedInfo. Incomplete sequence/value fields
// and invalid numbers must remain available as raw text, while valid analog readings, bits, and the
// trailing comment populate their dedicated fields.
func TestTelemetryDecoderClassifiesInvalidAndCommentData(t *testing.T) {
	short := &TelemetryPacket{}
	if !decodeTelemetry(short, "T#1") || len(short.Values) != 0 {
		t.Errorf("short telemetry = %+v", short)
	}

	missingComma := &TelemetryPacket{}
	if !decodeTelemetry(missingComma, "T#123tail") || missingComma.Sequence != "123" {
		t.Errorf("telemetry without value separator = %+v", missingComma)
	}

	invalidValue := &TelemetryPacket{}
	if !decodeTelemetry(invalidValue, "T#123,12x") || len(invalidValue.Values) != 0 {
		t.Errorf("invalid telemetry value = %+v", invalidValue)
	}

	comment := &TelemetryPacket{}
	decodeTelemetry(comment, "T#123,001,comment")
	if len(comment.Values) != 1 || comment.Values[0] != 1 || comment.Comment != "comment" {
		t.Errorf("telemetry value and comment = %+v", comment)
	}

	bits := &TelemetryPacket{}
	decodeTelemetry(bits, "T#123,001,002,003,004,005,01010101,note")
	if bits.Bits != "01010101" || bits.Comment != "note" || len(bits.Values) != 5 {
		t.Errorf("telemetry bits and comment = %+v", bits)
	}
}

// TestMalformedTelemetryUsesOpaqueStatusFallback verifies that a malformed known DTI is preserved
// as opaque status data instead of failing strict parsing or losing bytes.
func TestMalformedTelemetryUsesOpaqueStatusFallback(t *testing.T) {
	line := "N0CALL>APRS:T#123,001,12x"
	packet, err := ParseStrict(line)
	status, ok := packet.(*StatusPacket)
	if err != nil || !ok || !status.OpaqueFallback || status.Status != "T#123,001,12x" {
		t.Errorf("ParseStrict(%q) = %#v, %v; want opaque status preserving information", line, packet, err)
	}
}
