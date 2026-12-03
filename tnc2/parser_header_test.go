package tnc2

import "testing"

// TestParseUnusualStationIdentifiersAndDigipeaterPath checks that unusual source and destination
// aliases, SSIDs, repeated digipeater markers, and q constructs are accepted in real packet
// headers. It parses three captured lines and checks their formatted headers and supported
// information fields, including canonicalization of unsupported position suffix data.
func TestParseUnusualStationIdentifiersAndDigipeaterPath(t *testing.T) {
	lines := []struct{ input, want string }{
		{
			input: "-9>-1,LU8EHB-2*,-4,qAO,LW5DIX-10:!3434.31SI05830.73W&Igate/Digipeater - AMSAT ARGENTINA - info: www\\.amsat-lu.org - 73 & DX",
			want:  "-9>-1,LU8EHB-2*,-4,qAO,LW5DIX-10:!3434.31SI05830.73W&Igate/Digipeater - AMSAT ARGENTINA - info: www\\.amsat-lu.org - 73 & DX",
		},
		{
			input: "-7>APAT89,W8BLV*,WIDE1*,WIDE2-1,qAR,W8VFR-5:!I5I5.I5S/255I5.I5E[173/000/A=000000",
			want:  "-7>APAT89,W8BLV*,WIDE1*,WIDE2-1,qAR,W8VFR-5:!I5I5.I5S/255I5.I5E[173/000/A=000000",
		},
		{
			input: "-3>APHPIA,HP6OJS-11*,WIDE2-2,qAS,HP1UPR-2:!0808.58N/08134.53W#144.390MHz Digipeater HP1GRE-3 GREMPA",
			want:  "-3>APHPIA,HP6OJS-11*,WIDE2-2,qAS,HP1UPR-2:!0808.58N/08134.53W#144.390MHz Digipeater HP1GRE-3 GREMPA",
		},
	}
	for _, test := range lines {
		packet, err := ParseStrict(test.input)
		if err != nil {
			t.Errorf("ParseStrict(%q) error = %v", test.input, err)
			continue
		}
		if got := packetString(packet); got != test.want {
			t.Errorf("formatted packet = %q, want %q", got, test.want)
		}
	}
}

// TestParseEmptyInformationField checks that strict parsing rejects an absent DTI,
// while ParseDetailed still exposes the tolerant generic representation.
func TestParseEmptyInformationField(t *testing.T) {
	line := "SR3NWY>APNX02,WIDE2-2,qAR,SR3KFM:"
	if packet, err := ParseStrict(line); err == nil || packet != nil {
		t.Fatalf("ParseStrict() = %v, %v; want an error for missing DTI", packet, err)
	}
	result, err := ParseDetailed(line)
	if err != nil {
		t.Fatalf("ParseDetailed() error = %v", err)
	}
	packet := result.Packet
	if _, ok := packet.(*GenericPacket); !ok {
		t.Fatalf("packet type = %T, want *GenericPacket", packet)
	}
	if got, err := Marshal(packet); err == nil || got != "" {
		t.Errorf("Marshal(partial empty-DTI packet) = %q, %v; want strict-validation error", got, err)
	}
	generic := packet.(*GenericPacket)
	if generic.DataTypeID != "" || generic.UnparsedInfo != "" {
		t.Errorf("empty information field decoded as type:%q payload:%q", generic.DataTypeID, generic.UnparsedInfo)
	}
}

// TestMalformedPacketHeadersAreRejected checks that Parse returns an error for missing separators,
// absent packet information, whitespace embedded in source/destination/path tokens, newlines in
// path entries, and extra header separators. Each malformed header is checked independently so one
// accepted invalid shape cannot hide another.
func TestMalformedPacketHeadersAreRejected(t *testing.T) {
	for _, tc := range []struct{ line, want string }{
		{"", "aprs: malformed packet header or missing information field"},
		{"N0CALLAPRS:>status", "aprs: malformed packet header or missing information field"},
		{"N0CALL>APRS", "aprs: malformed packet header or missing information field"},
		{"N0 CALL>APRS:>status", "aprs: invalid source or destination address"},
		{"N0CALL>AP RS:>status", "aprs: invalid source or destination address"},
		{"N0CALL>APRS,,WIDE1:>status", "aprs: invalid path entry \"\""},
		{"N0CALL>APRS,WIDE>1:>status", "aprs: malformed packet header"},
		{"N0CALL>APRS,WIDE\n1:>status", "aprs: packet line must not contain embedded line breaks"},
		{"N0CALL>APRS>BAD:info", "aprs: malformed packet header"},
	} {
		_, err := ParseStrict(tc.line)
		assertExactError(t, err, tc.want)
	}
}

