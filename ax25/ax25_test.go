package ax25

import (
	"strings"
	"testing"
)

type ax25TestPacket struct {
	common *GenericPacket
	text   string
}

func (p ax25TestPacket) TNC2InformationField() (string, error) { return p.text, nil }
func (p ax25TestPacket) ValidateTNC2InformationField() error   { return nil }
func (p ax25TestPacket) PacketType() string                    { return "test" }
func (p ax25TestPacket) HeaderMetadata() *Header {
	return &Header{Source: p.common.Source, Destination: p.common.Destination, Path: p.common.Path, QConstruct: p.common.QConstruct}
}
func (p ax25TestPacket) Recipients() []string {
	if p.common == nil {
		return nil
	}
	return p.common.Recipients()
}
func frameWithBody(body []byte) []byte {
	fcs := ax25FCS(body)
	frame := []byte{ax25Flag}
	frame = append(frame, body...)
	frame = append(frame, fcs[:]...)
	return append(frame, ax25Flag)
}

func address(t *testing.T, name string, end, repeated bool) []byte {
	t.Helper()
	field, err := encodeAX25Address(name, end, repeated)
	if err != nil {
		t.Fatal(err)
	}
	return field
}

// TestParseAX25RejectsInvalidFrames builds AX.25 frames with missing flags, short bodies, a
// corrupted FCS, incomplete/invalid addresses, absent control/PID, too few or too many addresses,
// unsupported control/PID values, and an oversized information field. Each subtest checks the
// specific parser error so failures identify which frame rule changed.
func TestParseAX25RejectsInvalidFrames(t *testing.T) {
	validBody := append(address(t, "APRS", false, false), address(t, "N0CALL", true, false)...)
	validBody = append(validBody, ax25ControlUI, ax25PIDNoLayer)
	addressesOnly := append(address(t, "APRS", false, false), address(t, "N0CALL", true, false)...)
	missingEnd := append(address(t, "APRS", false, false), address(t, "N0CALL", false, false)...)
	missingEnd = append(missingEnd, ax25ControlUI, ax25PIDNoLayer)
	invalidAddress := address(t, "APRS", false, false)
	invalidAddress[6] &^= 0x60
	tooMany := make([]byte, 0, 70)
	for i := 0; i < 10; i++ {
		tooMany = append(tooMany, address(t, "N0CALL", false, false)...)
	}
	cases := []struct {
		name  string
		frame []byte
		want  string
	}{
		{"missing flags", []byte{0, 0}, "aprs: AX.25 frame must start and end with 0x7e flags"},
		{"too short", []byte{ax25Flag, ax25Flag}, "aprs: AX.25 frame is too short"},
		{"bad FCS", func() []byte { f := frameWithBody(validBody); f[len(f)-2] ^= 0xff; return f }(), "aprs: invalid AX.25 frame FCS"},
		{"incomplete address chain", frameWithBody(missingEnd), "aprs: incomplete AX.25 address field"},
		{"invalid address field", frameWithBody(append(invalidAddress, make([]byte, 9)...)), "aprs: invalid AX.25 address reserved bits"},
		{"missing control and PID", frameWithBody(addressesOnly), "aprs: AX.25 frame is missing control or PID"},
		{"only one address", frameWithBody(append(address(t, "APRS", true, false), make([]byte, 9)...)), "aprs: AX.25 frame must include destination and source addresses"},
		{"too many addresses", frameWithBody(tooMany), "aprs: AX.25 address field exceeds source, destination, and eight digipeaters"},
		{"unsupported control", frameWithBody(append(append(address(t, "APRS", false, false), address(t, "N0CALL", true, false)...), 0x07, ax25PIDNoLayer)), "aprs: unsupported AX.25 control field 0x07 (want UI frame)"},
		{"unsupported PID", frameWithBody(append(append(address(t, "APRS", false, false), address(t, "N0CALL", true, false)...), ax25ControlUI, 0xcf)), "aprs: unsupported AX.25 PID 0xcf (want no-layer-3 protocol)"},
		{"information too long", frameWithBody(append(append(append([]byte(nil), validBody...), ax25ControlUI, ax25PIDNoLayer), make([]byte, 257)...)), "aprs: AX.25 information field exceeds 256 octets"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseAX25(tc.frame)
			assertExactError(t, err, tc.want)
		})
	}
}

