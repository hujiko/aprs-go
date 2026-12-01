package tnc2

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// newRawWeatherPacket creates a raw weather packet from its identifier and raw text.
func newRawWeatherPacket(base packetBase, format, raw string) *rawWeatherPacket {
	return &rawWeatherPacket{
		Base:    base,
		RawData: strings.TrimPrefix(format, string(base.DataTypeID)) + raw,
	}
}

// decodePositionlessWeather parses a positionless weather report from info.
// It returns an error when the report does not contain valid weather data.
func decodePositionlessWeather(base packetBase, info string) (*positionlessWeatherPacket, error) {
	if len(info) < 9 {
		return nil, fmt.Errorf("aprs: positionless weather packet is too short")
	}
	stationTime := info[1:9]
	if _, err := time.ParseInLocation("01021504", stationTime, time.UTC); err != nil {
		return nil, fmt.Errorf("aprs: invalid weather timestamp: %w", err)
	}
	packet := &positionlessWeatherPacket{Base: base, StationTime: stationTime}
	data := info[9:]
	if index := strings.Index(data, "w"); index >= 0 {
		weather, _ := parseWeatherData(data[:index])
		packet.WeatherData = *weather
		// Unknown weather fields are intentionally discarded after parsing the
		// fields this model supports.
		data = data[index+1:]
		packet.Software, packet.WeatherUnit = parseWeatherSuffix(data)
		packet.HasWeatherSuffixMarker = true
	} else {
		var unparsed string
		weather, unparsed := parseWeatherData(data)
		packet.WeatherData = *weather
		if unparsed != "" {
			if software, unit := parseWeatherSuffix(unparsed); unit != "" {
				packet.Software, packet.WeatherUnit = software, unit
			}
		}
	}
	if packet.WindSpeed != nil {
		packet.WindSpeedUnit = "mph"
	}
	return packet, nil
}

// parseWeatherSuffix extracts optional software and unit metadata from a weather
// report suffix, returning empty strings for absent values.
func parseWeatherSuffix(suffix string) (software, unit string) {
	if len(suffix) >= 3 && strings.ContainsRune("dMPSWX", rune(suffix[0])) && len(suffix[1:]) >= 2 && len(suffix[1:]) <= 4 {
		return suffix[:1], suffix[1:]
	}
	return "", suffix
}

// parseWeatherData reads supported APRS weather fields from data and returns the
// populated values together with unconsumed trailing text.
func parseWeatherData(data string) (*weatherData, string) {
	weather := &weatherData{UnknownFields: make(map[byte]string)}
	seen := make(map[byte]bool)
	if len(data) >= 7 && data[3] == '/' {
		if number, ok := parseWeatherValue(data[:3]); ok {
			weather.WindDirection = floatPtr(number)
			seen['c'] = true
		}
		if number, ok := parseWeatherValue(data[4:7]); ok {
			weather.WindSpeed = floatPtr(number)
			weather.WindSpeedUnit = "knots"
			seen['s'] = true
		}
		data = data[7:]
	}
	for len(data) > 0 {
		key := data[0]
		width := weatherFieldWidth(key)
		if width == 0 || len(data) < width+1 {
			return weather, data
		}
		if seen[key] {
			return weather, data
		}
		value := data[1 : width+1]
		seen[key] = true
		number, ok := parseWeatherValue(value)
		if ok {
			setWeatherValue(weather, key, number)
		} else {
			weather.UnknownFields[key] = value
		}
		data = data[width+1:]
	}
	return weather, ""
}

// weatherFieldWidth returns the number of characters in the encoded value for key,
// or zero when key does not identify a supported weather field.
func weatherFieldWidth(key byte) int {
	switch key {
	case 'c', 's', 'g', 't', 'r', 'p', 'P', 'L', 'l', '#':
		return 3
	case 'h':
		return 2
	case 'b':
		return 5
	default:
		return 0
	}
}

// parseWeatherValue converts an encoded weather value to float64 and reports
// whether conversion succeeded.
func parseWeatherValue(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, ".Vv") {
		return 0, false
	}
	number, err := strconv.ParseFloat(value, 64)
	return number, err == nil
}

// setWeatherValue assigns value to the WeatherData field identified by key.
func setWeatherValue(weather *weatherData, key byte, value float64) {
	switch key {
	case 'c':
		weather.WindDirection = floatPtr(value)
	case 's':
		if weather.WindSpeed == nil {
			weather.WindSpeed = floatPtr(value)
			weather.WindSpeedUnit = "mph"
		} else {
			weather.SnowfallLast24Hrs = floatPtr(value)
		}
	case 'g':
		weather.Gust = floatPtr(value)
	case 't':
		weather.Temperature = floatPtr(value)
	case 'r':
		weather.RainLastHour = floatPtr(value)
	case 'p':
		weather.RainLast24Hours = floatPtr(value)
	case 'P':
		weather.RainSinceMidnight = floatPtr(value)
	case 'h':
		if value == 0 {
			value = 100
		}
		weather.Humidity = floatPtr(value)
	case 'b':
		weather.BarometricPressure = floatPtr(value)
	case 'L', 'l':
		weather.Luminosity = floatPtr(value)
	case '#':
		weather.RawRainCounter = floatPtr(value)
	}
}

// floatPtr returns a pointer to value.
func floatPtr(value float64) *float64 { return &value }
