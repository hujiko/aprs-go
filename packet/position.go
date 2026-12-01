package packet

import "time"

// PositionPacket contains a decoded or constructible APRS position report.
// Optional extension structs are nil when the corresponding data was absent.
type PositionPacket struct {
	Base
	// Timestamp is the on-air timestamp for timestamped position reports.
	Timestamp *time.Time
	// Latitude and Longitude are decimal degrees; negative values mean south or west.
	Latitude, Longitude float64
	// Ambiguity is the number of least-significant coordinate digits omitted by the report.
	Ambiguity int
	// AmbiguityMarker is the coordinate placeholder used on the wire, usually a
	// space or 'V'; zero selects a space when formatting.
	AmbiguityMarker byte
	// Course is direction of travel in degrees; zero is also the unset value.
	Course int
	// Speed is speed of travel in knots.
	Speed float64
	// Altitude is altitude in feet from the /A= extension.
	Altitude int
	// HasAltitude records an explicit /A= field, including an encoded zero value.
	HasAltitude bool
	// Comment is remaining user text after recognized extensions are removed,
	// including any leading or trailing whitespace that remains in the payload.
	Comment string
	// Power, Height, Gain, and Directivity are decoded PHG values.
	Power, Height     int
	Gain, Directivity int
	// RadioRange is the range in miles decoded from an RNG extension.
	RadioRange int
	// Strength is the decoded DFS signal strength; Bearing is a direction-finding bearing in degrees.
	Strength, Bearing int
	// Number is the direction-finding signal number.
	Number float64
	// DfRange and Quality are direction-finding range and quality codes.
	DfRange, Quality int
	// Compressed reports whether the coordinates use APRS compressed encoding.
	Compressed bool
	// CompressionFix is the compressed-position fix status, when encoded.
	CompressionFix string
	// CompressionSource identifies the compressed-position source, when recognized.
	CompressionSource string
	// CompressionOrigin identifies the compressed-position software origin, when encoded.
	CompressionOrigin string
	// SymbolTable and SymbolID are the APRS symbol table and symbol code.
	SymbolTable string
	SymbolID    string
	// Weather holds weather extensions; nil means the position had no recognized weather data.
	Weather *WeatherData
	// WeatherSoftware is the optional weather-software marker.
	WeatherSoftware string
	// WeatherUnit is the optional weather unit or suffix text.
	WeatherUnit string
	// AreaObject holds an area-object descriptor when the position contains one.
	AreaObject *AreaObjectDescriptor
	// Frequency is the canonical structured frequency and option data for this position.
	Frequency *FrequencyData
	// Storm contains decoded storm metadata when present.
	Storm *StormData
	// DAO contains the coordinate precision extension when present.
	DAO *DAOExtension
	// TimestampType is the position timestamp marker: z (UTC), / (local), or h (HMS).
	TimestampType string
}
