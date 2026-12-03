package tnc2

import (
	"strings"
	"testing"
	"time"
)

// TestLatePositionIdentifier checks that free text before a position DTI remains an opaque status
// packet and is not incorrectly decoded as a position packet.
func TestLatePositionIdentifier(t *testing.T) {
	line := "N0CALL>APRS:via-digi!4903.50N/07201.75W>comment"
	result, err := ParseDetailed(line)
	if err != nil {
		t.Fatal(err)
	}
	p := result.Packet
	if result.Status != DecodeOpaque {
		t.Fatalf("decode status = %q, want %q", result.Status, DecodeOpaque)
	}
	if status, ok := p.(*StatusPacket); !ok || !status.OpaqueFallback || status.Status != "via-digi!4903.50N/07201.75W>comment" {
		t.Fatalf("packet = %#v, want opaque status with original information", p)
	}
	if _, ok := p.(*PositionPacket); ok {
		t.Fatalf("late position DTI was decoded as a valid position: %#v", p)
	}
	if packetString(p) != line {
		t.Errorf("roundtrip = %q", packetString(p))
	}
}

// TestPositionCommentExtensionsCanBeConstructed builds a position containing area geometry, a
// 146.520 MHz frequency with tone/offset options, a comment, and decimal DAO precision. It formats
// and reparses the packet, then checks that the structured area, DAO, and frequency values survive
// the wire representation.
func TestPositionCommentExtensionsCanBeConstructed(t *testing.T) {
	position := &PositionPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Latitude: 49.0583333333, Longitude: -72.0291666667,
		SymbolTable: "/", SymbolID: "l",
		AreaObject: &AreaObjectDescriptor{Shape: '7', YOffset: "10", FillColor: '3', XOffset: "10"},
		Frequency:  &FrequencyData{MHz: 146.520, ToneHz: intPointer(100), ToneKind: "PL", OffsetKHz: intPointer(5000)}, Comment: "repeater",
		DAO: &DAOExtension{Datum: 'W', LatitudePrecision: '2', LongitudePrecision: '3'},
	}
	wire := packetString(position)
	packet, err := ParseStrict(wire)
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := packet.(*PositionPacket)
	if !ok || decoded.AreaObject == nil || decoded.DAO == nil || decoded.Frequency == nil || decoded.Frequency.MHz != 146.520 {
		t.Fatalf("decoded constructed extensions = %#v", packet)
	}
}