// TestConstructedHeaderSeparatesQConstruct checks that formatting writes the q construct before
// the associated final Path entry, or last when no associated station is supplied.
func TestConstructedHeaderSeparatesQConstruct(t *testing.T) {
	cases := []struct {
		name string
		p    GenericPacket
		want string
	}{
		{
			name: "q construct and station",
			p:    GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"WIDE1-1", "IGATE-1"}, QConstruct: "qAR"}}},
			want: "N0CALL>APRS,WIDE1-1,qAR,IGATE-1",
		},
		{
			name: "alternate q construct",
			p:    GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"WIDE1-1", "SERVER"}, QConstruct: "qAC"}}},
			want: "N0CALL>APRS,WIDE1-1,qAC,SERVER",
		},
		{
			name: "q construct without station",
			p:    GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", QConstruct: "qAO"}}},
			want: "N0CALL>APRS,qAO",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatGenericHeader(&tc.p); got != tc.want {
				t.Errorf("formatGenericHeader() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestParsedPacketHeaderEditsUsePublicFields parses a packet with a q construct,
// changes its public path and q metadata, and verifies String reflects those edits.
func TestParsedPacketHeaderEditsUsePublicFields(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS,WIDE1-1,qAR,IGATE-1:>ready")
	if err != nil {
		t.Fatal(err)
	}
	status := packet.(*StatusPacket)
	if len(status.Path) != 2 || status.Path[0] != "WIDE1-1" || status.Path[1] != "IGATE-1" || status.QConstruct != "qAR" {
		t.Fatalf("parsed header attributes = path:%v q:%q", status.Path, status.QConstruct)
	}
	status.Path = []string{"WIDE2-2", "TRACE-1", "IGATE-1"}
	status.QConstruct = "qAO"
	if got, want := packetString(status), "N0CALL>APRS,WIDE2-2,TRACE-1,qAO,IGATE-1:>ready"; got != want {
		t.Errorf("edited header = %q, want %q", got, want)
	}
	if len(status.Path) != 3 || status.QConstruct != "qAO" {
		t.Fatalf("header attributes = path:%v q:%q", status.Path, status.QConstruct)
	}
}

// TestTypedParserFallbacksAndTimestampedPosition checks that a timestamped position retains its
// timestamp type and comment, exercises beacon/q-construct classifications, and confirms malformed
// control-byte Mic-E input is retained as an opaque status packet.
func TestTypedParserFallbacksAndTimestampedPosition(t *testing.T) {
	_, itemErr := decodeItem(Base{}, ")ITEM!short")
	assertExactError(t, itemErr, "aprs: position payload is too short")

	packet, err := ParseStrict("N0CALL>APRS:/011200z4903.50N/07201.75W>timestamped")
	if err != nil {
		t.Fatal(err)
	}
	position, ok := packet.(*PositionPacket)
	if !ok || position.Timestamp == nil || position.TimestampType != "z" || position.Comment != "timestamped" {
		t.Fatalf("timestamped position = %#v", packet)
	}

	result, err := ParseDetailed("N0CALL>AIR:unknown-format")
	if err != nil {
		t.Fatal(err)
	}
	status, ok := result.Packet.(*StatusPacket)
	if !ok || !status.OpaqueFallback || status.Status != "unknown-format" {
		t.Errorf("opaque status fallback = %#v", result.Packet)
	}
	if !isBeaconDestination("CQ") || isBeaconDestination("N0CALL") {
		t.Error("beacon destination classification did not distinguish a beacon alias")
	}

	for _, entry := range []string{"qAR", "qAC", "qAr"} {
		if !isQConstruct(entry) {
			t.Errorf("isQConstruct(%q) = false", entry)
		}
	}
	for _, entry := range []string{"", "qa", "QAR", "qA!", "q1R"} {
		if isQConstruct(entry) {
			t.Errorf("isQConstruct(%q) = true", entry)
		}
	}

	invalidMicE := string([]byte{0x1c}) + "short"
	if packet, err := ParseStrict("N0CALL>APRS:" + invalidMicE); err != nil {
		t.Errorf("ParseStrict(malformed Mic-E) error = %v; want opaque status fallback", err)
	} else if status, ok := packet.(*StatusPacket); !ok || !status.OpaqueFallback || status.Status != invalidMicE {
		t.Errorf("ParseStrict(malformed Mic-E) = %#v; want opaque status fallback", packet)
	}
	result, err = ParseDetailed("N0CALL>APRS:" + invalidMicE)
	if err != nil {
		t.Fatal(err)
	}
	if status, ok := result.Packet.(*StatusPacket); !ok || !status.OpaqueFallback || status.Status != invalidMicE {
		t.Errorf("invalid control-character Mic-E packet = %#v, want opaque status preserving bytes", result.Packet)
	}
}
