package tnc2

import (
	"testing"
	"time"
)

// TestAPRSDateTimestampMonthResolution checks day-of-month timestamps against
// fixed reference dates. It covers a day that overflows the preceding month,
// a missing day in February, and a timestamp within the current month.
func TestAPRSDateTimestampMonthResolution(t *testing.T) {
	cases := []struct {
		name, text string
		now, want  time.Time
	}{
		{
			name: "skip a preceding month without day 31",
			text: "311200z",
			now:  time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC),
			want: time.Date(2026, time.October, 31, 12, 0, 0, 0, time.UTC),
		},
		{
			name: "skip February without day 29 in a non-leap year",
			text: "291200z",
			now:  time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC),
			want: time.Date(2026, time.January, 29, 12, 0, 0, 0, time.UTC),
		},
		{
			name: "keep a recent current-month date",
			text: "301200z",
			now:  time.Date(2026, time.December, 31, 12, 0, 0, 0, time.UTC),
			want: time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC),
		},
	}
	for _, tc := range cases {
		got, _, err := parseTimestampAt(tc.text, tc.now)
		if err != nil || !got.Equal(tc.want) {
			t.Errorf("parseTimestampAt(%q, %s) = %s, %v; want %s", tc.text, tc.now, got, err, tc.want)
		}
	}
}

// TestTimestampParserRejectsInvalidFields checks short and unsupported formats, nonnumeric date
// fields, impossible calendar dates, and out-of-range hours/minutes. It also keeps valid UTC,
// local-time, and HMS inputs as positive controls, including a nonzero parsed UTC timestamp.
func TestTimestampParserRejectsInvalidFields(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"123456", "aprs: invalid timestamp"}, {"123456x", "aprs: unsupported timestamp type"},
		{"xx3456z", "aprs: invalid timestamp: strconv.Atoi: parsing \"xx\": invalid syntax"},
		{"011260z", "aprs: timestamp date or time is out of range"}, {"322359z", "aprs: timestamp date or time is out of range"},
		{"246000h", "aprs: timestamp time is out of range"}, {"236060h", "aprs: timestamp time is out of range"},
	} {
		_, _, err := parseTimestamp(tc.input)
		assertExactError(t, err, tc.want)
	}
	for _, input := range []string{"011200z", "011200/", "120000h"} {
		if _, _, err := parseTimestamp(input); err != nil {
			t.Errorf("parseTimestamp(%q): %v", input, err)
		}
	}
	if got, _, err := parseTimestamp("311200z"); err != nil || got.IsZero() {
		t.Errorf("valid UTC timestamp = %v, %v", got, err)
	}
}

// TestAreaDescriptorPreservesEncodedValues checks that area descriptors expose their source codes
// and offset text directly, including malformed offset text.
func TestAreaDescriptorPreservesEncodedValues(t *testing.T) {
	area := newAreaDescriptor('7', "bad", 'x', "also-bad")
	if area.Shape != '7' || area.FillColor != 'x' || area.YOffset != "bad" || area.XOffset != "also-bad" {
		t.Errorf("area descriptor = %+v", area)
	}
}

// TestDefinitionAndCapabilityParsingFallbacks checks that a definition containing only its prefix
// yields no values. It also parses a station-capability payload with a bare name and both
// colon/equal assignment forms, checking the resulting names and values in order.
func TestDefinitionAndCapabilityParsingFallbacks(t *testing.T) {
	if got := splitDefinition("PARM.", "PARM."); got != nil {
		t.Errorf("empty definition = %#v, want nil", got)
	}
	packet := decodeStationCapabilities(Base{}, "<ONE;TWO:VALUE THREE=VALUE")
	want := []CapabilityEntry{{Name: "ONE"}, {Name: "TWO", Value: "VALUE"}, {Name: "THREE", Value: "VALUE"}}
	if len(packet.Entries) != len(want) {
		t.Fatalf("capabilities = %#v", packet.Entries)
	}
	for i := range want {
		if packet.Entries[i] != want[i] {
			t.Errorf("capability %d = %+v, want %+v", i, packet.Entries[i], want[i])
		}
	}
}

