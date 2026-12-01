package tnc2

import (
	"fmt"
	"regexp"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

type decodeOutcome struct {
	packet   packetmodel.Packet
	status   DecodeStatus
	warnings []string
}

func trimLineEnding(line string) string {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return line[:len(line)-2]
	case strings.HasSuffix(line, "\n"), strings.HasSuffix(line, "\r"):
		return line[:len(line)-1]
	default:
		return line
	}
}

type packetDecoder func(packetBase, string, int) decodeOutcome

type decoderDescriptor struct {
	prefix  string
	decoder decoderKind
}

type decoderKind uint8

const (
	decoderDoubleBangWeather decoderKind = iota + 1
	decoderULTWWeather
	decoderPosition
	decoderQuery
	decoderDirectionFinding
	decoderMaidenhead
	decoderTest
	decoderPositionlessWeather
	decoderItem
	decoderUserDefined
	decoderObject
	decoderThirdParty
	decoderMessage
	decoderStatus
	decoderStationCapabilities
	decoderTelemetry
	decoderRawWeather
	decoderNMEA
	decoderMicE
)

// packetDecoders is the source of truth for recognized information-field
// prefixes and their decoders. Longer prefixes are selected before their
// one-byte prefixes, so !! and $ULTW remain distinct from ! and $.
var packetDecoders = []decoderDescriptor{
	{prefix: "!!", decoder: decoderDoubleBangWeather},
	{prefix: "$ULTW", decoder: decoderULTWWeather},
	{prefix: string(packetmodel.DTIPosition), decoder: decoderPosition},
	{prefix: string(packetmodel.DTIPositionMessaging), decoder: decoderPosition},
	{prefix: string(packetmodel.DTITimestampedPosition), decoder: decoderPosition},
	{prefix: string(packetmodel.DTITimestampedPositionMessaging), decoder: decoderPosition},
	{prefix: string(packetmodel.DTIQuery), decoder: decoderQuery},
	{prefix: string(packetmodel.DTIDirectionFinding), decoder: decoderDirectionFinding},
	{prefix: string(packetmodel.DTIMaidenheadBeacon), decoder: decoderMaidenhead},
	{prefix: string(packetmodel.DTITest), decoder: decoderTest},
	{prefix: string(packetmodel.DTIPositionlessWeather), decoder: decoderPositionlessWeather},
	{prefix: string(packetmodel.DTIItem), decoder: decoderItem},
	{prefix: string(packetmodel.DTIUserDefined), decoder: decoderUserDefined},
	{prefix: string(packetmodel.DTIObject), decoder: decoderObject},
	{prefix: string(packetmodel.DTIThirdParty), decoder: decoderThirdParty},
	{prefix: string(packetmodel.DTIMessage), decoder: decoderMessage},
	{prefix: string(packetmodel.DTIStatus), decoder: decoderStatus},
	{prefix: string(packetmodel.DTIStationCapabilities), decoder: decoderStationCapabilities},
	{prefix: string(packetmodel.DTITelemetry), decoder: decoderTelemetry},
	{prefix: string(packetmodel.DTIPeetBrosWeather), decoder: decoderRawWeather},
	{prefix: string(packetmodel.DTICompleteWeather), decoder: decoderRawWeather},
	{prefix: string(packetmodel.DTINMEA), decoder: decoderNMEA},
	{prefix: string(packetmodel.DTIMicEOld), decoder: decoderMicE},
	{prefix: string(packetmodel.DTIMicE), decoder: decoderMicE},
	{prefix: "\x1c", decoder: decoderMicE},
	{prefix: "\x1d", decoder: decoderMicE},
}

// decodePacketValue resolves multi-byte prefixes first, then uses the decoder
// registry. Fallback outcomes are explicit and do not infer status from models.
func decodePacketValue(base packetBase, info string, depth int) decodeOutcome {
	if decoder, ok := decoderForInformationField(info); ok {
		return decoder(base, info, depth)
	}
	if isBeaconDestination(base.Destination) {
		packet := &beaconPacket{GenericPacket: genericPacket{Base: base, UnparsedInfo: strings.TrimPrefix(info, string(base.DataTypeID))}}
		return partialDecode(packet, "beacon payload was preserved without structured decoding")
	}
	return unknownDecode(unparsedGeneric(base, info))
}

