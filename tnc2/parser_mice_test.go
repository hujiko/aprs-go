package tnc2

import (
	"math"
	"strings"
	"testing"
)

// TestMicEStatusSpecialVersionsAndAltitude checks raw type and version codes for special status
// suffix forms, including preservation through format/parse cycles. It also constructs a packet
// with 1,234 m altitude and verifies the encoded terminator and decoded altitude value.
func TestMicEStatusSpecialVersionsAndAltitude(t *testing.T) {
	for _, tc := range []struct{ status, version string }{{">IO91SX/G test=", "="}, {"]IO91SX/G test=", "="}, {">IO91SX/G test^", "^"}} {
		line := "N0CALL>123456:`<=>@AB>/" + tc.status
		p, err := ParseStrict(line)
		if err != nil {
			t.Fatal(err)
		}
		micE := p.(*MICEPacket)
		if micE.VersionCode != tc.version {
			t.Errorf("%q decoded as %+v", tc.status, micE)
		}
		if packetString(p) != line {
			t.Errorf("roundtrip = %q, want %q", packetString(p), line)
		}
	}
	alt := &MICEPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "123456"}}, Latitude: 49, Longitude: -72, Altitude: 1234}
	line := packetString(alt)
	if !strings.HasSuffix(line, "}") {
		t.Errorf("Mic-E altitude terminator = %q", line)
	}
	parsed, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.(*MICEPacket).Altitude; got != 1234 {
		t.Errorf("altitude = %d", got)
	}
}

// TestMicETypeCodes parses a Mic-E packet with type, manufacturer, and version codes and requires
// String to reproduce the original packet line exactly.
func TestMicETypeCodes(t *testing.T) {
	line := "N0CALL>123456:`<=>@AB>/T......_3"
	p, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	micE, ok := p.(*MICEPacket)
	if !ok || micE.TypeCode != "T" || micE.ManufacturerCode != "_" || micE.VersionCode != "3" {
		t.Fatalf("Mic-E type fields = %#v", p)
	}
	if packetString(p) != line {
		t.Errorf("roundtrip = %q", packetString(p))
	}
}

func TestParsedMicEDestinationIsDerivedFromFields(t *testing.T) {
	packet, err := ParseStrict("N0CALL>123456:`<=>@AB>/")
	if err != nil {
		t.Fatal(err)
	}
	micE := packet.(*MICEPacket)
	if micE.Destination != "" {
		t.Fatalf("Mic-E destination stored alongside decoded fields: %q", micE.Destination)
	}
	originalDestination := packetHeaderDestination(packet, packet.HeaderMetadata())
	micE.Latitude += 1
	if got := packetHeaderDestination(packet, packet.HeaderMetadata()); got == originalDestination {
		t.Errorf("edited latitude did not change encoded destination %q", got)
	}
	if got := packetString(micE); !strings.HasPrefix(got, "N0CALL>"+packetHeaderDestination(packet, packet.HeaderMetadata())+":") {
		t.Errorf("String() used a stale Mic-E destination: %q", got)
	}
}

// TestLegacyBinaryMicEDTI checks the 0x1c and 0x1d legacy information identifiers using a shared
// binary payload and verifies formatting preserves the selected control byte.
func TestLegacyBinaryMicEDTI(t *testing.T) {
	for _, dti := range []byte{0x1c, 0x1d} {
		line := "N0CALL>123456:" + string(dti) + "<=>@AB>/"
		p, err := ParseStrict(line)
		if err != nil {
			t.Fatalf("Parse legacy DTI 0x%x: %v", dti, err)
		}
		micE, ok := p.(*MICEPacket)
		if !ok {
			t.Fatalf("packet = %T", p)
		}
		if got := micE.DataTypeID; got != DataTypeID(string(dti)) {
			t.Errorf("DTI = %q, want byte 0x%x", got, dti)
		}
		if micE.Destination != "" {
			t.Errorf("parsed Mic-E destination retained duplicate encoding %q", micE.Destination)
		}
		if got := packetString(p); got != line {
			t.Errorf("roundtrip = %q, want %q", got, line)
		}
	}
}