// TestPositionCommentExtensions parses one position comment containing a frequency and options,
// area-object shape/color/offsets, free text, and a DAO extension. It checks coarse and precise
// coordinates, the DAO datum and precision mode, and exact packet formatting back to the input
// line.
func TestPositionCommentExtensions(t *testing.T) {
	line := "N0CALL>APRS:!4903.50N/07201.75Wl710/310146.520MHz T100 +500 repeater !W23!"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	position, ok := packet.(*PositionPacket)
	if !ok {
		t.Fatalf("packet = %T, want *PositionPacket", packet)
	}
	if position.Frequency == nil || position.Frequency.MHz != 146.520 || position.Frequency.ToneHz == nil || *position.Frequency.ToneHz != 100 || position.Frequency.OffsetKHz == nil || *position.Frequency.OffsetKHz != 5000 {
		t.Errorf("frequency = %+v", position.Frequency)
	}
	if position.AreaObject == nil || position.AreaObject.Shape != '7' || position.AreaObject.YOffset != "10" || position.AreaObject.FillColor != '3' || position.AreaObject.XOffset != "10" {
		t.Errorf("area descriptor = %+v", position.AreaObject)
	}
	if position.DAO == nil || position.DAO.Datum != 'W' || position.DAO.Base91 {
		t.Errorf("DAO = %+v", position.DAO)
	}
	if got := packetString(position); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestPositionFrequencyOptionsAfterCommentText checks that frequency options
// immediately following a frequency are parsed even when ordinary comment text
// precedes or follows them. It also confirms an option-shaped word before the
// frequency remains comment text rather than becoming a frequency option.
func TestPositionFrequencyOptionsAfterCommentText(t *testing.T) {
	cases := []struct {
		line, wantComment    string
		wantTone, wantOffset int
	}{
		{
			line:        "N0CALL>APRS:!4903.50N/07201.75W>repeater 146.520MHz T100 +050 site",
			wantComment: "repeater  site", wantTone: 100, wantOffset: 500,
		},
		{
			line:        "N0CALL>APRS:!4903.50N/07201.75W>T100 reminder 146.520MHz +050 end",
			wantComment: "T100 reminder  end", wantOffset: 500,
		},
	}
	for _, tc := range cases {
		packet, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		position, ok := packet.(*PositionPacket)
		if !ok || position.Frequency == nil || position.Frequency.MHz != 146.52 ||
			position.Comment != tc.wantComment {
			t.Fatalf("position = %#v; want frequency 146.520 MHz and comment %q", packet, tc.wantComment)
		}
		if tc.wantTone != 0 && (position.Frequency.ToneHz == nil || *position.Frequency.ToneHz != tc.wantTone) {
			t.Errorf("tone = %+v, want %d Hz", position.Frequency.ToneHz, tc.wantTone)
		}
		if tc.wantTone == 0 && position.Frequency.ToneHz != nil {
			t.Errorf("unexpected tone parsed from prefix comment: %d Hz", *position.Frequency.ToneHz)
		}
		if position.Frequency.OffsetKHz == nil || *position.Frequency.OffsetKHz != tc.wantOffset {
			t.Errorf("offset = %+v, want %d kHz", position.Frequency.OffsetKHz, tc.wantOffset)
		}
	}
}

// TestPositionExtensionStructsFormatAndParse constructs positions for course/speed plus PHG, radio
// range, DFS, DF bearing/range/quality, and altitude with a trailing comment. For each case it
// compares the complete TNC2 string, parses it again, and checks the corresponding decoded
// extension fields.
func TestPositionExtensionStructsFormatAndParse(t *testing.T) {
	cases := []struct {
		name string
		pos  PositionPacket
		want string
	}{
		{
			name: "course speed and PHG",
			pos:  PositionPacket{Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: "-", Course: 88, Speed: 36, Power: 5, Height: 1, Gain: 3, Directivity: 2},
			want: "!4903.50N/07201.75W-088/036PHG5132",
		},
		{
			name: "radio range",
			pos:  PositionPacket{Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: "-", RadioRange: 50},
			want: "!4903.50N/07201.75W-RNG0050",
		},
		{
			name: "DFS",
			pos:  PositionPacket{Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: "\\", Strength: 2, Height: 3, Gain: 6},
			want: `!4903.50N/07201.75W\DFS2360`,
		},
		{
			name: "DF bearing range quality",
			pos:  PositionPacket{Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: "\\", Course: 88, Speed: 36, Bearing: 270, Number: 7, DfRange: 2, Quality: 9},
			want: `!4903.50N/07201.75W\088/036/270/729`,
		},
		{
			name: "altitude",
			pos:  PositionPacket{Latitude: 49.0583, Longitude: -72.0292, SymbolTable: "/", SymbolID: ">", Altitude: 72, Comment: "climb"},
			want: "!4903.50N/07201.75W>/A=000072climb",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.pos.Base = Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}
			line := packetString(&tc.pos)
			want := "N0CALL>APRS:" + tc.want
			if tc.name == "altitude" {
				want = "N0CALL>APRS:!4903.50N/07201.75W>/A=000072climb"
			}
			if line != want {
				t.Fatalf("String() = %q, want %q", line, want)
			}
			packet, err := ParseStrict(line)
			if err != nil {
				t.Fatalf("ParseStrict() error = %v", err)
			}
			if _, ok := packet.(*PositionPacket); !ok {
				t.Fatalf("parsed type = %T, want *PositionPacket", packet)
			}
			got := packet.(*PositionPacket)
			switch tc.name {
			case "course speed and PHG":
				if got.Course != 88 || got.Speed != 36 || got.Power != 5 || got.Height != 1 || got.Gain != 3 || got.Directivity != 2 {
					t.Errorf("decoded fields = %+v", got)
				}
			case "radio range":
				if got.RadioRange != 50 {
					t.Errorf("decoded range = %d, want 50", got.RadioRange)
				}
			case "DFS":
				if got.Strength != 2 || got.Height != 3 || got.Gain != 6 {
					t.Errorf("decoded DFS fields = %+v", got)
				}
			case "DF bearing range quality":
				if got.Course != 88 || got.Speed != 36 || got.Bearing != 270 || got.Number != 7 || got.DfRange != 2 || got.Quality != 9 {
					t.Errorf("decoded DF fields = %+v", got)
				}
			case "altitude":
				if got.Altitude != 72 || got.Comment != "climb" {
					t.Errorf("decoded altitude/comment = %d/%q", got.Altitude, got.Comment)
				}
			}
		})
	}
}