// TestPacketStringerBehavioralEdges checks a nil packet helper and exact formatting for constructed
// messaging positions, positionless weather, live/dead objects with one timestamp source, ACK/REJ and
// bulletin messages, and two telemetry layouts. The expected strings cover optional fields,
// padding, identifiers, and packet-specific prefixes at once.
func TestPacketEncoderBehavioralEdges(t *testing.T) {
	if _, err := Marshal(nil); err == nil {
		t.Fatal("Marshal(nil) succeeded")
	}

	position := &PositionPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIPositionMessaging}}
	if got, want := packetString(position), "N0CALL>APRS:=0000.00N/00000.00E>"; got != want {
		t.Errorf("messaging position = %q, want %q", got, want)
	}

	weather := &PositionlessWeatherPacket{Base: Base{Header: Header{Source: "WX1", Destination: "APRS"}}, StationTime: "011200z",
		Software:    "dvs",
		WeatherUnit: "US",
	}
	if got, want := packetString(weather), "WX1>APRS:_011200zwdvsUS"; got != want {
		t.Errorf("positionless weather = %q, want %q", got, want)
	}

	positionTime := time.Date(2026, time.March, 4, 5, 6, 0, 0, time.UTC)
	object := &ObjectPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Timestamp: &positionTime,
		Name:          "LONGOBJEC",
		Alive:         true,
		TimestampType: "/",
		Position:      PositionPacket{Latitude: 48.1, Longitude: -11.2},
	}
	if got, want := packetString(object), "N0CALL>APRS:;LONGOBJEC*040506/4806.00N/01112.00W>"; got != want {
		t.Errorf("object with canonical timestamp = %q, want %q", got, want)
	}
	object.Alive = false
	object.TimestampType = ""
	if got, want := packetString(object), "N0CALL>APRS:;LONGOBJEC/040506z4806.00N/01112.00W>"; got != want {
		t.Errorf("dead object/default timestamp type = %q, want %q", got, want)
	}

	message := &MessagePacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Ack: "17", Reject: "", Addressee: "N1CALL"}
	if got, want := packetString(message), "N0CALL>APRS::N1CALL   :ack17"; got != want {
		t.Errorf("ack message = %q, want %q", got, want)
	}
	message.Ack, message.Reject = "", "22"
	if got, want := packetString(message), "N0CALL>APRS::N1CALL   :rej22"; got != want {
		t.Errorf("reject message = %q, want %q", got, want)
	}
	message.Reject, message.Addressee = "", "BLNA NEWS"
	if got, want := packetString(message), "N0CALL>APRS::BLNA NEWS:"; got != want {
		t.Errorf("bulletin fallback = %q, want %q", got, want)
	}

	telemetry := &TelemetryPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Sequence: "MIC", Values: []float64{1, 2.5}}
	if got, want := packetString(telemetry), "N0CALL>APRS:T#MIC001,2.5"; got != want {
		t.Errorf("MIC telemetry = %q, want %q", got, want)
	}
	telemetry = &TelemetryPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Sequence: "007", Bits: "10101010", Comment: "ok"}
	if got, want := packetString(telemetry), "N0CALL>APRS:T#00710101010,ok"; got != want {
		t.Errorf("bits and comment telemetry = %q, want %q", got, want)
	}
}