func decoderForInformationField(info string) (packetDecoder, bool) {
	var selected decoderDescriptor
	for _, candidate := range packetDecoders {
		if len(candidate.prefix) > len(selected.prefix) && strings.HasPrefix(info, candidate.prefix) {
			selected = candidate
		}
	}
	if selected.decoder == 0 {
		return nil, false
	}
	decoders := [...]packetDecoder{
		decodeDoubleBangWeatherPacket,
		decodeULTWWeatherPacket,
		decodePositionPacket,
		decodeQueryPacket,
		decodeDirectionFindingPacket,
		decodeMaidenheadPacket,
		decodeTestPacket,
		decodePositionlessWeatherPacket,
		decodeItemPacket,
		decodeUserDefinedPacket,
		decodeObjectPacket,
		decodeThirdPartyPacket,
		decodeMessagePacket,
		decodeStatusPacket,
		decodeStationCapabilitiesPacket,
		decodeTelemetryPacket,
		decodeRawWeatherPacket,
		decodeNMEAPacket,
		decodeMicEPacket,
	}
	return decoders[selected.decoder-1], true
}

func typedDecode(packet packetmodel.Packet) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodeTyped}
}

func partialDecode(packet packetmodel.Packet, warning string) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodePartial, warnings: []string{warning}}
}

func unknownDecode(packet packetmodel.Packet) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodeUnknown}
}

func knownFallback(base packetBase, info string) decodeOutcome {
	return partialDecode(unparsedGeneric(base, info), fmt.Sprintf("payload for DTI %q was preserved as generic data", base.DataTypeID))
}

func decodePositionPacket(base packetBase, info string, _ int) decodeOutcome {
	packet := &positionPacket{Base: base}
	if err := decodePosition(packet, info); err != nil {
		if strings.HasPrefix(info, "!") {
			return partialDecode(newRawWeatherPacket(base, "!", strings.TrimPrefix(info, "!")), "raw weather payload was preserved without structured decoding")
		}
		return knownFallback(base, info)
	}
	return typedDecode(packet)
}

func decodeQueryPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(decodeQuery(base, info))
}

func decodeDirectionFindingPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(&directionFindingPacket{Base: base, Data: strings.TrimPrefix(info, "%")})
}

func decodeMaidenheadPacket(base packetBase, info string, _ int) decodeOutcome {
	if packet, ok := decodeMaidenheadBeacon(base, info); ok {
		return typedDecode(packet)
	}
	return knownFallback(base, info)
}

func decodeTestPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(&testPacket{Base: base, Data: strings.TrimPrefix(info, ",")})
}

func decodePositionlessWeatherPacket(base packetBase, info string, _ int) decodeOutcome {
	packet, err := decodePositionlessWeather(base, info)
	if err != nil {
		return knownFallback(base, info)
	}
	return typedDecode(packet)
}

func decodeItemPacket(base packetBase, info string, _ int) decodeOutcome {
	packet, err := decodeItem(base, info)
	if err != nil {
		return knownFallback(base, info)
	}
	return typedDecode(packet)
}

func decodeThirdPartyPacket(base packetBase, info string, depth int) decodeOutcome {
	inner, err := parseLineDetailed(strings.TrimPrefix(info, "}"), depth+1)
	if err != nil {
		return knownFallback(base, info)
	}
	packet := &thirdPartyPacket{Base: base, Inner: inner.packet}
	if inner.status != DecodeTyped {
		warning := "encapsulated packet was only partially decoded"
		if len(inner.warnings) > 0 {
			warning += ": " + inner.warnings[0]
		}
		return partialDecode(packet, warning)
	}
	return typedDecode(packet)
}

func decodeUserDefinedPacket(base packetBase, info string, _ int) decodeOutcome {
	if len(info) < 3 {
		return knownFallback(base, info)
	}
	return typedDecode(&userDefinedPacket{Base: base, UserID: info[1], UserType: info[2], Payload: info[3:]})
}

func decodeObjectPacket(base packetBase, info string, _ int) decodeOutcome {
	packet := &objectPacket{Base: base}
	if err := decodeObject(packet, info); err != nil {
		return knownFallback(base, info)
	}
	return typedDecode(packet)
}

