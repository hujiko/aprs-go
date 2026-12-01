package tnc2

import (
	"errors"
	"fmt"
	"math"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func validatePosition(value *packetmodel.PositionPacket) error {
	if value == nil {
		return errors.New("aprs: missing position")
	}
	if math.IsNaN(value.Latitude) || math.IsInf(value.Latitude, 0) || value.Latitude < -90 || value.Latitude > 90 {
		return fmt.Errorf("aprs: invalid latitude %g", value.Latitude)
	}
	if math.IsNaN(value.Longitude) || math.IsInf(value.Longitude, 0) || value.Longitude < -180 || value.Longitude > 180 {
		return fmt.Errorf("aprs: invalid longitude %g", value.Longitude)
	}
	if value.Ambiguity < 0 || value.Ambiguity > 4 {
		return fmt.Errorf("aprs: invalid position ambiguity %d", value.Ambiguity)
	}
	if value.AmbiguityMarker != 0 && value.AmbiguityMarker != ' ' && value.AmbiguityMarker != 'V' && value.AmbiguityMarker != 'v' {
		return fmt.Errorf("aprs: invalid position ambiguity marker %q", value.AmbiguityMarker)
	}
	if value.Ambiguity == 0 && value.AmbiguityMarker != 0 {
		return errors.New("aprs: position ambiguity marker requires nonzero ambiguity")
	}
	if value.Course < 0 || value.Course > 360 || math.IsNaN(value.Speed) || math.IsInf(value.Speed, 0) || value.Speed < 0 || value.Speed > 999 {
		return errors.New("aprs: invalid position course or speed")
	}
	if value.SymbolTable != "" && len(value.SymbolTable) != 1 || value.SymbolID != "" && len(value.SymbolID) != 1 {
		return errors.New("aprs: position symbols must each be one byte")
	}
	maximumAltitude := 999999
	if value.Compressed && !value.HasAltitude {
		maximumAltitude = int(math.Round(math.Pow(1.002, 90*91+90)))
	}
	if value.Altitude < 0 || value.Altitude > maximumAltitude {
		return fmt.Errorf("aprs: invalid altitude %d feet", value.Altitude)
	}
	if value.Compressed && !value.HasAltitude && value.Altitude > 0 {
		altitudeCode := int(math.Round(math.Log(float64(value.Altitude)) / math.Log(1.002)))
		if altitudeCode > 90*91+90 {
			return fmt.Errorf("aprs: compressed altitude %d feet exceeds the encodable range", value.Altitude)
		}
	}
	if value.RadioRange < 0 || value.RadioRange > 9999 {
		return fmt.Errorf("aprs: invalid radio range %d miles", value.RadioRange)
	}
	if value.Bearing < 0 || value.Bearing > 360 || math.IsNaN(value.Number) || math.IsInf(value.Number, 0) || math.Round(value.Number) < 0 || math.Round(value.Number) > 9 || value.DfRange < 0 || value.DfRange > 9 || value.Quality < 0 || value.Quality > 9 {
		return errors.New("aprs: invalid direction-finding bearing, number, range, or quality")
	}
	if value.Power < 0 || value.Power > 9 || value.Height < 0 || value.Height > 9 || value.Gain < 0 || value.Gain > 9 || value.Directivity < 0 || value.Directivity > 9 || value.Strength < 0 || value.Strength > 9 {
		return errors.New("aprs: PHG/DFS fields must each be a single digit")
	}
	if value.WeatherSoftware != "" && value.Weather == nil {
		return errors.New("aprs: weather software requires weather data")
	}
	if value.WeatherUnit != "" && value.Weather == nil {
		return errors.New("aprs: weather unit requires weather data")
	}
	if !value.Compressed && (value.CompressionFix != "" || value.CompressionSource != "" || value.CompressionOrigin != "") {
		return errors.New("aprs: compressed-position metadata requires compressed coordinates")
	}
	if value.Compressed {
		if value.Ambiguity != 0 || value.AmbiguityMarker != 0 {
			return errors.New("aprs: compressed positions cannot encode coordinate ambiguity")
		}
		if value.CompressionFix != "" && !strings.EqualFold(value.CompressionFix, "CURRENT") && !strings.EqualFold(value.CompressionFix, "OLD") {
			return fmt.Errorf("aprs: unsupported compression fix %q", value.CompressionFix)
		}
		if value.CompressionSource != "" && !containsFold([]string{"GLL", "GGA", "RMC", "OTHER"}, value.CompressionSource) {
			return fmt.Errorf("aprs: unsupported compression source %q", value.CompressionSource)
		}
		if value.CompressionOrigin != "" && !containsFold([]string{"COMPRESSED", "TNC_BTEXT", "SOFTWARE", "TBD", "KPC3", "PICO", "OTHER", "DIGIPEATER"}, value.CompressionOrigin) {
			return fmt.Errorf("aprs: unsupported compression origin %q", value.CompressionOrigin)
		}
		compressedAltitude := value.Altitude > 0 && !value.HasAltitude
		if compressedAltitude && value.RadioRange > 0 ||
			(compressedAltitude || value.RadioRange > 0) && (value.Course != 0 || value.Speed != 0) {
			return errors.New("aprs: compressed position extension can encode altitude, range, or course/speed, but not multiple forms")
		}
		if compressedAltitude && value.CompressionSource != "" && !strings.EqualFold(value.CompressionSource, "GGA") {
			return errors.New("aprs: compressed altitude requires the GGA source code")
		}
		if value.RadioRange > 0 {
			rangeCode := int(math.Round(math.Log(float64(value.RadioRange)/2) / math.Log(1.08)))
			if rangeCode < 0 || rangeCode > 90 {
				return fmt.Errorf("aprs: radio range %d miles exceeds compressed-position range", value.RadioRange)
			}
		}
	}
	if value.DataTypeID != "" && value.DataTypeID != packetmodel.DTIPosition && value.DataTypeID != packetmodel.DTIPositionMessaging && value.DataTypeID != packetmodel.DTITimestampedPosition && value.DataTypeID != packetmodel.DTITimestampedPositionMessaging {
		return fmt.Errorf("aprs: invalid position data type %q", value.DataTypeID)
	}
	timestamped := value.DataTypeID == packetmodel.DTITimestampedPosition || value.DataTypeID == packetmodel.DTITimestampedPositionMessaging
	if timestamped && value.Timestamp == nil {
		return errors.New("aprs: timestamped position requires a timestamp")
	}
	if !timestamped && value.Timestamp != nil {
		return errors.New("aprs: position timestamp requires a timestamped data type")
	}
	if value.TimestampType != "" && value.TimestampType != "z" && value.TimestampType != "/" && value.TimestampType != "h" {
		return fmt.Errorf("aprs: invalid position timestamp type %q", value.TimestampType)
	}
	if value.TimestampType != "" && !timestamped {
		return errors.New("aprs: position timestamp type requires a timestamped data type")
	}
	if err := validateWeatherData(value.Weather, "knots"); err != nil {
		return err
	}
	if value.Weather != nil && value.Weather.WindSpeedUnit != "" && value.Weather.WindSpeedUnit != "knots" {
		return fmt.Errorf("aprs: position weather encoder requires knots, got %q", value.Weather.WindSpeedUnit)
	}
	if value.AreaObject != nil && (len(value.AreaObject.YOffset) != 2 || len(value.AreaObject.XOffset) != 2) {
		return errors.New("aprs: area-object offsets must each contain two bytes")
	}
	if value.AreaObject != nil && (!isPrintableASCII(value.AreaObject.Shape) || !isPrintableASCII(value.AreaObject.FillColor) || !isPrintableText(value.AreaObject.YOffset) || !isPrintableText(value.AreaObject.XOffset)) {
		return errors.New("aprs: area-object fields must be printable ASCII")
	}
	if value.AreaObject != nil && (!allDigits(value.AreaObject.YOffset) || !allDigits(value.AreaObject.XOffset)) {
		return errors.New("aprs: area-object offsets must contain decimal digits")
	}
	if err := validateFrequency(value.Frequency); err != nil {
		return err
	}
	if err := validateStorm(value.Storm); err != nil {
		return err
	}
	if value.Storm != nil && stormDataEmpty(value.Storm) {
		return errors.New("aprs: empty storm data has no TNC2 representation")
	}
	if value.DAO != nil && value.DAO.Datum == 0 {
		return errors.New("aprs: DAO datum is required")
	}
	if value.DAO != nil && (value.DAO.Datum < 33 || value.DAO.Datum > 126 || value.DAO.LatitudePrecision < 33 || value.DAO.LatitudePrecision > 126 || value.DAO.LongitudePrecision < 33 || value.DAO.LongitudePrecision > 126) {
		return errors.New("aprs: DAO fields must be printable ASCII bytes")
	}
	if value.WeatherUnit != "" && strings.ContainsAny(value.WeatherUnit, "\r\n") {
		return ErrPacketLineBreak
	}
	if value.Compressed {
		return nil
	}
	if err := validatePositionExtensionPrecedence(value); err != nil {
		return err
	}
	return nil
}
func validateNestedPosition(value *packetmodel.PositionPacket) error {
	if err := validatePosition(value); err != nil {
		return err
	}
	if value.DataTypeID != "" && value.DataTypeID != packetmodel.DTIPosition {
		return errors.New("aprs: nested item/object position cannot use a custom or timestamped DTI")
	}
	if value.Timestamp != nil || value.TimestampType != "" {
		return errors.New("aprs: nested item/object position cannot encode a separate timestamp")
	}
	if value.Source != "" || value.Destination != "" || len(value.Path) != 0 || value.QConstruct != "" || value.ReceivedAt != nil {
		return errors.New("aprs: nested item/object position cannot encode packet header metadata")
	}
	return nil
}
func validatePositionExtensionPrecedence(value *packetmodel.PositionPacket) error {
	hasDirectionFinding := value.Bearing != 0 || value.Number != 0 || value.DfRange != 0 || value.Quality != 0
	hasDFS := value.Strength != 0 || value.SymbolTable == "/" && value.SymbolID == `\` && (value.Height != 0 || value.Gain != 0 || value.Directivity != 0)
	hasPHG := value.Power != 0 || !hasDFS && (value.Height != 0 || value.Gain != 0 || value.Directivity != 0)
	hasRadioRange := value.RadioRange != 0
	if hasDirectionFinding && (hasDFS || hasPHG || hasRadioRange) {
		return errors.New("aprs: direction-finding extension takes precedence over PHG, DFS, and radio-range fields")
	}
	if hasDFS && (hasPHG || hasRadioRange) {
		return errors.New("aprs: DFS extension takes precedence over PHG and radio-range fields")
	}
	if hasPHG && hasRadioRange {
		return errors.New("aprs: PHG extension takes precedence over radio-range fields")
	}
	return nil
}
func validateSymbol(table, symbol string) error {
	if table != "" && len(table) != 1 || symbol != "" && len(symbol) != 1 {
		return errors.New("aprs: position symbols must each be one byte")
	}
	if table != "" && !isPrintableASCII(table[0]) || symbol != "" && !isPrintableASCII(symbol[0]) {
		return errors.New("aprs: position symbols must be printable ASCII bytes")
	}
	return nil
}
