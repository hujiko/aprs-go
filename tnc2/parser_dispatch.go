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
		decoded := decoder(base, info, depth)
		if decoded.status == DecodePartial && isBeaconDestination(base.Destination) {
			return decodeOpaqueStatus(base, info)
		}
		return decoded
	}
	// APRS 1.2 permits applications to handle otherwise unrecognized packets
	// as status reports. Preserve the full information field, including its DTI.
	return decodeOpaqueStatus(base, info)
}

func decodeOpaqueStatus(base packetBase, info string) decodeOutcome {
	packet := &statusPacket{Base: base, Status: info, OpaqueFallback: true}
	// APRS 1.2 permits treating otherwise unrecognized packets as status
	// reports. Keep every original byte, including non-printable payload bytes,
	// so marshaling can reproduce the received information field exactly.
	if info != "" {
		return opaqueDecode(packet)
	}
	return partialDecode(unparsedGeneric(base, info), "empty information field cannot be represented as a status fallback")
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

func opaqueDecode(packet packetmodel.Packet) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodeOpaque}
}

func partialDecode(packet packetmodel.Packet, warning string) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodePartial, warnings: []string{warning}}
}

func unknownDecode(packet packetmodel.Packet) decodeOutcome {
	return decodeOutcome{packet: packet, status: DecodeUnknown}
}

func knownFallback(base packetBase, info string) decodeOutcome {
	return decodeOpaqueStatus(base, info)
}

func decodePositionPacket(base packetBase, info string, _ int) decodeOutcome {
	packet := &positionPacket{Base: base}
	if err := decodePosition(packet, info); err != nil {
		if strings.HasPrefix(info, "!") {
			// `!` is also a defined DTI for vendor-specific raw weather reports.
			// If this payload is not a valid complete position, preserve it as raw
			// weather. The raw format is opaque, but valid and losslessly encodable.
			return typedDecode(newRawWeatherPacket(base, "!", strings.TrimPrefix(info, "!")))
		}
		return knownFallback(base, info)
	}
	if (info[0] == '/' || info[0] == '@') && len(info) >= 8 && info[7] == 'z' && packet.TimestampType == "h" {
		return partialDecode(packet, fmt.Sprintf("nonstandard position timestamp %q was interpreted as HHMMSS", info[1:8]))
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
	if inner.status != DecodeTyped {
		return knownFallback(base, info)
	}
	return typedDecode(&thirdPartyPacket{Base: base, Inner: inner.packet})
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
	return knownFallback(base, info)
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
