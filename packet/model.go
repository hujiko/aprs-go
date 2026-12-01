// Package packet defines the shared APRS packet contract, metadata, and value types.
package packet

import "time"

// DataTypeID identifies the format of an APRS information field. It remains an
// open string so unrecognized identifiers can be preserved.
type DataTypeID string

const (
	DTIPosition                     DataTypeID = "!"
	DTIPositionMessaging            DataTypeID = "="
	DTITimestampedPosition          DataTypeID = "/"
	DTITimestampedPositionMessaging DataTypeID = "@"
	DTIMessage                      DataTypeID = ":"
	DTIObject                       DataTypeID = ";"
	DTIItem                         DataTypeID = ")"
	DTIThirdParty                   DataTypeID = "}"
	DTIUserDefined                  DataTypeID = "{"
	DTIStatus                       DataTypeID = ">"
	DTIStationCapabilities          DataTypeID = "<"
	DTITelemetry                    DataTypeID = "T"
	DTIPositionlessWeather          DataTypeID = "_"
	DTIPeetBrosWeather              DataTypeID = "#"
	DTICompleteWeather              DataTypeID = "*"
	DTINMEA                         DataTypeID = "$"
	DTIMicEOld                      DataTypeID = "`"
	DTIMicE                         DataTypeID = "'"
	DTIQuery                        DataTypeID = "?"
	DTIDirectionFinding             DataTypeID = "%"
	DTIMaidenheadBeacon             DataTypeID = "["
	DTITest                         DataTypeID = ","
)

// Header stores packet routing and receive metadata. HeaderMetadata returns a
// detached copy; Path and receive time are copied as well.
type Header struct {
	Source      string
	Destination string
	Path        []string
	QConstruct  string
	ReceivedAt  *time.Time
}

// AreaObjectDescriptor describes an APRS area object's shape, color, and offsets.
type AreaObjectDescriptor struct {
	// Shape is the one-byte APRS area shape code.
	Shape byte
	// YOffset and XOffset are the encoded north/south and east/west offsets.
	YOffset string
	// FillColor is the one-byte APRS area color code.
	FillColor byte
	XOffset   string
}

// FrequencyRange is one directional or radial range option associated with a frequency.
type FrequencyRange struct {
	// Value is the numeric range amount.
	Value int
	// Unit is the range unit, commonly "m" or "k".
	Unit string
	// Direction is E or W for directional ranges; empty means radial.
	Direction string
}

// FrequencyData contains a frequency and its decoded APRS tone, offset, range, and bandwidth options.
type FrequencyData struct {
	// MHz is the transmit or receive frequency in megahertz.
	MHz float64
	// ToneHz is the CTCSS/PL tone in hertz; nil means no tone was specified.
	ToneHz *int
	// ToneKind identifies the tone mode, such as PL, CTCSS, DCS, or off. When
	// set to "off", formatting emits Toff and ignores ToneHz, DCSCode, and
	// ToneBurstHz if they are also set.
	ToneKind string
	// DCSCode is the digital-coded-squelch code; nil means it was not specified.
	DCSCode *int
	// ToneBurstHz is the tone-burst frequency in hertz; nil means none was specified.
	ToneBurstHz *int
	// OffsetKHz is the repeater offset in kilohertz; nil means no offset was
	// specified. APRS encodes offsets in 10 kHz steps with a three-digit
	// magnitude, so formatting omits unsupported values instead of rounding or
	// truncating them.
	OffsetKHz *int
	// Ranges contains all decoded range options in their wire order.
	Ranges []FrequencyRange
	// Bandwidth is "narrow" or "wide" when encoded by a tone or tone-burst
	// option, or a literal bandwidth token such as "B25". Qualifiers are not
	// emitted alone.
	Bandwidth string
}

// StormData contains the storm type and measurements decoded from a position comment.
type StormData struct {
	// Type is the APRS storm code, such as TS, TD, or HC.
	Type string
	// SustainedWindKnots and GustKnots are wind speeds in knots; nil means absent.
	SustainedWindKnots *int
	GustKnots          *int
	// PressureHectopascals is central pressure in hPa; nil means absent.
	PressureHectopascals *int
	// Radius fields are nautical miles; nil means that radius was not reported.
	HurricaneRadiusNM     *int
	TropicalStormRadiusNM *int
	GaleRadiusNM          *int
}

