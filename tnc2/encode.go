package tnc2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hujiko/aprs-go/internal/packetutil"
	"github.com/hujiko/aprs-go/packet"
)

// InformationFieldEncoder lets external packet implementations provide their
// TNC2 information field. Strict marshaling also requires an
// InformationFieldValidator implementation.
type InformationFieldEncoder interface {
	TNC2InformationField() (string, error)
}

// InformationFieldValidator lets external packet implementations validate the
// protocol-specific constraints of their TNC2 information field.
type InformationFieldValidator interface {
	ValidateTNC2InformationField() error
}

func encodeInformationField(value packet.Packet) (string, error) {
	return encodeInformationFieldDepth(value, 0)
}

func encodeInformationFieldDepth(value packet.Packet, depth int) (string, error) {
	if packetutil.IsNilPacket(value) {
		return "", errors.New("aprs: cannot encode nil packet")
	}
	if encoder, ok := value.(InformationFieldEncoder); ok {
		return encoder.TNC2InformationField()
	}
	switch value := value.(type) {
	case *packet.BeaconPacket:
		return encodeInformationFieldDepth(&value.GenericPacket, depth)
	case *packet.GenericPacket:
		return string(value.DataTypeID) + value.UnparsedInfo, nil
	case *packet.QueryPacket:
		query := value.QueryType
		if value.Arguments != "" {
			query += "?" + value.Arguments
		}
		return "?" + query, nil
	case *packet.DirectionFindingPacket:
		return "%" + value.Data, nil
	case *packet.MaidenheadBeaconPacket:
		return "[" + strings.ToUpper(value.Locator) + "]" + value.Comment, nil
	case *packet.TestPacket:
		return "," + value.Data, nil
	case *packet.NMEAPacket:
		info := "$" + value.Talker + value.SentenceType
		if len(value.Fields) > 0 {
			info += "," + strings.Join(value.Fields, ",")
		}
		return info, nil
	case *packet.UserDefinedPacket:
		return "{" + string(value.UserID) + string(value.UserType) + value.Payload, nil
	case *packet.StationCapabilityPacket:
		parts := make([]string, len(value.Entries))
		for index, entry := range value.Entries {
			parts[index] = entry.Name
			if entry.Value != "" {
				parts[index] += "=" + entry.Value
			}
		}
		return "<" + strings.Join(parts, ","), nil
	case *packet.TelemetryParameterNamePacket:
		return encodeTelemetryDefinition(value.Addressee, "PARM.", value.Names), nil
	case *packet.TelemetryUnitLabelPacket:
		return encodeTelemetryDefinition(value.Addressee, "UNIT.", value.Units), nil
	case *packet.TelemetryEquationCoefficientsPacket:
		return encodeTelemetryDefinition(value.Addressee, "EQNS.", value.Coefficients), nil
	case *packet.TelemetryBitSenseProjectNamePacket:
		data := "BITS." + value.BitSense
		if value.ProjectName != "" {
			data += "," + value.ProjectName
		}
		return ":" + fmt.Sprintf("%-9s", value.Addressee) + ":" + data, nil
	case *packet.TelemetryPacket:
		return encodeTelemetry(value), nil
	case *packet.MessagePacket:
		return encodeMessage(value), nil
	case *packet.StatusPacket:
		return encodeStatus(value), nil
	case *packet.PositionPacket:
		identifier := value.DataTypeID
		if identifier == "" {
			identifier = packet.DTIPosition
		}
		return formatPositionPayload(value, identifier, value.Timestamp, value.TimestampType), nil
	case *packet.PositionlessWeatherPacket:
		return encodePositionlessWeather(value), nil
	case *packet.RawWeatherPacket:
		return string(value.DataTypeID) + value.RawData, nil
	case *packet.ThirdPartyPacket:
		if packetutil.IsNilPacket(value.Inner) {
			return "}", nil
		}
		inner, err := marshalPacket(value.Inner, depth+1)
		if err != nil {
			return "", fmt.Errorf("aprs: encode third-party packet: %w", err)
		}
		return "}" + inner, nil
	case *packet.ItemPacket:
		return encodeItem(value)
	case *packet.ObjectPacket:
		return encodeObject(value), nil
	case *packet.MICEPacket:
		return encodeMicE(value), nil
	default:
		return "", fmt.Errorf("aprs: unsupported packet type %T", value)
	}
}
