package tnc2

import "testing"

// TestCompressedMetadataAndAmbiguityAreFormatted formats and reparses a compressed position
// carrying CURRENT fix, RMC source, SOFTWARE origin, and course metadata, then checks each field
// and exact re-encoding. It repeats the round trip with a position whose coordinates have ambiguity
// level two, verifying that precision metadata is not lost when the wire coordinates are blanked.
func TestCompressedMetadataAndAmbiguityAreFormatted(t *testing.T) {
	compressed := &PositionPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Latitude: 49.5, Longitude: -72.75, SymbolTable: "/", SymbolID: ">", Compressed: true, Course: 88, Speed: 36.2, CompressionFix: "CURRENT", CompressionSource: "RMC", CompressionOrigin: "SOFTWARE"}
	line := packetString(compressed)
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatalf("ParseStrict(compressed) error = %v", err)
	}
	got, ok := packet.(*PositionPacket)
	if !ok || got.CompressionFix != "CURRENT" || got.CompressionSource != "RMC" || got.CompressionOrigin != "SOFTWARE" || got.Course != 88 {
		t.Fatalf("compressed fields = %#v", packet)
	}
	if packetString(got) != line {
		t.Errorf("compressed round-trip = %q, want %q", packetString(got), line)
	}

	ambiguous := &PositionPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: ">", Ambiguity: 2}
	line = packetString(ambiguous)
	packet, err = ParseStrict(line)
	if err != nil {
		t.Fatalf("ParseStrict(ambiguous) error = %v", err)
	}
	got, ok = packet.(*PositionPacket)
	if !ok || got.Ambiguity != 2 {
		t.Fatalf("ambiguity decode = %#v", packet)
	}
	if packetString(got) != line {
		t.Errorf("ambiguity round-trip = %q, want %q", packetString(got), line)
	}
}

// TestFrequencyAndCompressionVariantContracts checks frequency option combinations for CTCSS, DCS,
// narrow/wide bandwidth, offsets, tone burst, and range formatting. It also feeds compressed
// extension bytes directly to verify recognized GLL/GGA/RMC source codes, the OTHER fallback, and
// altitude extraction from the supported compressed extension form.
func TestFrequencyAndCompressionVariantContracts(t *testing.T) {
	frequency := parseFrequency("146.520MHz t100 C123 D023 l750 -060 R45m")
	if frequency == nil || frequency.Bandwidth != "narrow" ||
		frequency.ToneHz == nil || *frequency.ToneHz != 123 ||
		frequency.DCSCode == nil || *frequency.DCSCode != 23 ||
		frequency.OffsetKHz == nil || *frequency.OffsetKHz != -600 ||
		frequency.ToneBurstHz == nil || *frequency.ToneBurstHz != 1750 {
		t.Fatalf("frequency option variants = %+v", frequency)
	}
	singleRange := &FrequencyData{MHz: 146.52, Ranges: []FrequencyRange{{Value: 45, Unit: "m"}}}
	if got, want := formatFrequency(singleRange), "146.520MHz R45m"; got != want {
		t.Errorf("single frequency range = %q, want %q", got, want)
	}

	for _, tc := range []struct {
		typeByte byte
		want     string
	}{
		{33 + 8, "GLL"},
		{33 + 16, "GGA"},
		{33 + 24, "RMC"},
		{33, "OTHER"},
	} {
		position := &PositionPacket{}
		decodeCompressedExtensions(position, '!', '!', tc.typeByte)
		if position.CompressionSource != tc.want {
			t.Errorf("compressed source for type %d = %q, want %q", tc.typeByte, position.CompressionSource, tc.want)
		}
	}
	altitude := &PositionPacket{}
	decodeCompressedExtensions(altitude, '!', '!', 33+16)
	if altitude.Altitude == 0 {
		t.Error("GGA compressed extension did not decode altitude")
	}
	radioRange := &PositionPacket{}
	decodeCompressedExtensions(radioRange, '{', '!', 33)
	if radioRange.RadioRange == 0 {
		t.Error("compressed range marker did not decode range")
	}
	ordinaryCourse := &PositionPacket{}
	decodeCompressedExtensions(ordinaryCourse, '!', '!', 33)
	if ordinaryCourse.CompressionFix != "OLD" || ordinaryCourse.Course != 0 || ordinaryCourse.Speed != 0 {
		t.Errorf("ordinary compressed extension = %+v", ordinaryCourse)
	}

	for _, tc := range []struct {
		packet   *PositionPacket
		wantCS   string
		wantType byte
	}{
		{&PositionPacket{CompressionFix: "current", CompressionSource: "GLL", CompressionOrigin: "DIGIPEATER", Course: 90, Speed: 10}, "8@", 'P'},
		{&PositionPacket{RadioRange: 10}, "{6", '!'},
	} {
		coordinates, typeByte := encodeCompressedExtensions(tc.packet)
		if coordinates != tc.wantCS || typeByte != tc.wantType {
			t.Errorf("encoded compressed extension = %q,%q, want %q,%q", coordinates, typeByte, tc.wantCS, tc.wantType)
		}
	}
}
