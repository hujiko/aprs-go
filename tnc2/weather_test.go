package tnc2

import "testing"

// TestCompleteWeatherReportDecodeAndFormat parses a positioned weather report containing wind
// direction/speed/gust, temperature, three rain counters, humidity, pressure, and a unit suffix. It
// checks each optional measurement separately, verifies the source/destination and unit metadata,
// and requires exact wire-format round-tripping.
func TestCompleteWeatherReportDecodeAndFormat(t *testing.T) {
	line := "N0CALL>APRS:!4903.50N/07201.75W_220/004g005t077r000p000P012h50b09900wRSW"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	position, ok := packet.(*PositionPacket)
	if !ok || position.Weather == nil {
		t.Fatalf("packet = %#v, want position packet with weather", packet)
	}
	if position.Source != "N0CALL" || position.Destination != "APRS" ||
		!equalFloatPointer(position.Weather.WindDirection, 220) || !equalFloatPointer(position.Weather.WindSpeed, 4) ||
		!equalFloatPointer(position.Weather.Gust, 5) || !equalFloatPointer(position.Weather.Temperature, 77) ||
		!equalFloatPointer(position.Weather.RainLastHour, 0) || !equalFloatPointer(position.Weather.RainLast24Hours, 0) ||
		!equalFloatPointer(position.Weather.RainSinceMidnight, 12) || !equalFloatPointer(position.Weather.Humidity, 50) ||
		!equalFloatPointer(position.Weather.BarometricPressure, 9900) || position.WeatherSoftware != "" || position.WeatherUnit != "RSW" {
		t.Fatalf("weather decode = %+v, software:%q unit:%q", position.Weather, position.WeatherSoftware, position.WeatherUnit)
	}
	if got := packetString(position); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestPositionlessWeatherDecodeAndFormat parses a report beginning with the positionless weather
// DTI and checks station time plus the same wind, temperature, rain, humidity, and pressure values
// as the positioned form. It also checks unit metadata and exact re-encoding without introducing
// coordinates.
func TestPositionlessWeatherDecodeAndFormat(t *testing.T) {
	line := "WX1>APRS:_10090556c220s004g005t077r000p000P012h50b09900wRSW"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	weather, ok := packet.(*PositionlessWeatherPacket)
	if !ok {
		t.Fatalf("packet = %T, want *PositionlessWeatherPacket", packet)
	}
	if weather.Source != "WX1" || weather.Destination != "APRS" || weather.StationTime != "10090556" ||
		!equalFloatPointer(weather.WindDirection, 220) || !equalFloatPointer(weather.WindSpeed, 4) ||
		!equalFloatPointer(weather.Gust, 5) || !equalFloatPointer(weather.Temperature, 77) ||
		!equalFloatPointer(weather.RainLastHour, 0) || !equalFloatPointer(weather.RainLast24Hours, 0) ||
		!equalFloatPointer(weather.RainSinceMidnight, 12) || !equalFloatPointer(weather.Humidity, 50) ||
		!equalFloatPointer(weather.BarometricPressure, 9900) || weather.Software != "" || weather.WeatherUnit != "RSW" {
		t.Fatalf("weather decode = %+v", weather)
	}
	if got := packetString(weather); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestPositionlessWeatherWithoutSuffixMarker parses a minimal positionless report that ends after
// wind direction and speed. It verifies those measurements remain available, software/unit metadata
// stay empty, and formatting does not add a missing suffix marker.
func TestPositionlessWeatherWithoutSuffixMarker(t *testing.T) {
	line := "WX1>APRS:_10090556c220s004"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	weather, ok := packet.(*PositionlessWeatherPacket)
	if !ok {
		t.Fatalf("packet = %T, want *PositionlessWeatherPacket", packet)
	}
	if weather.Software != "" || weather.WeatherUnit != "" ||
		!equalFloatPointer(weather.WindDirection, 220) || !equalFloatPointer(weather.WindSpeed, 4) {
		t.Fatalf("weather decode = %+v, want wind fields without suffix metadata", weather)
	}
	if got := packetString(weather); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestPositionlessWeatherCanBeConstructed starts from structured station time, wind, gust,
// temperature, software, and unit fields rather than raw input. It checks the complete expected
// wire string, reparses it, and compares the resulting packet fields with the constructed values.
func TestPositionlessWeatherCanBeConstructed(t *testing.T) {
	windDirection, windSpeed, gust, temperature := 220.0, 4.0, 5.0, 77.0
	packet := &PositionlessWeatherPacket{Base: Base{Header: Header{Source: "WX1", Destination: "APRS"}}, StationTime: "10090556",
		WeatherData: WeatherData{
			WindDirection: &windDirection, WindSpeed: &windSpeed, Gust: &gust, Temperature: &temperature,
		},
		Software:    "d",
		WeatherUnit: "RSW",
	}
	line := packetString(packet)
	if want := "WX1>APRS:_10090556c220s004g005t077wdRSW"; line != want {
		t.Fatalf("String() = %q, want %q", line, want)
	}
	parsed, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := parsed.(*PositionlessWeatherPacket)
	if !ok || got.Source != "WX1" || got.Destination != "APRS" || got.StationTime != packet.StationTime ||
		!equalFloatPointer(got.WindDirection, windDirection) || !equalFloatPointer(got.WindSpeed, windSpeed) ||
		!equalFloatPointer(got.Gust, gust) || !equalFloatPointer(got.Temperature, temperature) || got.Software != "d" || got.WeatherUnit != "RSW" {
		t.Fatalf("parsed constructed weather = %#v", parsed)
	}
}

// TestRawWeatherReports covers the `!!`, `#`, `$ULTW`, and `*` raw-weather encodings and checks the
// identifier/payload split for each one. The source and destination must remain intact, and each
// packet's String output must reproduce the original binary/text payload exactly.
func TestRawWeatherReports(t *testing.T) {
	for _, tc := range []struct{ line, format, raw string }{
		{"WX1>APRS:!!006B005803500000----03E9--------002105140000005D", "!", "!006B005803500000----03E9--------002105140000005D"},
		{"WX1>APRS:#50B7500820082", "#", "50B7500820082"},
		{"WX1>APRS:$ULTW0031003702CE0069----000086A00001----011901CC00000005", "$ULTW", "0031003702CE0069----000086A00001----011901CC00000005"},
		{"WX1>APRS:*7007600000000", "*", "7007600000000"},
	} {
		line := tc.line
		packet, err := ParseStrict(line)
		if err != nil {
			t.Errorf("ParseStrict(%q): %v", line, err)
			continue
		}
		weather, ok := packet.(*RawWeatherPacket)
		if !ok {
			t.Errorf("ParseStrict(%q) = %T, want *RawWeatherPacket", line, packet)
			continue
		}
		wantRaw := tc.raw
		if tc.format == "$ULTW" {
			wantRaw = "ULTW" + tc.raw
		}
		wantDataTypeID := tc.format[:1]
		if weather.Source != "WX1" || weather.Destination != "APRS" || string(weather.DataTypeID) != wantDataTypeID || weather.RawData != wantRaw {
			t.Errorf("raw weather fields = %+v, want format %q raw %q", weather, tc.format, tc.raw)
		}
		if got := packetString(weather); got != line {
			t.Errorf("String() = %q, want %q", got, line)
		}
	}
}

func equalFloatPointer(value *float64, want float64) bool {
	return value != nil && *value == want
}