func decodeMessagePacket(base packetBase, info string, _ int) decodeOutcome {
	packet := &messagePacket{Base: base}
	decodeMessage(packet, info)
	switch {
	case strings.HasPrefix(packet.Text, "PARM."):
		return typedDecode(&telemetryParameterNamePacket{Base: base, Addressee: packet.Addressee, Names: splitDefinition(packet.Text, "PARM.")})
	case strings.HasPrefix(packet.Text, "UNIT."):
		return typedDecode(&telemetryUnitLabelPacket{Base: base, Addressee: packet.Addressee, Units: splitDefinition(packet.Text, "UNIT.")})
	case strings.HasPrefix(packet.Text, "EQNS."):
		return typedDecode(&telemetryEquationCoefficientsPacket{Base: base, Addressee: packet.Addressee, Coefficients: splitDefinition(packet.Text, "EQNS.")})
	case strings.HasPrefix(packet.Text, "BITS."):
		bits, project, _ := strings.Cut(strings.TrimPrefix(packet.Text, "BITS."), ",")
		return typedDecode(&telemetryBitSenseProjectNamePacket{Base: base, Addressee: packet.Addressee, BitSense: bits, ProjectName: project})
	default:
		return typedDecode(packet)
	}
}

func decodeStatusPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(decodeStatus(base, info))
}

func decodeStationCapabilitiesPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(decodeStationCapabilities(base, info))
}

func decodeTelemetryPacket(base packetBase, info string, _ int) decodeOutcome {
	if !strings.HasPrefix(info, "T#") {
		return knownFallback(base, info)
	}
	packet := &telemetryPacket{Base: base}
	if decodeTelemetry(packet, info) {
		return knownFallback(base, info)
	}
	return typedDecode(packet)
}

func decodeRawWeatherPacket(base packetBase, info string, _ int) decodeOutcome {
	format := info[:1]
	return typedDecode(newRawWeatherPacket(base, format, strings.TrimPrefix(info, format)))
}

func decodeDoubleBangWeatherPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(newRawWeatherPacket(base, "!", strings.TrimPrefix(info, "!")))
}

func decodeULTWWeatherPacket(base packetBase, info string, _ int) decodeOutcome {
	return typedDecode(newRawWeatherPacket(base, "$ULTW", strings.TrimPrefix(info, "$ULTW")))
}

func decodeNMEAPacket(base packetBase, info string, _ int) decodeOutcome {
	if packet, err := decodeNMEA(base, info); err == nil {
		return typedDecode(packet)
	}
	return partialDecode(newRawWeatherPacket(base, "$", strings.TrimPrefix(info, "$")), "NMEA payload was preserved without structured decoding")
}

func decodeMicEPacket(base packetBase, info string, _ int) decodeOutcome {
	packet := &micePacket{Base: base}
	if err := decodeMicE(packet, info); err != nil {
		return knownFallback(base, info)
	}
	packet.Destination = ""
	return typedDecode(packet)
}

// decodeQuery parses the query type and arguments from info.
func decodeQuery(base packetBase, info string) *queryPacket {
	packet := &queryPacket{Base: base}
	query := strings.TrimPrefix(info, "?")
	if end := strings.IndexByte(query, '?'); end >= 0 {
		packet.QueryType, packet.Arguments = query[:end], query[end+1:]
	} else {
		packet.QueryType = query
	}
	return packet
}

// decodeMaidenheadBeacon parses a bracketed Maidenhead beacon from info.
// It returns the packet and true for a valid four- or six-character locator;
// otherwise it returns nil and false.
func decodeMaidenheadBeacon(base packetBase, info string) (*maidenheadBeaconPacket, bool) {
	rest := strings.TrimPrefix(info, "[")
	close := strings.IndexByte(rest, ']')
	if close < 0 {
		return nil, false
	}
	grid := strings.ToUpper(rest[:close])
	if len(grid) != 4 && len(grid) != 6 {
		return nil, false
	}
	if !maidenheadFullPattern.MatchString(grid) {
		return nil, false
	}
	return &maidenheadBeaconPacket{Base: base, Locator: grid, Comment: rest[close+1:]}, true
}

var maidenheadFullPattern = regexp.MustCompile(`^[A-R]{2}[0-9]{2}(?:[A-X]{2})?$`)

// unparsedGeneric returns a generic packet with the complete uninterpreted information field.
func unparsedGeneric(base packetBase, info string) *genericPacket {
	return &genericPacket{Base: base, UnparsedInfo: strings.TrimPrefix(info, string(base.DataTypeID))}
}