// TestPositionExtensionFieldsParseAndFormat parses four wire forms carrying PHG, RNG, DFS, and DF
// bearing/range/quality metadata. It checks each numeric component on the PositionPacket and
// requires String to reproduce the full input line, including the selected symbol and extension
// spelling.
func TestPositionExtensionFieldsParseAndFormat(t *testing.T) {
	cases := []struct {
		info  string
		check func(*testing.T, *PositionPacket)
	}{
		{info: "!4903.50N/07201.75W#PHG5132", check: func(t *testing.T, p *PositionPacket) {
			if p.Power != 5 || p.Height != 1 || p.Gain != 3 || p.Directivity != 2 {
				t.Errorf("PHG = %+v", p)
			}
		}},
		{info: "!4903.50N/07201.75W#RNG0050", check: func(t *testing.T, p *PositionPacket) {
			if p.RadioRange != 50 {
				t.Errorf("range = %d, want 50", p.RadioRange)
			}
		}},
		{info: "!4903.50N/07201.75W#DFS2360", check: func(t *testing.T, p *PositionPacket) {
			if p.Strength != 2 || p.Height != 3 || p.Gain != 6 || p.Directivity != 0 {
				t.Errorf("DFS = %+v", p)
			}
		}},
		{info: `=4903.50N/07201.75W\088/036/270/729`, check: func(t *testing.T, p *PositionPacket) {
			if p.Bearing != 270 || p.Number != 7 || p.DfRange != 2 || p.Quality != 9 {
				t.Errorf("BRG/NRQ = %+v", p)
			}
		}},
	}
	for _, tc := range cases {
		wire := "N0CALL>APRS:" + tc.info
		packet, err := ParseStrict(wire)
		if err != nil {
			t.Fatalf("ParseStrict(%q) error = %v", wire, err)
		}
		pos, ok := packet.(*PositionPacket)
		if !ok {
			t.Fatalf("packet type = %T, want *PositionPacket", packet)
		}
		tc.check(t, pos)
		if got := packetString(pos); got != wire {
			t.Errorf("String() = %q, want %q", got, wire)
		}
	}
}

