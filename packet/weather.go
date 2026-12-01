package packet

// PositionlessWeatherPacket is a weather report that does not contain coordinates.
type PositionlessWeatherPacket struct {
	Base
	WeatherData
	// StationTime is the report time in MMDDHHMM form.
	StationTime string
	// Software is the optional weather-software marker.
	Software string
	// WeatherUnit contains the optional weather unit suffix.
	WeatherUnit string
	// HasWeatherSuffixMarker records whether the original report separated its
	// software and unit suffix with the optional 'w' byte.
	HasWeatherSuffixMarker bool
}

// RawWeatherPacket preserves an opaque vendor-specific weather payload.
type RawWeatherPacket struct {
	Base
	// RawData is the wire text after DataTypeID, including any multi-byte
	// sub-identifier such as "ULTW".
	RawData string
}
