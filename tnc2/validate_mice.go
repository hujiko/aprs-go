package tnc2

import (
	"errors"
	"fmt"
	"math"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func validateMicE(value *packetmodel.MICEPacket) error {
	if math.IsNaN(value.Latitude) || math.IsInf(value.Latitude, 0) || value.Latitude < -90 || value.Latitude > 90 {
		return fmt.Errorf("aprs: invalid latitude %g", value.Latitude)
	}
	if math.IsNaN(value.Longitude) || math.IsInf(value.Longitude, 0) || value.Longitude < -180 || value.Longitude > 180 {
		return fmt.Errorf("aprs: invalid longitude %g", value.Longitude)
	}
	if value.Ambiguity < 0 || value.Ambiguity > 4 || value.Course < 0 || value.Course > 360 || math.IsNaN(value.Speed) || math.IsInf(value.Speed, 0) || value.Speed < 0 || value.Speed > 799 {
		return errors.New("aprs: invalid Mic-E ambiguity, course, or speed")
	}
	if err := validateSymbol(value.SymbolTable, value.SymbolID); err != nil {
		return err
	}
	if value.DataTypeID != "" && value.DataTypeID != packetmodel.DTIMicE && value.DataTypeID != packetmodel.DTIMicEOld && value.DataTypeID != "\x1c" && value.DataTypeID != "\x1d" {
		return fmt.Errorf("aprs: invalid Mic-E data type %q", value.DataTypeID)
	}
	if !validMicEMessageCode(value.MessageCode) {
		return fmt.Errorf("aprs: invalid Mic-E message code %q", value.MessageCode)
	}
	if len(value.Telemetry) > 0 {
		if value.TelemetryBinary && len(value.Telemetry) != 5 || !value.TelemetryBinary && len(value.Telemetry) != 2 && len(value.Telemetry) != 5 {
			return errors.New("aprs: Mic-E telemetry must contain two text values or five values (binary telemetry requires five)")
		}
		for _, sample := range value.Telemetry {
			if sample < 0 || sample > 255 {
				return fmt.Errorf("aprs: Mic-E telemetry value %d is outside 0..255", sample)
			}
		}
		if value.Status != "" || value.Altitude != 0 || value.AltitudeTerminator != 0 || value.Maidenhead != "" ||
			value.MaidenheadSymbolTable != "" || value.MaidenheadSymbolID != "" || value.TypeCode != "" ||
			value.ManufacturerCode != "" || value.VersionCode != "" {
			return errors.New("aprs: Mic-E telemetry takes precedence over status, altitude, Maidenhead, and device metadata")
		}
	} else if value.TelemetryBinary {
		return errors.New("aprs: binary Mic-E telemetry flag requires telemetry values")
	}
	if value.Altitude != 0 || value.AltitudeTerminator != 0 {
		if value.Altitude < -10000 || value.Altitude > 743570 {
			return fmt.Errorf("aprs: Mic-E altitude %d meters is outside the encodable range", value.Altitude)
		}
		if value.AltitudeTerminator != 0 && value.AltitudeTerminator != '}' && value.AltitudeTerminator != ']' {
			return fmt.Errorf("aprs: invalid Mic-E altitude terminator %q", value.AltitudeTerminator)
		}
	}
	if value.Maidenhead != "" {
		locator := strings.ToUpper(value.Maidenhead)
		if (len(locator) != 4 && len(locator) != 6) || !maidenheadFullPattern.MatchString(locator) {
			return fmt.Errorf("aprs: invalid Mic-E Maidenhead locator %q", value.Maidenhead)
		}
		if err := validateSymbol(value.MaidenheadSymbolTable, value.MaidenheadSymbolID); err != nil {
			return err
		}
	} else if value.MaidenheadSymbolTable != "" || value.MaidenheadSymbolID != "" {
		return errors.New("aprs: Mic-E Maidenhead symbols require a locator")
	}
	if value.TypeCode != "" && (len(value.TypeCode) != 1 || !strings.ContainsRune(" >]`'T", rune(value.TypeCode[0]))) {
		return fmt.Errorf("aprs: invalid Mic-E type code %q", value.TypeCode)
	}
	if value.ManufacturerCode != "" {
		if len(value.ManufacturerCode) != 1 || !isMicEManufacturer(value.ManufacturerCode[0]) || len(value.VersionCode) != 1 || !isPrintableASCII(value.VersionCode[0]) {
			return errors.New("aprs: Mic-E manufacturer and version codes must each be one valid byte")
		}
		if value.TypeCode == "" {
			return errors.New("aprs: Mic-E manufacturer code requires a type code")
		}
	} else if value.VersionCode != "" && (len(value.VersionCode) != 1 || (value.TypeCode != ">" && value.TypeCode != "]") || (value.VersionCode != "=" && value.VersionCode != "^")) {
		return errors.New("aprs: Mic-E version code without manufacturer must be '=' or '^' with type '>' or ']'")
	}
	return nil
}
func validMicEMessageCode(value string) bool {
	if value == "" || value == "Unknown" || value == "Emergency" {
		return true
	}
	labels := [...]string{"Off Duty", "En Route", "In Service", "Returning", "Committed", "Special", "Priority"}
	for index, label := range labels {
		if value == fmt.Sprintf("M%d: %s", index, label) {
			return true
		}
		if value == fmt.Sprintf("C%d: Custom-%d", index, index) {
			return true
		}
	}
	return false
}
func containsFold(values []string, candidate string) bool {
	for _, value := range values {
		if strings.EqualFold(value, candidate) {
			return true
		}
	}
	return false
}