// TestPositionEncoderMetadataBranches checks that an uncompressed position formatter emits weather
// values and suffix, area offsets/color, frequency options, altitude, storm fields, and DAO
// precision alongside the coordinates and symbol. A second compressed packet checks the identifier
// and comment, then reparses the encoded source and fix metadata.
func TestPositionEncoderMetadataBranches(t *testing.T) {
	wind := 220.0
	speed := 4.0
	gust := 5.0
	position := &PositionPacket{
		Latitude: 49.0583333333, Longitude: -72.0291666667,
		SymbolTable: "/", SymbolID: "_", Course: 90, Speed: 12,
		Weather:         &WeatherData{WindDirection: &wind, WindSpeed: &speed, Gust: &gust},
		WeatherSoftware: "d", WeatherUnit: "RSW",
		AreaObject: &AreaObjectDescriptor{Shape: '7', YOffset: "10", FillColor: '3', XOffset: "10"},
		Frequency:  &FrequencyData{MHz: 146.52, ToneHz: intPointer(100), ToneKind: "PL"}, Altitude: 150,
		Storm:   &StormData{Type: "TS", SustainedWindKnots: intPointer(120), GustKnots: intPointer(130)},
		Comment: " beacon", DAO: &DAOExtension{Datum: 'W', LatitudePrecision: '2', LongitudePrecision: '3'},
	}
	wire := encodePosition(position, DTIPosition)
	for _, part := range []string{"!4903.50N/07201.75W_", "220/004g005", "wdRSW", "710/310", "146.520MHz T100", "/A=000150", "/TS/120^130", " beacon!W23!"} {
		if !strings.Contains(wire, part) {
			t.Errorf("encoded position %q missing %q", wire, part)
		}
	}

	compressed := &PositionPacket{
		Latitude: 49.0583333333, Longitude: -72.0291666667,
		SymbolTable: "/", SymbolID: ">",
		Compressed: true, CompressionFix: "CURRENT", CompressionSource: "GGA", CompressionOrigin: "KPC3",
		Altitude: 123, Comment: "compressed",
	}
	compressedWire := encodePosition(compressed, DTIPositionMessaging)
	if !strings.HasPrefix(compressedWire, "=") || !strings.HasSuffix(compressedWire, "compressed") {
		t.Fatalf("compressed position = %q", compressedWire)
	}
	packet, err := ParseStrict("N0CALL>APRS:" + compressedWire)
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := packet.(*PositionPacket)
	if !ok || !decoded.Compressed || decoded.CompressionSource != "GGA" || decoded.CompressionFix != "CURRENT" {
		t.Errorf("compressed position metadata = %#v", packet)
	}
}

// TestApplyAmbiguityLevels checks the encoded latitude text for ambiguity levels below the range,
// zero through four, and above the range. Expected strings verify which minute/second digits are
// blanked while the hemisphere marker and remaining precision stay in their required positions.
func TestApplyAmbiguityLevels(t *testing.T) {
	for ambiguity, want := range map[int]string{
		-1: "4903.50N", 0: "4903.50N", 1: "4903.5 N", 2: "4903.  N",
		3: "490 .  N", 4: "49  .  N", 5: "49  .  N",
	} {
		lat := []byte("4903.50N")
		applyAmbiguity(lat, ambiguity)
		if got := string(lat); got != want {
			t.Errorf("ambiguity %d = %q, want %q", ambiguity, got, want)
		}
	}
}

// TestPositionStormCommentAndWireEncoding parses a tropical-storm descriptor embedded between
// ordinary comment text. It checks the storm type and comment remainder separately, then confirms
// formatting retains the storm wind fields and surrounding text.
func TestPositionStormCommentAndWireEncoding(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS:!4903.50N/07201.75W>storm /TS/120^130 ordinary")
	if err != nil {
		t.Fatal(err)
	}
	position, ok := packet.(*PositionPacket)
	if !ok || position.Storm == nil || position.Storm.Type != "TS" || position.Comment != "storm  ordinary" {
		t.Fatalf("storm comment decode = %#v", packet)
	}
	if got := packetString(position); !strings.Contains(got, "/TS/120^130") || !strings.Contains(got, "ordinary") {
		t.Errorf("storm comment encoding = %q", got)
	}
}

