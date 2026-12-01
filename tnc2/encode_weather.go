package tnc2

import "github.com/hujiko/aprs-go/packet"

func encodePositionlessWeather(value *packet.PositionlessWeatherPacket) string {
	info := "_" + value.StationTime + encodeWeatherData(&value.WeatherData, false)
	if value.Software != "" {
		info += "w" + value.Software
	}
	if value.WeatherUnit != "" {
		if value.Software == "" && value.HasWeatherSuffixMarker {
			info += "w"
		}
		info += value.WeatherUnit
	}
	return info
}
