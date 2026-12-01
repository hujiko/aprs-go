package tnc2

import (
	"fmt"
	"math"
	"strings"
	"time"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// formatPositionPayload encodes position data with an explicit identifier and
// timestamp. It is also used for positions nested inside item and object packets.
func formatPositionPayload(packet *packetmodel.PositionPacket, identifier packetmodel.DataTypeID, timestamp *time.Time, timestampType string) string {
	if packet == nil {
		return ""
	}
	if identifier == "" {
		identifier = packetmodel.DTIPosition
	}
	var builder strings.Builder
	builder.WriteString(string(identifier))
	if identifier == packetmodel.DTITimestampedPosition || identifier == packetmodel.DTITimestampedPositionMessaging {
		stampType := timestampType
		if stampType == "" {
			stampType = "z"
		}
		layout := "021504"
		if stampType == "h" {
			layout = "150405"
		}
		if timestamp != nil {
			builder.WriteString(timestamp.UTC().Format(layout) + stampType)
		}
	}
	table, symbol := packet.SymbolTable, packet.SymbolID
	if table == "" {
		table = "/"
	}
	if symbol == "" {
		symbol = ">"
	}
	if packet.Compressed {
		latitudeValue := int(math.Round((90 - packet.Latitude) * 380926))
		longitudeValue := int(math.Round((packet.Longitude + 180) * 190463))
		cs, typeByte := compressedExtensionFields(packet)
		builder.WriteString(table + encodeBase91(latitudeValue, 4) + encodeBase91(longitudeValue, 4) + symbol)
		builder.WriteString(cs)
		builder.WriteByte(typeByte)
		builder.WriteString(packet.Comment)
		if packet.HasAltitude {
			fmt.Fprintf(&builder, "/A=%06d", packet.Altitude)
		}
		return builder.String()
	}
	lat := math.Abs(packet.Latitude)
	latDeg := int(lat)
	latMin := (lat - float64(latDeg)) * 60
	lon := math.Abs(packet.Longitude)
	lonDeg := int(lon)
	lonMin := (lon - float64(lonDeg)) * 60
	latField := fmt.Appendf(nil, "%02d%05.2fN", latDeg, latMin)
	if packet.Latitude < 0 {
		latField[7] = 'S'
	}
	applyAmbiguity(latField, packet.Ambiguity, packet.AmbiguityMarker)
	builder.Write(latField)
	builder.WriteString(table)
	lonField := fmt.Appendf(nil, "%03d%05.2fE", lonDeg, lonMin)
	if packet.Longitude < 0 {
		lonField[8] = 'W'
	}
	applyLongitudeAmbiguity(lonField, packet.Ambiguity, packet.AmbiguityMarker)
	builder.Write(lonField)
	builder.WriteString(symbol)
	builder.WriteString(positionExtensions(packet))
	if packet.Weather != nil {
		if packet.SymbolID != "_" {
			builder.WriteByte('_')
		}
		builder.WriteString(encodeWeatherData(packet.Weather, true))
		if packet.WeatherSoftware != "" || packet.WeatherUnit != "" {
			builder.WriteByte('w')
			builder.WriteString(packet.WeatherSoftware)
			builder.WriteString(packet.WeatherUnit)
		}
	}
	if packet.AreaObject != nil {
		fmt.Fprintf(&builder, "%c%s/%c%s", packet.AreaObject.Shape, packet.AreaObject.YOffset, packet.AreaObject.FillColor, packet.AreaObject.XOffset)
	}
	if packet.Frequency != nil {
		builder.WriteString(encodeFrequencyData(packet.Frequency))
	}
	if packet.Altitude != 0 || packet.HasAltitude {
		fmt.Fprintf(&builder, "/A=%06d", packet.Altitude)
	}
	if packet.Storm != nil {
		builder.WriteString(encodeStormData(packet.Storm))
	}
	builder.WriteString(packet.Comment)
	if packet.DAO != nil {
		builder.WriteString(encodeDAO(packet.DAO))
	}
	return builder.String()
}

// compressedExtensionFields returns the compressed course/speed or range bytes
// and the compressed position type byte.
func compressedExtensionFields(packet *packetmodel.PositionPacket) (string, byte) {
	typeValue := 0
	if strings.EqualFold(packet.CompressionFix, "CURRENT") {
		typeValue |= 0x20
	}
	switch strings.ToUpper(packet.CompressionSource) {
	case "GLL":
		typeValue |= 1 << 3
	case "GGA":
		typeValue |= 2 << 3
	case "RMC":
		typeValue |= 3 << 3
	}
	origins := map[string]int{
		"COMPRESSED": 0, "TNC_BTEXT": 1, "SOFTWARE": 2, "TBD": 3,
		"KPC3": 4, "PICO": 5, "OTHER": 6, "DIGIPEATER": 7,
	}
	typeValue |= origins[strings.ToUpper(packet.CompressionOrigin)]
	ci, si := 0, 0
	switch {
	case packet.Altitude > 0:
		typeValue = (typeValue &^ (3 << 3)) | (2 << 3)
		cs := int(math.Round(math.Log(float64(packet.Altitude)) / math.Log(1.002)))
		ci, si = cs/91, cs%91
	case packet.RadioRange > 0:
		ci = 90
		si = int(math.Round(math.Log(float64(packet.RadioRange)/2) / math.Log(1.08)))
	default:
		ci = int(math.Round(float64(packet.Course) / 4))
		si = int(math.Round(math.Log(packet.Speed+1) / math.Log(1.08)))
	}
	ci = clamp(ci, 0, 90)
	si = clamp(si, 0, 90)
	return string([]byte{byte(ci + 33), byte(si + 33)}), byte(typeValue + 33)
}

func positionExtensions(packet *packetmodel.PositionPacket) string {
	var extensions strings.Builder
	if packet.Course != 0 || packet.Speed != 0 {
		fmt.Fprintf(&extensions, "%03d/%03d", packet.Course, int(math.Round(packet.Speed)))
	}
	if packet.Bearing != 0 || packet.Number != 0 || packet.DfRange != 0 || packet.Quality != 0 {
		fmt.Fprintf(&extensions, "/%03d/%d%d%d", packet.Bearing, int(math.Round(packet.Number)), packet.DfRange, packet.Quality)
		return extensions.String()
	}
	if packet.Strength != 0 || (packet.SymbolTable == "/" && packet.SymbolID == `\` && (packet.Height != 0 || packet.Gain != 0 || packet.Directivity != 0)) {
		fmt.Fprintf(&extensions, "DFS%d%d%d%d", packet.Strength, packet.Height, packet.Gain, packet.Directivity)
		return extensions.String()
	}
	if packet.Power != 0 || packet.Height != 0 || packet.Gain != 0 || packet.Directivity != 0 {
		fmt.Fprintf(&extensions, "PHG%d%d%d%d", packet.Power, packet.Height, packet.Gain, packet.Directivity)
		return extensions.String()
	}
	if packet.RadioRange != 0 {
		fmt.Fprintf(&extensions, "RNG%04d", packet.RadioRange)
	}
	return extensions.String()
}