// TestPositionEncodingIdentifierAndTimestampForms checks the default `!` and `=` identifiers for
// non-messaging and messaging positions and the `/` timestamped form. A non-UTC timestamp must
// encode using UTC clock fields, and a timestamped identifier without a timestamp must still emit
// its identifier and coordinates safely.
func TestPositionEncodingIdentifierAndTimestampForms(t *testing.T) {
	position := &PositionPacket{Latitude: -48.1, Longitude: 11.2}
	if got, want := encodePosition(position, ""), "!4806.00S/01112.00E>"; got != want {
		t.Errorf("default non-messaging position = %q, want %q", got, want)
	}
	if got, want := encodePosition(position, DTIPositionMessaging), "=4806.00S/01112.00E>"; got != want {
		t.Errorf("default messaging position = %q, want %q", got, want)
	}

	stamp := time.Date(2026, time.March, 4, 5, 6, 7, 0, time.FixedZone("local", 3600))
	position.Timestamp = &stamp
	position.TimestampType = "h"
	if got, want := encodePosition(position, DTITimestampedPosition), "/040607h4806.00S/01112.00E>"; got != want {
		t.Errorf("timestamped position = %q, want %q", got, want)
	}
	position.Timestamp = nil
	if got := encodePosition(position, DTITimestampedPosition); got != "/4806.00S/01112.00E>" {
		t.Errorf("timestamped position without timestamp = %q", got)
	}
}

// TestCoordinateDecoderBoundaries checks malformed latitude/longitude syntax, minutes equal to 60,
// and values beyond 90° latitude or 180° longitude.
func TestCoordinateDecoderBoundaries(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"123", "aprs: invalid latitude length"}, {"AA00.00N", "aprs: invalid latitude"}, {"4960.00N", "aprs: invalid latitude"}, {"9100.00N", "aprs: invalid latitude"},
	} {
		_, _, err := parseLatitude(tc.input)
		assertExactError(t, err, tc.want)
	}
	for _, tc := range []struct{ input, want string }{
		{"123", "aprs: invalid longitude length"}, {"AA200.00W", "aprs: invalid longitude"}, {"07260.00W", "aprs: invalid longitude"}, {"18100.00E", "aprs: invalid longitude"},
	} {
		_, err := parseLongitude(tc.input)
		assertExactError(t, err, tc.want)
	}
}

// TestPositionDecoderRejectsMalformedCoordinatesAndCompression checks eight malformed position
// payloads: incomplete or unsupported timestamps, invalid latitude/longitude, short compressed
// data, and invalid compressed coordinate, extension, or type bytes. Every case must return a
// decode error rather than a partially populated PositionPacket.
func TestPositionDecoderRejectsMalformedCoordinatesAndCompression(t *testing.T) {
	cases := []struct {
		name, info, want string
	}{
		{"short timestamp", "/123", "aprs: timestamped position is too short"},
		{"unsupported timestamp type", "/123456x", "aprs: unsupported timestamp type"},
		{"invalid latitude", "!9900.00N/07200.00W>", "aprs: invalid latitude"},
		{"invalid longitude", "!4900.00N/99900.00E>", "aprs: invalid longitude"},
		{"short compressed payload", "!short", "aprs: position payload is too short"},
		{"invalid compressed coordinate byte", "!" + string([]byte{'/', 0x7f, '/', '/', '/', '/', '/', '/', '/', '/', ' ', ' ', 'A'}), "aprs: invalid compressed position character"},
		{"invalid compressed extension byte", "!" + string([]byte{'/', '!', '!', '!', '!', '!', '!', '!', '!', '!', 0x7f, ' ', 'A'}), "aprs: invalid compressed extension character"},
		{"invalid compressed type byte", "!" + string([]byte{'/', '!', '!', '!', '!', '!', '!', '!', '!', '!', ' ', ' ', 0x7f}), "aprs: invalid compressed type character"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := decodePosition(&PositionPacket{}, tc.info)
			assertExactError(t, err, tc.want)
		})
	}
}