// DAOExtension contains the datum and coordinate precision encoded by a DAO extension.
type DAOExtension struct {
	// Datum is the one-byte DAO datum identifier.
	Datum byte
	// LatitudePrecision and LongitudePrecision are the encoded precision bytes.
	LatitudePrecision  byte
	LongitudePrecision byte
	// Base91 reports whether precision uses the base-91 encoding.
	Base91 bool
}

// WeatherData contains standard APRS weather readings. Nil values mean the
// station omitted the reading or marked it unavailable.
type WeatherData struct {
	// WindDirection is the direction from which wind blows, in degrees.
	WindDirection *float64
	// WindSpeed is the reported wind speed; WindSpeedUnit identifies its unit.
	WindSpeed *float64
	// WindSpeedUnit is usually knots for position reports or mph for positionless reports.
	WindSpeedUnit string
	// Gust is the peak wind speed in miles per hour.
	Gust *float64
	// Temperature is the air temperature in degrees Fahrenheit.
	Temperature *float64
	// RainLastHour is rainfall over the last hour in hundredths of an inch.
	RainLastHour *float64
	// RainLast24Hours is rainfall over the last 24 hours in hundredths of an inch.
	RainLast24Hours *float64
	// RainSinceMidnight is rainfall since midnight in hundredths of an inch.
	RainSinceMidnight *float64
	// Humidity is relative humidity in percent; APRS 00 represents 100%.
	Humidity *float64
	// BarometricPressure is pressure in tenths of a hectopascal.
	BarometricPressure *float64
	// Luminosity is solar radiation in watts per square meter.
	Luminosity *float64
	// SnowfallLast24Hrs is snowfall over the last 24 hours in inches.
	SnowfallLast24Hrs *float64
	// RawRainCounter preserves the decoded value of a raw cumulative rain counter.
	RawRainCounter *float64
	// UnknownFields maps unrecognized weather-field identifiers to their raw values.
	UnknownFields map[byte]string
}

// CapabilityEntry is one capability name and its optional value.
type CapabilityEntry struct {
	// Name is the capability key.
	Name string
	// Value is the capability value, or empty for a bare capability name.
	Value string
}

// Base holds header and data-type metadata shared by concrete packet types.
type Base struct {
	Header
	// DataTypeID identifies the information-field format.
	DataTypeID DataTypeID
}

// GenericPacket preserves an information field that has no concrete packet
// representation.
type GenericPacket struct {
	Base
	// UnparsedInfo is the payload after DataTypeID for an untyped packet.
	UnparsedInfo string
}

// HeaderMetadata returns a detached header copy, including when packet is nil.
func (packet *GenericPacket) HeaderMetadata() *Header {
	if packet == nil {
		return nil
	}
	return packet.Base.HeaderMetadata()
}

// PacketType returns the information-field identifier, including when packet is nil.
func (packet *GenericPacket) PacketType() string {
	if packet == nil {
		return ""
	}
	return packet.Base.PacketType()
}

// HeaderMetadata returns a detached copy of routing and receive metadata.
func (packet *Base) HeaderMetadata() *Header {
	if packet == nil {
		return nil
	}
	header := packet.Header
	header.Path = append([]string(nil), packet.Header.Path...)
	if packet.Header.ReceivedAt != nil {
		received := *packet.Header.ReceivedAt
		header.ReceivedAt = &received
	}
	return &header
}

// PacketType returns the information-field data type identifier represented by packet.
func (packet *Base) PacketType() string {
	if packet == nil {
		return ""
	}
	return string(packet.DataTypeID)
}

// Packet is the common contract implemented by concrete APRS packet values.
type Packet interface {
	PacketType() string
	HeaderMetadata() *Header
	// Recipients returns the packet destination and any protocol-level addressee.
	Recipients() []string
}
