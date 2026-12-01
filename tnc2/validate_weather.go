package tnc2

import (
	"errors"
	"fmt"
	"math"
	"time"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func validPositionlessWeatherTimestamp(value string) bool {
	if _, err := time.ParseInLocation("01021504", value, time.UTC); err == nil {
		return true
	}
	_, _, err := parseTimestamp(value)
	return err == nil
}
func validateWeatherData(value *packetmodel.WeatherData, windSpeedUnit string) error {
	if value == nil {
		return nil
	}
	if (value.WindDirection == nil) != (value.WindSpeed == nil) {
		return errors.New("aprs: weather wind direction and speed must be provided together")
	}
	if value.SnowfallLast24Hrs != nil {
		return errors.New("aprs: snowfall is not supported by strict TNC2 encoding because its field is ambiguous with wind speed")
	}
	if value.WindSpeedUnit != "" && value.WindSpeedUnit != windSpeedUnit {
		return fmt.Errorf("aprs: weather encoder requires %s wind speed, got %q", windSpeedUnit, value.WindSpeedUnit)
	}
	if value.WindSpeed == nil && value.WindSpeedUnit != "" {
		return errors.New("aprs: weather wind-speed unit requires a wind-speed value")
	}
	fields := []struct {
		name  string
		value *float64
		min   float64
		max   float64
	}{
		{"wind direction", value.WindDirection, 0, 360}, {"wind speed", value.WindSpeed, 0, 999},
		{"gust", value.Gust, 0, 999}, {"temperature", value.Temperature, -99, 999},
		{"last-hour rain", value.RainLastHour, 0, 999}, {"24-hour rain", value.RainLast24Hours, 0, 999},
		{"midnight rain", value.RainSinceMidnight, 0, 999}, {"humidity", value.Humidity, 0, 100},
		{"barometric pressure", value.BarometricPressure, 0, 99999}, {"luminosity", value.Luminosity, 0, 999},
		{"snowfall", value.SnowfallLast24Hrs, 0, 999}, {"raw rain counter", value.RawRainCounter, 0, 999},
	}
	for _, field := range fields {
		if field.value == nil {
			continue
		}
		number := *field.value
		rounded := math.Round(number)
		if math.IsNaN(number) || math.IsInf(number, 0) || rounded < field.min || rounded > field.max {
			return fmt.Errorf("aprs: invalid weather %s %g", field.name, number)
		}
		if field.name == "humidity" && rounded == 0 {
			return errors.New("aprs: zero humidity cannot be represented because TNC2 h00 means 100 percent")
		}
	}
	for key, fieldValue := range value.UnknownFields {
		width := weatherFieldWidth(key)
		if width == 0 || len(fieldValue) != width || !isPrintableText(fieldValue) || weatherHasField(value, key) {
			return fmt.Errorf("aprs: invalid unknown weather field %q", string(key)+fieldValue)
		}
	}
	return nil
}
func stormDataEmpty(value *packetmodel.StormData) bool {
	return value.Type == "" && value.SustainedWindKnots == nil && value.GustKnots == nil && value.PressureHectopascals == nil &&
		value.HurricaneRadiusNM == nil && value.TropicalStormRadiusNM == nil && value.GaleRadiusNM == nil
}
func weatherHasField(value *packetmodel.WeatherData, key byte) bool {
	switch key {
	case 'c':
		return value.WindDirection != nil
	case 's':
		return value.SnowfallLast24Hrs != nil || value.WindSpeed != nil
	case 'g':
		return value.Gust != nil
	case 't':
		return value.Temperature != nil
	case 'r':
		return value.RainLastHour != nil
	case 'p':
		return value.RainLast24Hours != nil
	case 'P':
		return value.RainSinceMidnight != nil
	case 'h':
		return value.Humidity != nil
	case 'b':
		return value.BarometricPressure != nil
	case 'L', 'l':
		return value.Luminosity != nil
	case '#':
		return value.RawRainCounter != nil
	default:
		return false
	}
}
func validateStorm(value *packetmodel.StormData) error {
	if value == nil {
		return nil
	}
	if value.Type != "" && value.Type != "TS" && value.Type != "TD" && value.Type != "HC" {
		return fmt.Errorf("aprs: unsupported storm type %q", value.Type)
	}
	for _, field := range []struct {
		name  string
		value *int
		max   int
	}{
		{"sustained wind", value.SustainedWindKnots, 999}, {"gust", value.GustKnots, 999},
		{"pressure", value.PressureHectopascals, 9999}, {"hurricane radius", value.HurricaneRadiusNM, 999},
		{"tropical-storm radius", value.TropicalStormRadiusNM, 999}, {"gale radius", value.GaleRadiusNM, 999},
	} {
		if field.value != nil && (*field.value < 0 || *field.value > field.max) {
			return fmt.Errorf("aprs: invalid storm %s %d", field.name, *field.value)
		}
	}
	return nil
}