// TestDecodeAX25AddressRejectsMalformedFields first checks that a valid repeated `N0CALL-7` address
// decodes its SSID and repeated flag. It then checks exact error cases for wrong field size,
// reserved bits, odd character shifts, characters after padding, invalid characters, and an empty
// callsign.
func TestDecodeAX25AddressRejectsMalformedFields(t *testing.T) {
	valid := address(t, "N0CALL-7", true, true)
	decoded, err := decodeAX25Address(valid)
	if err != nil || decoded.name != "N0CALL-7" || !decoded.repeated {
		t.Fatalf("decodeAX25Address(valid) = %+v, %v", decoded, err)
	}
	oddShift := append([]byte(nil), valid...)
	oddShift[0] |= 1
	badReserved := append([]byte(nil), valid...)
	badReserved[6] &^= 0x60
	paddingThenCharacter := address(t, "N0", true, false)
	paddingThenCharacter[3] = 'A' << 1
	invalidCharacter := append([]byte(nil), valid...)
	invalidCharacter[0] = '@' << 1
	empty := []byte{' ' << 1, ' ' << 1, ' ' << 1, ' ' << 1, ' ' << 1, ' ' << 1, 0x61}
	cases := []struct {
		name  string
		field []byte
		want  string
	}{
		{"wrong length", valid[:6], "aprs: invalid AX.25 address field length"},
		{"reserved bits", badReserved, "aprs: invalid AX.25 address reserved bits"},
		{"odd shifted character", oddShift, "aprs: invalid AX.25 shifted callsign character"},
		{"character after padding", paddingThenCharacter, "aprs: invalid AX.25 callsign character 'A'"},
		{"invalid character", invalidCharacter, "aprs: invalid AX.25 callsign character '@'"},
		{"empty callsign", empty, "aprs: empty AX.25 callsign"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeAX25Address(tc.field)
			assertExactError(t, err, tc.want)
		})
	}
}

// TestEncodeAX25AddressRejectsInvalidTokens checks empty and starred callsigns, invalid base-call
// length/characters, malformed or empty SSIDs, and SSIDs outside 0–15. It also encodes a valid
// `N0CALL-0` address to ensure validation does not reject the lower boundary.
func TestEncodeAX25AddressRejectsInvalidTokens(t *testing.T) {
	cases := []struct{ token, want string }{
		{"", "invalid callsign"}, {"N0CALL*", "invalid callsign"},
		{"N0CALL-1-2", "callsign must contain one to six letters or digits"}, {"-1", "callsign must contain one to six letters or digits"},
		{"N0CALLS", "callsign must contain one to six letters or digits"}, {"N0C@LL", "invalid callsign character '@'"},
		{"N0CALL-", "empty SSID"}, {"N0CALL-A", "SSID must be a decimal number between 0 and 15"},
		{"N0CALL-16", "SSID must be between 0 and 15"},
	}
	for _, tc := range cases {
		t.Run(tc.token, func(t *testing.T) {
			_, err := encodeAX25Address(tc.token, false, false)
			assertExactError(t, err, tc.want)
		})
	}
	if _, err := encodeAX25Address("N0CALL-0", true, true); err != nil {
		t.Fatalf("encodeAX25Address(valid SSID): %v", err)
	}
}

