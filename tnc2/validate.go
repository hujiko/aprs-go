package tnc2

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/hujiko/aprs-go/internal/packetutil"
	packetmodel "github.com/hujiko/aprs-go/packet"
)

func validatePayload(value packetmodel.Packet) error {
	return validatePayloadDepth(value, 0)
}

func validateOpaqueDTI(value packetmodel.DataTypeID) error {
	if len(value) != 1 || value[0] < 0x21 || value[0] > 0x7e {
		return fmt.Errorf("aprs: opaque packet DTI must be one printable ASCII byte, got %q", value)
	}
	return nil
}

func isPrintableASCII(value byte) bool { return value >= 0x20 && value <= 0x7e }

func isPrintableText(value string) bool {
	for index := 0; index < len(value); index++ {
		if !isPrintableASCII(value[index]) {
			return false
		}
	}
	return true
}

func validateExpectedDTI(actual, expected packetmodel.DataTypeID) error {
	if actual != "" && actual != expected {
		return fmt.Errorf("aprs: packet DTI %q does not match packet type DTI %q", actual, expected)
	}
	return nil
}

func validatePayloadDepth(value packetmodel.Packet, depth int) error {
	if depth > 16 {
		return errors.New("aprs: third-party packet nesting exceeds 16 levels")
	}
	switch value := value.(type) {
	case *packetmodel.BeaconPacket:
		return validateOpaqueDTI(value.DataTypeID)
	case *packetmodel.GenericPacket:
		return validateOpaqueDTI(value.DataTypeID)
	case *packetmodel.RawWeatherPacket:
		if err := validateOpaqueDTI(value.DataTypeID); err != nil {
			return err
		}
		if value.DataTypeID != packetmodel.DTIPosition && value.DataTypeID != packetmodel.DTIPeetBrosWeather &&
			value.DataTypeID != packetmodel.DTICompleteWeather && value.DataTypeID != packetmodel.DTINMEA {
			return fmt.Errorf("aprs: unsupported raw-weather DTI %q", value.DataTypeID)
		}
		// Vendor-specific weather payloads are intentionally opaque.
	case *packetmodel.QueryPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIQuery); err != nil {
			return err
		}
		if value.QueryType == "" || strings.Contains(value.QueryType, "?") {
			return errors.New("aprs: query type is required")
		}
	case *packetmodel.DirectionFindingPacket:
		// Payload fields are intentionally opaque; framing checks still apply.
		return validateExpectedDTI(value.DataTypeID, packetmodel.DTIDirectionFinding)
	case *packetmodel.TestPacket:
		// Test payloads are intentionally opaque; framing checks still apply.
		return validateExpectedDTI(value.DataTypeID, packetmodel.DTITest)
	case *packetmodel.UserDefinedPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIUserDefined); err != nil {
			return err
		}
		if value.UserID < 0x21 || value.UserID > 0x7e || value.UserType < 0x21 || value.UserType > 0x7e {
			return errors.New("aprs: user-defined identifier and type must be printable ASCII bytes")
		}
	case *packetmodel.MaidenheadBeaconPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMaidenheadBeacon); err != nil {
			return err
		}
		if len(value.Locator) != 4 && len(value.Locator) != 6 || !maidenheadFullPattern.MatchString(strings.ToUpper(value.Locator)) {
			return fmt.Errorf("aprs: invalid Maidenhead locator %q", value.Locator)
		}
	case *packetmodel.NMEAPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTINMEA); err != nil {
			return err
		}
		if len(value.Talker) != 2 || len(value.SentenceType) != 3 {
			return errors.New("aprs: NMEA talker and sentence type must contain two and three bytes")
		}
		if !isPrintableText(value.Talker) || !isPrintableText(value.SentenceType) {
			return errors.New("aprs: NMEA talker and sentence type must be printable ASCII")
		}
		for _, field := range value.Fields {
			if strings.Contains(field, ",") || !isPrintableText(field) {
				return errors.New("aprs: NMEA fields must be printable ASCII and cannot contain commas")
			}
		}
	case *packetmodel.StationCapabilityPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIStationCapabilities); err != nil {
			return err
		}
		for _, entry := range value.Entries {
			if entry.Name == "" || strings.ContainsAny(entry.Name, ",=") || strings.Contains(entry.Value, ",") || !isPrintableText(entry.Name) || !isPrintableText(entry.Value) {
				return fmt.Errorf("aprs: invalid station capability entry %q", entry.Name)
			}
		}
	case *packetmodel.TelemetryParameterNamePacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMessage); err != nil {
			return err
		}
		if err := validateTelemetryAddressee(value.Addressee); err != nil {
			return err
		}
		if len(value.Names) > 13 {
			return errors.New("aprs: telemetry parameter names exceed thirteen fields")
		}
		if err := validateTelemetryFields(value.Names); err != nil {
			return err
		}
	case *packetmodel.TelemetryUnitLabelPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMessage); err != nil {
			return err
		}
		if err := validateTelemetryAddressee(value.Addressee); err != nil {
			return err
		}
		if len(value.Units) > 13 {
			return errors.New("aprs: telemetry unit labels exceed thirteen fields")
		}
		if err := validateTelemetryFields(value.Units); err != nil {
			return err
		}
	case *packetmodel.TelemetryEquationCoefficientsPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMessage); err != nil {
			return err
		}
		if err := validateTelemetryAddressee(value.Addressee); err != nil {
			return err
		}
		if len(value.Coefficients) > 15 {
			return errors.New("aprs: telemetry equation coefficients exceed fifteen values")
		}
		if err := validateTelemetryFields(value.Coefficients); err != nil {
			return err
		}
	case *packetmodel.TelemetryBitSenseProjectNamePacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMessage); err != nil {
			return err
		}
		if err := validateTelemetryAddressee(value.Addressee); err != nil {
			return err
		}
		if len(value.BitSense) != 8 || strings.Trim(value.BitSense, "01") != "" {
			return fmt.Errorf("aprs: invalid telemetry bit sense %q", value.BitSense)
		}
		if strings.Contains(value.ProjectName, ",") {
			return errors.New("aprs: telemetry project name cannot contain commas")
		}
	case *packetmodel.PositionPacket:
		return validatePosition(value)
	case *packetmodel.MICEPacket:
		return validateMicE(value)
	case *packetmodel.ItemPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIItem); err != nil {
			return err
		}
		if len(value.Name) < 3 || len(value.Name) > 9 || strings.ContainsAny(value.Name, "!_\r\n") {
			return fmt.Errorf("aprs: invalid item name %q", value.Name)
		}
		return validateNestedPosition(&value.Position)
	case *packetmodel.ObjectPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIObject); err != nil {
			return err
		}
		if len(value.Name) == 0 || len(value.Name) > 9 {
			return fmt.Errorf("aprs: invalid object name %q", value.Name)
		}
		if value.TimestampType != "" && value.TimestampType != "z" && value.TimestampType != "/" && value.TimestampType != "h" {
			return fmt.Errorf("aprs: invalid object timestamp type %q", value.TimestampType)
		}
		if value.Timestamp == nil {
			return errors.New("aprs: object timestamp is required")
		}
		return validateNestedPosition(&value.Position)
	case *packetmodel.MessagePacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIMessage); err != nil {
			return err
		}
		if !validMessageAddressee(value.Addressee) {
			return fmt.Errorf("aprs: invalid message addressee %q", value.Addressee)
		}
		if value.Ack != "" && value.Reject != "" {
			return errors.New("aprs: message cannot be both an acknowledgment and a rejection")
		}
		if (value.Ack != "" || value.Reject != "") && (value.Text != "" || value.MessageID != "") {
			return errors.New("aprs: message acknowledgment/rejection cannot include message text or an ID")
		}
		if strings.ContainsAny(value.MessageID+value.Ack+value.Reject, "{}") {
			return errors.New("aprs: message control fields contain reserved delimiters")
		}
		if value.Ack == "" && value.Reject == "" && (strings.Contains(value.Text, "{") || strings.HasPrefix(value.Text, "ack") || strings.HasPrefix(value.Text, "rej")) {
			return errors.New("aprs: message text begins with or contains syntax reserved for message controls")
		}
	case *packetmodel.TelemetryPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTITelemetry); err != nil {
			return err
		}
		if value.Sequence != "" && value.Sequence != "MIC" && (len(value.Sequence) != 3 || !allDigits(value.Sequence)) {
			return fmt.Errorf("aprs: invalid telemetry sequence %q", value.Sequence)
		}
		for _, number := range value.Values {
			if math.IsNaN(number) || math.IsInf(number, 0) {
				return fmt.Errorf("aprs: invalid telemetry value %g", number)
			}
		}
		if value.Bits != "" && (len(value.Bits) != 8 || strings.Trim(value.Bits, "01") != "") {
			return fmt.Errorf("aprs: invalid telemetry bit field %q", value.Bits)
		}
		if len(value.Values) > 5 {
			return errors.New("aprs: telemetry packets cannot encode more than five analog values")
		}
		if value.SequenceHasComma && value.Sequence != "MIC" {
			return errors.New("aprs: telemetry comma-preservation flag only applies to MIC sequence")
		}
		if value.SequenceHasComma && len(value.Values) == 0 && value.Comment == "" {
			return errors.New("aprs: telemetry comma-preservation flag requires a value or comment")
		}
	case *packetmodel.PositionlessWeatherPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIPositionlessWeather); err != nil {
			return err
		}
		if !validPositionlessWeatherTimestamp(value.StationTime) {
			return fmt.Errorf("aprs: invalid weather timestamp %q", value.StationTime)
		}
		if value.HasWeatherSuffixMarker && value.Software == "" && value.WeatherUnit == "" {
			return errors.New("aprs: weather suffix marker requires software or unit data")
		}
		return validateWeatherData(&value.WeatherData, "mph")
	case *packetmodel.StatusPacket:
		if value.OpaqueFallback {
			if len(value.DataTypeID) != 1 || strings.ContainsAny(string(value.DataTypeID), "\r\n") {
				return fmt.Errorf("aprs: opaque status DTI must be one byte without line breaks, got %q", value.DataTypeID)
			}
			if value.Status == "" || value.Status[0] != value.DataTypeID[0] || strings.ContainsAny(value.Status, "\r\n") {
				return errors.New("aprs: opaque status must preserve its original information field without line breaks")
			}
			if value.Timestamp != nil || value.Maidenhead != "" || value.SymbolTable != "" || value.SymbolID != "" ||
				value.BeamHeading != nil || value.ERPCode != 0 || value.HeadingBeforeStatus {
				return errors.New("aprs: opaque status fallback cannot include decoded status metadata")
			}
			return nil
		}
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIStatus); err != nil {
			return err
		}
		if value.Maidenhead != "" {
			locator := strings.ToUpper(value.Maidenhead)
			if (len(locator) != 4 && len(locator) != 6) || !maidenheadFullPattern.MatchString(locator) {
				return fmt.Errorf("aprs: invalid status Maidenhead locator %q", value.Maidenhead)
			}
			if err := validateSymbol(value.SymbolTable, value.SymbolID); err != nil {
				return err
			}
		}
		if value.BeamHeading != nil && (*value.BeamHeading < 0 || *value.BeamHeading > 350 || *value.BeamHeading%10 != 0) {
			return fmt.Errorf("aprs: invalid status beam heading %d", *value.BeamHeading)
		}
		if (value.SymbolTable != "" || value.SymbolID != "") && value.Maidenhead == "" {
			return errors.New("aprs: status symbols require a Maidenhead locator")
		}
		if (value.ERPCode == 0) != (value.BeamHeading == nil) {
			return errors.New("aprs: status beam heading and ERP code must be provided together")
		}
		if value.ERPCode != 0 {
			if _, ok := decodeERP(value.ERPCode); !ok {
				return fmt.Errorf("aprs: invalid status ERP code %q", value.ERPCode)
			}
		}
		if value.Timestamp != nil && value.Maidenhead != "" {
			return errors.New("aprs: status cannot encode both timestamp and Maidenhead metadata")
		}
		if value.HeadingBeforeStatus && (value.Maidenhead == "" || value.BeamHeading == nil) {
			return errors.New("aprs: heading-before-status requires Maidenhead and beam-heading metadata")
		}
	case *packetmodel.ThirdPartyPacket:
		if err := validateExpectedDTI(value.DataTypeID, packetmodel.DTIThirdParty); err != nil {
			return err
		}
		if packetutil.IsNilPacket(value.Inner) {
			return errors.New("aprs: third-party packet requires an inner packet")
		}
		return validatePayloadDepth(value.Inner, depth+1)
	default:
		if _, ok := value.(InformationFieldEncoder); !ok {
			return fmt.Errorf("aprs: unsupported packet type %T", value)
		}
		validator, ok := value.(InformationFieldValidator)
		if !ok {
			return fmt.Errorf("aprs: custom packet type %T must implement InformationFieldValidator", value)
		}
		return validator.ValidateTNC2InformationField()
	}
	return nil
}
