package tnc2

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/hujiko/aprs-go/packet"
)

func encodeWeatherData(value *packet.WeatherData, complete bool) string {
	if value == nil {
		return ""
	}
	var builder strings.Builder
	if value.WindDirection != nil && value.WindSpeed != nil {
		if complete {
			fmt.Fprintf(&builder, "%03.0f/%03.0f", *value.WindDirection, *value.WindSpeed)
		} else {
			fmt.Fprintf(&builder, "c%03.0fs%03.0f", *value.WindDirection, *value.WindSpeed)
		}
	}
	fields := []struct {
		key   byte
		value *float64
		width int
	}{
		{'g', value.Gust, 3}, {'t', value.Temperature, 3}, {'r', value.RainLastHour, 3},
		{'p', value.RainLast24Hours, 3}, {'P', value.RainSinceMidnight, 3}, {'h', value.Humidity, 2},
		{'b', value.BarometricPressure, 5}, {'L', value.Luminosity, 3}, {'#', value.RawRainCounter, 3},
	}
	for _, field := range fields {
		if field.value != nil {
			if field.key == 'h' && math.Round(*field.value) == 100 {
				builder.WriteString("h00")
			} else {
				fmt.Fprintf(&builder, "%c%0*.0f", field.key, field.width, *field.value)
			}
		}
	}
	if value.SnowfallLast24Hrs != nil {
		fmt.Fprintf(&builder, "s%03.0f", *value.SnowfallLast24Hrs)
	}
	unknownKeys := make([]int, 0, len(value.UnknownFields))
	for key := range value.UnknownFields {
		unknownKeys = append(unknownKeys, int(key))
	}
	sort.Ints(unknownKeys)
	for _, key := range unknownKeys {
		fmt.Fprintf(&builder, "%c%s", byte(key), value.UnknownFields[byte(key)])
	}
	return builder.String()
}
