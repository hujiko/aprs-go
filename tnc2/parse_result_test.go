package tnc2

import (
	"strings"
	"testing"
)

func TestParseDetailedClassifiesTypedOpaqueStatusAndPartialPayloads(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		status DecodeStatus
		warn   bool
		strict bool
	}{
		{"typed position", "N0CALL>APRS:!4903.50N/07201.75W>ok", DecodeTyped, false, true},
		{"unknown DTI", "N0CALL>APRS:~opaque", DecodeOpaque, false, true},
		{"unknown DTI with UTF-8", "N0CALL>APRS:U= 13.8 V,T= 85.0 \uFFFDC", DecodeOpaque, false, true},
		{"unknown DTI with legacy 8-bit text", "N0CALL>APRS:U= 13.8 V,T= 85.0 \xb0C", DecodeOpaque, false, true},
		{"raw weather fallback", "N0CALL>APRS:!bad", DecodeTyped, false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := ParseDetailed(test.line)
			if err != nil {
				t.Fatalf("ParseDetailed: %v", err)
			}
			if result.Status != test.status {
				t.Fatalf("status = %q, want %q", result.Status, test.status)
			}
			if (len(result.Warnings) > 0) != test.warn {
				t.Fatalf("warnings = %v, want warning=%t", result.Warnings, test.warn)
			}
			if result.Packet == nil {
				t.Fatal("result packet is nil")
			}
			if result.ParsedAsStrict != test.strict {
				t.Fatalf("ParsedAsStrict = %t, want %t", result.ParsedAsStrict, test.strict)
			}
		})
	}
}

func TestParseStrictAcceptsOpaqueFallbackAndPreservesMalformedKnownDTIs(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS:~opaque")
	if err != nil {
		t.Fatalf("ParseStrict(unknown DTI) error = %v", err)
	}
	status, ok := packet.(*StatusPacket)
	if !ok || !status.OpaqueFallback || status.DataTypeID != "~" || status.Status != "~opaque" {
		t.Fatalf("ParseStrict(unknown DTI) = %#v, want opaque status preserving DTI and payload", packet)
	}
	utf8Line := "N0CALL>APRS:U= 13.8 V,T= 85.0 \uFFFDC"
	packet, err = ParseStrict(utf8Line)
	if err != nil {
		t.Fatalf("ParseStrict(UTF-8 unknown DTI) error = %v", err)
	}
	status, ok = packet.(*StatusPacket)
	if !ok || !status.OpaqueFallback || status.Status != "U= 13.8 V,T= 85.0 \uFFFDC" {
		t.Fatalf("ParseStrict(UTF-8 unknown DTI) = %#v, want opaque status preserving UTF-8", packet)
	}
	if got := packetString(packet); got != utf8Line {
		t.Errorf("UTF-8 opaque status round-trip = %q, want %q", got, utf8Line)
	}
	legacyLine := "N0CALL>APRS:U= 13.8 V,T= 85.0 \xb0C"
	packet, err = ParseStrict(legacyLine)
	if err != nil {
		t.Fatalf("ParseStrict(legacy 8-bit unknown DTI) error = %v", err)
	}
	if got := packetString(packet); got != legacyLine {
		t.Errorf("legacy 8-bit opaque status round-trip = %q, want original bytes", got)
	}
	for _, line := range []string{"N0CALL>APRS:=bad", "N0CALL>APRS:@bad"} {
		packet, err := ParseStrict(line)
		status, ok := packet.(*StatusPacket)
		if err != nil || !ok || !status.OpaqueFallback || status.Status != line[strings.IndexByte(line, ':')+1:] {
			t.Errorf("ParseStrict(%q) = %#v, %v; want opaque status preserving information", line, packet, err)
		}
	}
	packet, err = ParseStrict("N0CALL>APRS:!4903.50N/07201.75W>ok")
	if err != nil || packet == nil {
		t.Fatalf("ParseStrict(valid packet) = %v, %v", packet, err)
	}
}
