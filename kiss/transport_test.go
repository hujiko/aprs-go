package kiss

import (
	"bytes"
	"math"
	"reflect"
	"testing"
)

// TestKISSAndNRZIRoundTripPacketTypes runs representative beacons, positions, messages, telemetry
// definitions, weather, NMEA, Mic-E, queries, and fallback packets through NRZI and KISS. It
// compares decoded packet structures, verifies both transports re-encode to identical wire data,
// checks default KISS port zero, and confirms NRZI decoding is independent of signal polarity.
func TestKISSAndNRZIRoundTripPacketTypes(t *testing.T) {
	cases := []struct {
		name string
		line string
		want Packet
	}{
		{"status to beacon destination", "N0CALL>CQ:>hello", &StatusPacket{}},
		{"position", "N0CALL>APRS:!4903.50N/07201.75W>position", &PositionPacket{}},
		{"position with timestamp", "N0CALL>APRS:/011200z4903.50N/07201.75W>position", &PositionPacket{}},
		{"message", "N0CALL>APRS::K1ABC    :hello{01", &MessagePacket{}},
		{"telemetry parameters", "N0CALL>APRS::K1ABC    :PARM.A,B", &TelemetryParameterNamePacket{}},
		{"telemetry units", "N0CALL>APRS::K1ABC    :UNIT.V,A", &TelemetryUnitLabelPacket{}},
		{"telemetry equations", "N0CALL>APRS::K1ABC    :EQNS.1,2,3", &TelemetryEquationCoefficientsPacket{}},
		{"telemetry bits", "N0CALL>APRS::K1ABC    :BITS.10101010,project", &TelemetryBitSenseProjectNamePacket{}},
		{"status", "N0CALL>APRS:>available", &StatusPacket{}},
		{"object", "N0CALL>APRS:;OBJECT___*011200z4903.50N/07201.75W>object", &ObjectPacket{}},
		{"item", "N0CALL>APRS:)ITEM!4903.50N/07201.75W>item", &ItemPacket{}},
		{"third-party packet", "N0CALL>APRS:}WB4APR>APRS:!4903.50N/07201.75W>", &ThirdPartyPacket{}},
		{"user-defined packet", "N0CALL>APRS:{Q1payload", &UserDefinedPacket{}},
		{"user-defined packet with KISS escapes", "N0CALL>APRS:{Q1" + string([]byte{kissFEND, kissFESC}), &UserDefinedPacket{}},
		{"station capabilities", "N0CALL>APRS:<IGATE,MSG_CNT=3", &StationCapabilityPacket{}},
		{"telemetry", "N0CALL>APRS:T#001,001,002,003,00000000,monitor", &TelemetryPacket{}},
		{"positionless weather", "WX1>APRS:_10090556c220s004g005t077r000p000P012h50b09900wRSW", &PositionlessWeatherPacket{}},
		{"raw weather", "WX1>APRS:#50B7500820082", &RawWeatherPacket{}},
		{"NMEA", "N0CALL>APRS:$GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*47", &NMEAPacket{}},
		{"Mic-E", "N0CALL>123456:`<=>@AB>/IO91SX/G_Hello", &MICEPacket{}},
		{"query", "N0CALL>APRS:?APRS?48.1,11.5,0100", &QueryPacket{}},
		{"direction finding", "N0CALL>APRS:%123/090/3", &DirectionFindingPacket{}},
		{"Maidenhead beacon", "N0CALL>APRS:[IO91SX] near London", &MaidenheadBeaconPacket{}},
		{"test packet", "N0CALL>APRS:,test packet", &TestPacket{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original, err := ParseStrict(tc.line)
			if err != nil {
				t.Fatalf("ParseStrict(%q): %v", tc.line, err)
			}
			if reflect.TypeOf(original) != reflect.TypeOf(tc.want) {
				t.Fatalf("ParseStrict(%q) = %T, want %T", tc.line, original, tc.want)
			}

			wantNRZI, err := MarshalNRZI(original)
			if err != nil {
				t.Fatalf("MarshalNRZI: %v", err)
			}
			fromNRZI, err := ParseNRZI(wantNRZI)
			if err != nil {
				t.Fatalf("ParseNRZI: %v", err)
			}
			if !reflect.DeepEqual(fromNRZI, original) {
				t.Errorf("ParseNRZI packet fields differ:\n got: %#v\nwant: %#v", fromNRZI, original)
			}
			gotNRZI, err := MarshalNRZI(fromNRZI)
			if err != nil {
				t.Fatalf("MarshalNRZI after parse: %v", err)
			}
			if !reflect.DeepEqual(gotNRZI, wantNRZI) {
				t.Errorf("NRZI output changed after parse/format round trip")
			}
			invertedLevels := make([]bool, len(wantNRZI))
			for index, level := range wantNRZI {
				invertedLevels[index] = !level
			}
			fromInvertedNRZI, err := ParseNRZI(invertedLevels)
			if err != nil {
				t.Fatalf("ParseNRZI with inverted signal polarity: %v", err)
			}
			if !reflect.DeepEqual(fromInvertedNRZI, original) {
				t.Errorf("ParseNRZI changed packet fields when signal polarity was inverted")
			}

			wantKISS, err := MarshalKISSFrame(original)
			if err != nil {
				t.Fatalf("MarshalKISSFrame: %v", err)
			}
			fromKISS, port, err := ParseKISSFrame(wantKISS)
			if err != nil {
				t.Fatalf("ParseKISSFrame: %v", err)
			}
			if port != 0 {
				t.Errorf("KISS port = %d, want 0", port)
			}
			if !reflect.DeepEqual(fromKISS, original) {
				t.Errorf("ParseKISSFrame packet fields differ:\n got: %#v\nwant: %#v", fromKISS, original)
			}
			gotKISS, err := MarshalKISSFrame(fromKISS)
			if err != nil {
				t.Fatalf("MarshalKISSFrame after parse: %v", err)
			}
			if !bytes.Equal(gotKISS, wantKISS) {
				t.Errorf("KISS output changed after parse/format round trip:\n got: %x\nwant: %x", gotKISS, wantKISS)
			}
		})
	}
	packet, err := ParseStrict("N0CALL>APRS:~unknown")
	if err != nil {
		t.Fatalf("ParseStrict(unknown DTI): %v", err)
	}
	status, ok := packet.(*StatusPacket)
	if !ok || !status.OpaqueFallback || status.Status != "~unknown" {
		t.Errorf("ParseStrict(unknown DTI) = %#v, want opaque status preserving information", packet)
	}
}

