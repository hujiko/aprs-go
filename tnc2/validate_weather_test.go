package tnc2

import (
	"testing"

	"github.com/hujiko/aprs-go/packet"
)

func TestValidateWeatherData(t *testing.T) {
	if err := validateWeatherData(&packet.WeatherData{}, "knots"); err != nil {
		t.Fatalf("validateWeatherData(empty) = %v", err)
	}

	windSpeed := 5.0
	if err := validateWeatherData(&packet.WeatherData{WindSpeed: &windSpeed, WindSpeedUnit: "mph"}, "knots"); err == nil {
		t.Fatal("validateWeatherData accepted mismatched wind-speed units")
	}

	snowfall := 1.0
	if err := validateWeatherData(&packet.WeatherData{SnowfallLast24Hrs: &snowfall}, "knots"); err == nil {
		t.Fatal("validateWeatherData accepted ambiguous snowfall field")
	}
	if err := validateStorm(&packet.StormData{Type: "XX"}); err == nil {
		t.Fatal("validateStorm accepted an unknown storm type")
	}
}