// TestMarshalAX25RejectsInvalidPacketsAndPaths checks nil packets/common fields,
// information fields over 256 octets, invalid source/destination/path tokens, and
// paths longer than eight digipeaters. It also marshals and reparses valid status packets with and
// without a repeated digipeater to verify the encoder's output is accepted and path metadata
// survives.
func TestMarshalAX25RejectsInvalidPacketsAndPaths(t *testing.T) {
	_, err := MarshalAX25(nil)
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	_, err = MarshalAX25(nilCommonPacket{})
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	if _, err = MarshalAX25(ax25TestPacket{common: &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}}, text: "no colon"}); err != nil {
		t.Fatalf("MarshalAX25(custom information-field encoder): %v", err)
	}
	tooLong := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: strings.Repeat("x", 256)}
	_, err = MarshalAX25(tooLong)
	assertExactError(t, err, "aprs: AX.25 information field exceeds 256 octets")
	cases := []struct {
		name   string
		common *GenericPacket
		want   string
	}{
		{"bad destination", &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "BAD!"}, DataTypeID: DTIStatus}, UnparsedInfo: "x"}, "aprs: AX.25 destination: invalid callsign character '!'"},
		{"bad source", &GenericPacket{Base: Base{Header: Header{Source: "BAD!", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: "x"}, "aprs: AX.25 source: invalid callsign character '!'"},
		{"too many path entries", &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"W1", "W2", "W3", "W4", "W5", "W6", "W7", "W8", "W9"}}, DataTypeID: DTIStatus}, UnparsedInfo: "x"}, "aprs: AX.25 path exceeds eight digipeaters"},
		{"bad path entry", &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"BAD!"}}, DataTypeID: DTIStatus}, UnparsedInfo: "x"}, "aprs: AX.25 path entry \"BAD!\": invalid callsign character '!'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := MarshalAX25(tc.common)
			assertExactError(t, err, tc.want)
		})
	}
	frame, err := MarshalAX25(&StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Status: "ok"})
	if err != nil {
		t.Fatalf("MarshalAX25(valid packet): %v", err)
	}
	if _, err := ParseAX25(frame); err != nil {
		t.Fatalf("ParseAX25(MarshalAX25(packet)): %v", err)
	}
	withPath := &StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"WIDE1-1*"}}}, Status: "ok"}
	frame, err = MarshalAX25(withPath)
	if err != nil {
		t.Fatalf("MarshalAX25(packet with path): %v", err)
	}
	parsed, err := ParseAX25(frame)
	if err != nil {
		t.Fatalf("ParseAX25(frame with path): %v", err)
	}
	if got := parsed.HeaderMetadata().Path; len(got) != 1 || got[0] != "WIDE1-1*" {
		t.Errorf("parsed AX.25 path = %v, want [WIDE1-1*]", got)
	}
}

// TestAX25OutputPathFiltersInternetRouting checks that output paths use only the public RF path,
// stop before TCPIP/TCPXX markers regardless of case, and do not serialize separate APRS-IS
// q-construct metadata as RF digipeaters.
func TestAX25OutputPathFiltersInternetRouting(t *testing.T) {
	cases := []struct {
		name   string
		common *GenericPacket
		want   []string
	}{
		{"q construct metadata", &GenericPacket{Base: Base{Header: Header{Path: []string{"WIDE1-1", "IGATE-1"}, QConstruct: "qAR"}}}, []string{"WIDE1-1"}},
		{"TCPIP terminates path", &GenericPacket{Base: Base{Header: Header{Path: []string{"WIDE1-1", "TCPIP*", "WIDE2-1"}}}}, []string{"WIDE1-1"}},
		{"TCPXX terminates path case-insensitively", &GenericPacket{Base: Base{Header: Header{Path: []string{"WIDE1-1", "tcpXX", "WIDE2-1"}}}}, []string{"WIDE1-1"}},
		{"path fallback", &GenericPacket{Base: Base{Header: Header{Path: []string{"WIDE2-2"}}}}, []string{"WIDE2-2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			common := &Header{Path: tc.common.Path, QConstruct: tc.common.QConstruct}
			got := ax25OutputPath(tc.common, common)
			if len(got) != len(tc.want) {
				t.Fatalf("ax25OutputPath() = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("ax25OutputPath() = %v, want %v", got, tc.want)
				}
			}
		})
	}
}