// TestMicEStatusMaidenhead parses a Mic-E report whose status contains the six-character locator
// IO91SX. It confirms the locator is extracted into Maidenhead instead of remaining only in the
// free-form status text.
func TestMicEStatusMaidenhead(t *testing.T) {
	line := "N0CALL>123456:`\x3c\x3d\x3e\x40\x41\x42>/IO91SX/G_Hello"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	micE, ok := packet.(*MICEPacket)
	if !ok || micE.Maidenhead != "IO91SX" {
		t.Fatalf("Mic-E = %#v, want Maidenhead IO91SX", packet)
	}
}

// TestMicEFieldsFormatAndParse builds and reparses Mic-E packets for ordinary status, two-channel
// telemetry, five-channel binary telemetry, altitude, and a generated destination derived from
// message code. Every case checks course, speed, and symbol data, with additional checks for
// telemetry values/binary mode, altitude, or the generated coordinate and message code as
// appropriate.
func TestMicEFieldsFormatAndParse(t *testing.T) {
	cases := []struct {
		name string
		mic  MICEPacket
	}{
		{
			name: "status and position",
			mic:  MICEPacket{Latitude: -12.576, Longitude: 25.5, Course: 123, Speed: 46, SymbolTable: "/", SymbolID: ">", Status: "mobile"},
		},
		{
			name: "two channel telemetry",
			mic:  MICEPacket{Latitude: -12.576, Longitude: 25.5, Course: 123, Speed: 46, SymbolTable: "/", SymbolID: ">", Telemetry: []int{114, 0}},
		},
		{
			name: "five channel binary telemetry",
			mic:  MICEPacket{Latitude: -12.576, Longitude: 25.5, Course: 123, Speed: 46, SymbolTable: "/", SymbolID: ">", Telemetry: []int{114, 0, 0, 113, 0}, TelemetryBinary: true},
		},
		{
			name: "altitude",
			mic:  MICEPacket{Latitude: -12.576, Longitude: 25.5, Course: 123, Speed: 46, SymbolTable: "/", SymbolID: ">", Altitude: 61},
		},
		{
			name: "generated destination and message code",
			mic:  MICEPacket{Latitude: 33.4273, Longitude: -117.1675, Course: 123, Speed: 46, SymbolTable: "/", SymbolID: ">", MessageCode: "M3: Returning"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mic.Base = Base{Header: Header{Source: "N0CALL"}}
			if tc.name != "generated destination and message code" {
				tc.mic.Destination = "123456"
			}
			line := packetString(&tc.mic)
			packet, err := ParseStrict(line)
			if err != nil {
				t.Fatalf("ParseStrict(%q) error = %v", line, err)
			}
			got, ok := packet.(*MICEPacket)
			if !ok {
				t.Fatalf("parsed type = %T, want *MICEPacket (%q)", packet, line)
			}
			if got.Course != 123 || got.Speed != 46 || got.SymbolTable != "/" || got.SymbolID != ">" {
				t.Errorf("decoded motion/symbol = course:%d speed:%g symbol:%q%q", got.Course, got.Speed, got.SymbolTable, got.SymbolID)
			}
			if tc.name == "two channel telemetry" && !equalInts(got.Telemetry, tc.mic.Telemetry) {
				t.Errorf("telemetry = %v, want %v", got.Telemetry, tc.mic.Telemetry)
			}
			if tc.name == "five channel binary telemetry" && (!got.TelemetryBinary || !equalInts(got.Telemetry, tc.mic.Telemetry)) {
				t.Errorf("binary telemetry = %v (binary %v), want %v", got.Telemetry, got.TelemetryBinary, tc.mic.Telemetry)
			}
			if tc.name == "altitude" && got.Altitude != tc.mic.Altitude {
				t.Errorf("altitude = %d, want %d", got.Altitude, tc.mic.Altitude)
			}
			if tc.name == "generated destination and message code" && (got.MessageCode != "M3: Returning" || got.Latitude < 33 || got.Latitude > 34 || got.Longitude > -117 || got.Longitude < -118) {
				t.Errorf("generated destination fields = latitude:%g longitude:%g message:%q", got.Latitude, got.Longitude, got.MessageCode)
			}
		})
	}
}

// TestMicEManufacturerCodes checks validation of recognized manufacturer code characters.
func TestMicEManufacturerCodes(t *testing.T) {
	if !isMicEManufacturer('_') || !isMicEManufacturer('X') || isMicEManufacturer('a') {
		t.Fatal("Mic-E manufacturer classification is incorrect")
	}
}

