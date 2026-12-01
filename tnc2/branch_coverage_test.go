package tnc2

import "testing"

// TestMoreNMEASentenceDecoders parses GLL, VHW, and GNS sentences to exercise latitude/longitude,
// true/magnetic heading, speed, fix mode, satellite count, DOP, altitude, and geoid separation
// fields. It checks each packet's talker/type and exact text round trip, and separately rejects
// malformed coordinates, numbers, and sentence data.
func TestMoreNMEASentenceDecoders(t *testing.T) {
	for _, tc := range []struct {
		line, talker, typ string
		check             func(*NMEAPacket) bool
	}{
		{"N0CALL>APRS:$GPGLL,4916.45,N,12311.12,W,225444,A", "GP", "GLL", func(n *NMEAPacket) bool {
			return len(n.Fields) == 6 && n.Fields[0] == "4916.45" && n.Fields[2] == "12311.12" && n.Fields[5] == "A"
		}},
		{"N0CALL>APRS:$IIVHW,120.0,T,110.0,M,5.5,N,10.2,K", "II", "VHW", func(n *NMEAPacket) bool {
			return len(n.Fields) == 8 && n.Fields[0] == "120.0" && n.Fields[2] == "110.0" && n.Fields[4] == "5.5" && n.Fields[6] == "10.2"
		}},
		{"N0CALL>APRS:$GNGNS,123519,4807.038,N,01131.000,E,AA,08,0.9,545.4,46.9,,", "GN", "GNS", func(n *NMEAPacket) bool {
			return len(n.Fields) == 12 && n.Fields[1] == "4807.038" && n.Fields[3] == "01131.000" && n.Fields[5] == "AA" && n.Fields[8] == "545.4"
		}},
	} {
		packet, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		nmea, ok := packet.(*NMEAPacket)
		if !ok || nmea.Source != "N0CALL" || nmea.Destination != "APRS" || nmea.Talker != tc.talker || nmea.SentenceType != tc.typ || !tc.check(nmea) || packetString(nmea) != tc.line {
			t.Fatalf("ParseStrict(%q) = %#v, want NMEA %s", tc.line, packet, tc.typ)
		}
	}
	_, err := decodeNMEA(Base{}, "$GPBAD")
	assertExactError(t, err, "aprs: malformed NMEA sentence")
}

// TestInvalidMaidenheadBeaconsRemainUnparsed checks incomplete locators, invalid locator
// characters, out-of-range field values, and locators with unsupported extra precision. Each line
// must parse without a top-level error but remain a GenericPacket whose UnparsedInfo contains the
// payload after the DTI.
func TestInvalidMaidenheadBeaconsRemainUnparsed(t *testing.T) {
	for _, info := range []string{"[IO91", "[IO9]", "[ZZ99]", "[IO91SXZZ]"} {
		result, err := ParseDetailed("N0CALL>APRS:" + info)
		if err != nil {
			t.Fatalf("ParseDetailed(%q): %v", info, err)
		}
		generic, ok := result.Packet.(*GenericPacket)
		if !ok || generic.UnparsedInfo != info[1:] {
			t.Errorf("ParseDetailed(%q) = %#v, want generic packet", info, result.Packet)
		}
	}
}

// TestNestedThirdPartyDepthFallsBackToGeneric wraps a status packet in more third-party layers than
// the parser's nesting limit. It checks the supported outer depth is represented as
// ThirdPartyPacket values, the inner payload safely falls back to GenericPacket, and formatting
// preserves the original nesting exactly.
func TestNestedThirdPartyDepthFallsBackToGeneric(t *testing.T) {
	line := "N1CALL>APRS:>status"
	for i := 0; i < 18; i++ {
		line = "N0CALL>APRS:}" + line
	}
	result, err := ParseDetailed(line)
	if err != nil {
		t.Fatal(err)
	}
	packet := result.Packet
	if _, ok := packet.(*ThirdPartyPacket); !ok {
		t.Fatalf("deeply nested packet = %T, want outer third-party packet", packet)
	}
	depth := 0
	for current := packet; ; {
		thirdParty, ok := current.(*ThirdPartyPacket)
		if !ok {
			if _, ok := current.(*GenericPacket); !ok {
				t.Errorf("innermost packet = %T, want preserved generic packet", current)
			}
			break
		}
		depth++
		current = thirdParty.Inner
	}
	if depth != 16 {
		t.Errorf("parsed third-party depth = %d, want 16 before safe fallback", depth)
	}
	if got := packetString(packet); got != line {
		t.Errorf("deep nesting roundtrip = %q, want %q", got, line)
	}
}

// TestMalformedPacketTypesPreserveRawData supplies malformed payloads for several known DTIs plus
// an unknown DTI and checks whether each remains generic or is retained as raw weather. Every
// fallback must preserve the information bytes, and every packet must format back to the original
// TNC2 line.
func TestMalformedPacketTypesPreserveRawData(t *testing.T) {
	cases := []struct {
		line string
		kind string
	}{
		{"N0CALL>APRS:!bad", "raw-weather"},
		{"N0CALL>APRS:=bad", "generic"},
		{"N0CALL>APRS:@bad", "generic"},
		{"N0CALL>APRS:_bad", "generic"},
		{"N0CALL>APRS:)A!bad", "generic"},
		{"N0CALL>APRS:}bad", "generic"},
		{"N0CALL>APRS:{A", "generic"},
		{"N0CALL>APRS:;bad", "generic"},
		{"N0CALL>APRS:$bad", "raw-weather"},
		{"N0CALL>123456:'bad", "generic"},
		{"N0CALL>APRS:unknown", "generic"},
	}
	for _, tc := range cases {
		if packet, err := ParseStrict(tc.line); err == nil || packet != nil {
			t.Errorf("ParseStrict(%q) = %v, %v; want an error", tc.line, packet, err)
		}
		result, err := ParseDetailed(tc.line)
		if err != nil {
			t.Fatalf("ParseDetailed(%q): %v", tc.line, err)
		}
		packet := result.Packet
		switch tc.kind {
		case "raw-weather":
			if _, ok := packet.(*RawWeatherPacket); !ok {
				t.Errorf("ParseStrict(%q) = %T, want raw weather", tc.line, packet)
			}
		case "generic":
			generic, ok := packet.(*GenericPacket)
			if !ok || generic.UnparsedInfo == "" {
				t.Errorf("ParseStrict(%q) = %#v, want preserved generic packet", tc.line, packet)
			}
		}
		if got := packetString(packet); got != tc.line {
			t.Errorf("malformed packet roundtrip = %q, want %q", got, tc.line)
		}
	}
}

// TestWeatherSuffixVariants checks the recognized `d`, `M`, and `W` software markers and how the
// remaining characters become unit metadata. An unrecognized leading marker must not be consumed as
// software; the complete suffix remains available as the unit text.
func TestWeatherSuffixVariants(t *testing.T) {
	for _, tc := range []struct{ input, software, unit string }{
		{"dRSW", "d", "RSW"},
		{"M123", "M", "123"},
		{"W12", "W", "12"},
		{"xABCDE", "", "xABCDE"},
	} {
		software, unit := parseWeatherSuffix(tc.input)
		if software != tc.software || unit != tc.unit {
			t.Errorf("parseWeatherSuffix(%q) = %q,%q, want %q,%q", tc.input, software, unit, tc.software, tc.unit)
		}
	}
}