// TestKISSRoundTripPortAndEscaping embeds both KISS-special bytes in a user-defined payload and
// marshals it on port 3. It checks each byte is escaped on the wire, the port and payload survive
// parsing, and a second marshal reproduces the same frame bytes.
func TestKISSRoundTripPortAndEscaping(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS:{Q1" + string([]byte{kissFEND, kissFESC}))
	if err != nil {
		t.Fatal(err)
	}
	frame, err := MarshalKISSFrameOnPort(packet, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(frame, []byte{kissFESC, kissTFEND}) || !bytes.Contains(frame, []byte{kissFESC, kissTFESC}) {
		t.Fatalf("KISS frame does not escape both special bytes: %x", frame)
	}
	got, port, err := ParseKISSFrame(frame)
	if err != nil {
		t.Fatal(err)
	}
	if port != 3 {
		t.Errorf("KISS port = %d, want 3", port)
	}
	if !reflect.DeepEqual(got, packet) {
		t.Errorf("KISS packet fields = %#v, want %#v", got, packet)
	}
	reencoded, err := MarshalKISSFrameOnPort(got, port)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(reencoded, frame) {
		t.Errorf("KISS frame changed after port-specific round trip:\n got: %x\nwant: %x", reencoded, frame)
	}
}

// TestTransportRejectsInvalidInputs checks nil packet/stream inputs and malformed AX.25 bit, NRZI,
// and KISS data. Cases cover missing flags, bad bit stuffing, non-octet alignment, short frames,
// incomplete/invalid escapes, unsupported KISS commands, and invalid embedded AX.25 payloads.
func TestTransportRejectsInvalidInputs(t *testing.T) {
	_, err := MarshalAX25Bits(nil)
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	_, err = MarshalNRZI(nil)
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	_, err = MarshalKISSFrame(nil)
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	_, err = MarshalKISSFrameOnPort(&GenericPacket{Base: Base{}}, 16)
	assertExactError(t, err, "aprs: KISS port 16 is outside the range 0-15")
	_, err = ParseNRZI(nil)
	assertExactError(t, err, "aprs: empty AX.25 NRZI stream")

	flag := make([]bool, 0, 8)
	appendOctetBits(&flag, ax25Flag)
	withAX25Flags := func(body []bool) []bool {
		bits := append([]bool(nil), flag...)
		bits = append(bits, body...)
		return append(bits, flag...)
	}
	malformedBits := map[string]struct {
		bits []bool
		want string
	}{
		"short stream":                     {make([]bool, 0), "aprs: AX.25 bitstream must start and end with 0x7e flags"},
		"invalid opening flag":             {make([]bool, 32), "aprs: AX.25 bitstream must start and end with 0x7e flags"},
		"invalid closing flag":             {append(withAX25Flags(make([]bool, 8))[:24], make([]bool, 8)...), "aprs: AX.25 bitstream must start and end with 0x7e flags"},
		"stuffed one instead of zero":      {withAX25Flags(append(make([]bool, 16), true, true, true, true, true, true)), "aprs: invalid AX.25 bit stuffing"},
		"missing stuffed zero at end":      {withAX25Flags(append(make([]bool, 11), true, true, true, true, true)), "aprs: invalid AX.25 bit stuffing"},
		"destuffed body not octet-aligned": {withAX25Flags(make([]bool, 17)), "aprs: AX.25 destuffed frame body is not octet-aligned"},
		"destuffed body too short":         {withAX25Flags(append([]bool{true, true, true, true, true, false}, make([]bool, 10)...)), "aprs: AX.25 destuffed frame body is too short"},
		"AX.25 body too short to parse":    {withAX25Flags(make([]bool, 16)), "aprs: AX.25 frame is too short"},
	}
	for name, tc := range malformedBits {
		t.Run("AX.25 bits/"+name, func(t *testing.T) {
			_, err := ParseAX25Bits(tc.bits)
			assertExactError(t, err, tc.want)
		})
	}
	malformedNRZI := make([]bool, 32)
	_, err = ParseNRZI(malformedNRZI)
	assertExactError(t, err, "aprs: AX.25 bitstream must start and end with 0x7e flags")

	malformedKISS := map[string]struct {
		frame []byte
		want  string
	}{
		"missing delimiters":     {[]byte{kissFEND, 0, kissFEND - 1}, "aprs: KISS frame must start and end with 0xc0 delimiters"},
		"short frame":            {[]byte{kissFEND, kissFEND}, "aprs: KISS frame must start and end with 0xc0 delimiters"},
		"delimiter inside frame": {[]byte{kissFEND, 0, kissFEND, kissFEND}, "aprs: unexpected KISS frame delimiter inside frame"},
		"incomplete escape":      {[]byte{kissFEND, 0, kissFESC, kissFEND}, "aprs: incomplete KISS escape sequence"},
		"invalid escape":         {[]byte{kissFEND, 0, kissFESC, 0x01, kissFEND}, "aprs: invalid KISS escape sequence 0xdb 0x01"},
		"missing data":           {[]byte{kissFEND, 0, kissFEND}, "aprs: KISS data frame is missing its command or AX.25 data"},
		"unsupported command":    {[]byte{kissFEND, 1, 0, kissFEND}, "aprs: unsupported KISS command 0x1 (want data frame)"},
		"invalid AX.25 payload":  {[]byte{kissFEND, 0, 0, kissFEND}, "aprs: AX.25 frame is too short"},
	}
	for name, tc := range malformedKISS {
		t.Run("KISS/"+name, func(t *testing.T) {
			_, _, err := ParseKISSFrame(tc.frame)
			assertExactError(t, err, tc.want)
		})
	}
}

// TestMarshalAFSKBoundaries rejects a sample rate below 8 kHz, a nil packet, and a sample rate
// whose computed output length overflows. For a valid message at 8 kHz, it compares generated PCM
// sample count with the NRZI bit duration at the AFSK baud rate and confirms samples were produced.
func TestMarshalAFSKBoundaries(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS::K1ABC    :hello{01")
	if err != nil {
		t.Fatal(err)
	}
	_, err = MarshalAFSK(packet, 7999)
	assertExactError(t, err, "aprs: AFSK sample rate 7999 is below the minimum of 8000 Hz")
	_, err = MarshalAFSK(nil, 8000)
	assertExactError(t, err, "aprs: cannot encode a nil packet as AX.25")
	longPacket := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL",
		Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: string(bytes.Repeat([]byte{0}, 255)),
	}
	_, err = MarshalAFSK(longPacket, int(^uint(0)>>1))
	assertExactError(t, err, "aprs: AFSK output is too large")

	samples, err := MarshalAFSK(packet, 8000)
	if err != nil {
		t.Fatalf("MarshalAFSK: %v", err)
	}
	levels, err := MarshalNRZI(packet)
	if err != nil {
		t.Fatal(err)
	}
	wantCount := int(math.Round(float64(len(levels)) * 8000 / afskBaud))
	if len(samples) != wantCount {
		t.Errorf("AFSK sample count = %d, want %d", len(samples), wantCount)
	}
	if len(samples) == 0 {
		t.Fatal("MarshalAFSK returned no samples")
	}
}