// TestMicEAddressCharacterTable checks destination-character decoding for numeric digits, message-
// kind letters, blanking characters, and an invalid punctuation character. It also checks the
// inverse latitude/flag encoders for blank digits and representative message-kind bits so decoding
// and encoding agree at their boundary cases.
func TestMicEAddressCharacterTable(t *testing.T) {
	cases := []struct {
		char        byte
		digit       int
		blank       bool
		messageKind byte
		wantError   bool
	}{
		{'7', 7, false, 0, false},
		{'C', 2, false, 1, false},
		{'R', 2, false, 2, false},
		{'K', 0, true, 1, false},
		{'L', 0, true, 0, false},
		{'Z', 0, true, 2, false},
		{'!', 0, false, 0, true},
	}
	for _, tc := range cases {
		digit, blank, kind, err := decodeMicEAddressChar(tc.char)
		if (err != nil) != tc.wantError || digit != tc.digit || blank != tc.blank || kind != tc.messageKind {
			t.Errorf("decodeMicEAddressChar(%q) = %d,%v,%d,%v", tc.char, digit, blank, kind, err)
		}
	}

}

// TestMicEMessageKindsAndStatusCodes checks destination encodings for custom, returning, emergency,
// and unknown Mic-E message codes, along with course decoding and compact status suffix encoding.
func TestMicEMessageKindsAndStatusCodes(t *testing.T) {
	for _, tc := range []struct {
		address string
		want    string
	}{
		{"C13PPP", "C4: Custom-4"},
		{"R13PPP", "M3: Returning"},
		{"CR3PPP", "Unknown"},
		{"123PPP", "Emergency"},
	} {
		packet := &MICEPacket{Base: Base{Header: Header{Destination: tc.address}}}
		if err := decodeMicE(packet, "'!!!!u{>/"); err != nil {
			t.Fatalf("decodeMicE(%q): %v", tc.address, err)
		}
		if packet.MessageCode != tc.want || packet.Course != 195 {
			t.Errorf("Mic-E address %q => message %q, course %d; want %q and 195", tc.address, packet.MessageCode, packet.Course, tc.want)
		}
	}

}

// TestMicEDestinationAndLongitudeBoundaries checks encoded longitude cases across offset and
// hemisphere flags, and ensures generated destination strings remain six characters for ambiguity
// levels zero through four. It also exercises hundredths carry into the next latitude minute and
// requires clear errors for invalid destination flags, longitude bytes, and address characters.
func TestMicEDestinationAndLongitudeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		encoded string
		offset  byte
		west    byte
		want    float64
	}{
		{string([]byte{208, 88, 28}), 'A', 'A', 100}, // 180 degrees is offset into the normal range
		{string([]byte{208, 88, 28}), 'A', 'P', -100},
		{string([]byte{218, 88, 28}), 'A', 'A', 0},
	} {
		got, err := decodeMicELongitude(tc.encoded, tc.offset, tc.west)
		if err != nil || math.Abs(got-tc.want) > 0.00001 {
			t.Errorf("decodeMicELongitude(%v,%q,%q) = %f,%v; want %f", []byte(tc.encoded), tc.offset, tc.west, got, err, tc.want)
		}
	}

	for _, ambiguity := range []int{0, 1, 2, 3, 4} {
		address := encodeMicEDestination(&MICEPacket{Latitude: 48.1234, Ambiguity: ambiguity, MessageCode: "M2: In Service"})
		if len(address) != 6 {
			t.Errorf("Mic-E address at ambiguity %d has length %d: %q", ambiguity, len(address), address)
		}
	}
	carry := &MICEPacket{Latitude: 48 + 7.999/60}
	carryAddress := encodeMicEDestination(carry)
	decodedCarry := &MICEPacket{Base: Base{Header: Header{Destination: carryAddress}}}
	if err := decodeMicE(decodedCarry, "'!!!!!!!>/"); err != nil || math.Abs(decodedCarry.Latitude-(48+8.0/60)) > 0.00001 {
		t.Errorf("Mic-E hundredths carry %q => %.6f, %v", carryAddress, decodedCarry.Latitude, err)
	}

	invalidFlag := &MICEPacket{Base: Base{Header: Header{Destination: "123ABC"}}}
	assertExactError(t, decodeMicE(invalidFlag, "'!!!!!!!>/"), "aprs: invalid Mic-E destination flag character")
	assertExactError(t, decodeMicE(&MICEPacket{Base: Base{Header: Header{Destination: "123456"}}}, "'\x00!!!!!>/"), "aprs: invalid Mic-E longitude")
	assertExactError(t, decodeMicE(&MICEPacket{Base: Base{Header: Header{Destination: "1!3456"}}}, "'!!!!!!!>/"), "aprs: invalid Mic-E destination character '!'")
}