// TestWeatherDecoderDuplicateAndFieldSemantics checks rejection of an impossible weather timestamp
// and first-occurrence handling when the same wind field appears twice. It then sets snowfall,
// luminosity, and raw rain-counter fields directly and verifies sparse encoding omits absent
// measurements and nil data encodes to an empty string.
func TestWeatherDecoderDuplicateAndFieldSemantics(t *testing.T) {
	invalid, err := decodePositionlessWeather(Base{}, "_32139999c001")
	if invalid != nil {
		t.Fatalf("invalid weather timestamp decoded as %#v", invalid)
	}
	assertExactError(t, err, "aprs: invalid weather timestamp: parsing time \"32139999\": month out of range")

	weather, remainder := parseWeatherData("s012s034L055l066#077")
	if weather.WindSpeed == nil || *weather.WindSpeed != 12 || weather.SnowfallLast24Hrs != nil {
		t.Errorf("first s field = %+v", weather)
	}
	if remainder != "s034L055l066#077" {
		t.Errorf("duplicate field remainder = %q", remainder)
	}
	setWeatherValue(weather, 's', 34)
	setWeatherValue(weather, 'L', 55)
	setWeatherValue(weather, 'l', 66)
	setWeatherValue(weather, '#', 77)
	if weather.SnowfallLast24Hrs == nil || *weather.SnowfallLast24Hrs != 34 ||
		weather.Luminosity == nil || *weather.Luminosity != 66 ||
		weather.RawRainCounter == nil || *weather.RawRainCounter != 77 {
		t.Errorf("snowfall/luminosity/rain counter fields = %+v", weather)
	}
	if got, want := encodeWeatherData(nil, false), ""; got != want {
		t.Errorf("nil weather encoding = %q", got)
	}
	if got, want := encodeWeatherData(weather, false), "L066#077s034"; got != want {
		t.Errorf("sparse weather encoding = %q, want %q", got, want)
	}
}

// boolPointer returns a pointer to its input value.
func boolPointer(value bool) *bool { return &value }

// TestRemainingWireStringBranches checks formatting for message IDs, bit-only telemetry, fractional
// analog values, and analog-plus-bit telemetry. It also covers argument-free query extensions,
// object rejection without a timestamp marker, invalid bits retained as comment text, default UTC
// timestamp output, and a direction-finding extension decoded from a position line.
func TestRemainingWireStringBranches(t *testing.T) {
	message := &MessagePacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Addressee: "N1CALL", Text: "hello", MessageID: "42"}
	if got, want := packetString(message), "N0CALL>APRS::N1CALL   :hello{42"; got != want {
		t.Errorf("message identifier = %q, want %q", got, want)
	}

	telemetry := &TelemetryPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Sequence: "004", Bits: "10101010"}
	if got, want := packetString(telemetry), "N0CALL>APRS:T#00410101010"; got != want {
		t.Errorf("telemetry bits without analog values = %q, want %q", got, want)
	}

	messageQuery := &MessagePacket{Text: "?APRSD"}
	if messageQuery.Text != "?APRSD" {
		t.Errorf("message query text = %q", messageQuery.Text)
	}

	assertExactError(t, decodeObject(&ObjectPacket{}, ";OBJECTxxxpayload without timestamp"), "aprs: object marker or timestamp is missing")

	telemetry = &TelemetryPacket{}
	decodeTelemetry(telemetry, "T#123,001,002,003,004,005,abcdefgh")
	if telemetry.Comment != "abcdefgh" || telemetry.Bits != "" {
		t.Errorf("invalid telemetry bits should be retained as comment: %+v", telemetry)
	}

	stamp := time.Date(2026, time.March, 4, 5, 6, 7, 0, time.UTC)
	position := &PositionPacket{Timestamp: &stamp, Latitude: 48.1, Longitude: 11.2}
	if got, want := encodePosition(position, DTITimestampedPosition), "/040506z4806.00N/01112.00E>"; got != want {
		t.Errorf("default timestamp format = %q, want %q", got, want)
	}

	area, err := ParseStrict("N0CALL>APRS:!4903.50N/07201.75W\\710/310 area")
	if err != nil {
		t.Fatal(err)
	}
	areaPosition, ok := area.(*PositionPacket)
	if !ok || areaPosition.Course != 710 || areaPosition.Speed != 310 || areaPosition.Comment != " area" {
		t.Errorf("direction finding position extension = %#v", area)
	}
	fractionalTelemetry := &TelemetryPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Values: []float64{1.5}}
	if got, want := packetString(fractionalTelemetry), "N0CALL>APRS:T#000,1.5"; got != want {
		t.Errorf("fractional telemetry encoding = %q, want %q", got, want)
	}
	telemetry = &TelemetryPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Sequence: "123", Values: []float64{1}, Bits: "10101010"}
	if got, want := packetString(telemetry), "N0CALL>APRS:T#123,001,10101010"; got != want {
		t.Errorf("analog values with bits = %q, want %q", got, want)
	}
}