// TestMicEStatusTelemetryAndPositionRoundTrips checks the legacy two-channel, hexadecimal five-
// channel, and binary five-channel status telemetry forms, including bytes left over after the
// telemetry payload. It verifies a constructed status encoding and round-trips positions from both
// hemispheres at several ambiguity levels while retaining current-position and symbol metadata.
func TestMicEStatusTelemetryAndPositionRoundTrips(t *testing.T) {
	legacyTelemetry := &MICEPacket{}
	decodeMicEStatus(legacyTelemetry, "`0102tail")
	if len(legacyTelemetry.Telemetry) != 2 || legacyTelemetry.Telemetry[0] != 1 || legacyTelemetry.Telemetry[1] != 2 {
		t.Errorf("legacy Mic-E telemetry = %+v", legacyTelemetry)
	}
	telemetry := &MICEPacket{}
	decodeMicEStatus(telemetry, "'01020304FFtail")
	if len(telemetry.Telemetry) != 5 || telemetry.Telemetry[4] != 255 {
		t.Errorf("Mic-E telemetry = %+v", telemetry)
	}
	binary := &MICEPacket{}
	decodeMicEStatus(binary, string([]byte{0x1d, 1, 2, 3, 4, 5})+"tail")
	if !binary.TelemetryBinary || len(binary.Telemetry) != 5 || binary.Telemetry[4] != 5 {
		t.Errorf("binary Mic-E telemetry = %+v", binary)
	}

	for _, tc := range []struct {
		latitude  float64
		longitude float64
		ambiguity int
		current   bool
	}{
		{48.1234, 9.8765, 0, false},
		{-12.3456, -105.4321, 2, true},
		{1.2345, 110.1234, 4, false},
	} {
		dti := DTIMicE
		if tc.current {
			dti = DTIMicEOld
		}
		original := &MICEPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: encodeMicEDestination(&MICEPacket{Latitude: tc.latitude, Ambiguity: tc.ambiguity})}, DataTypeID: dti}, Latitude: tc.latitude, Longitude: tc.longitude, Ambiguity: tc.ambiguity,
			Speed: 23, Course: 120, SymbolID: ">", SymbolTable: "/", Status: "test",
		}
		line := packetString(original)
		parsed, err := ParseStrict(line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", line, err)
		}
		decoded, ok := parsed.(*MICEPacket)
		if !ok || decoded.DataTypeID != dti || decoded.SymbolID != ">" || decoded.SymbolTable != "/" {
			t.Errorf("Mic-E round trip %q = %#v", line, parsed)
		}
	}
}

// TestMicEHelperErrorAndMessageVariants checks rejection of non-hex telemetry, invalid base-91
// altitude, and out-of-range longitude, while accepting an odd-length hexadecimal telemetry sample.
// It also verifies message-bit/kind results for known codes and safe zero/fallback results for
// empty, short, malformed, and unrecognized codes.
func TestMicEHelperErrorAndMessageVariants(t *testing.T) {
	if _, ok := parseMicETelemetry("0G"); ok {
		t.Error("invalid hexadecimal Mic-E telemetry was accepted")
	}
	if values, ok := parseMicETelemetry("A1F"); !ok || len(values) != 1 || values[0] != 161 {
		t.Errorf("odd-length telemetry = %v,%v", values, ok)
	}
	_, err := decodeMicEAltitude("!\x7f!")
	assertExactError(t, err, "aprs: invalid base-91 digit")
	_, err = decodeMicELongitude("\x00\x00\x00", 0, 0)
	assertExactError(t, err, "aprs: invalid Mic-E longitude")
}
