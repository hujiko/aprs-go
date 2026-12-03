package tnc2

import (
	"fmt"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// DecodeStatus reports whether a packet was decoded into a known type, kept as
// an opaque status fallback, had an unknown DTI, or was only partially
// interpreted.
type DecodeStatus string

const (
	// DecodeTyped means the packet was decoded as a recognized APRS packet type.
	DecodeTyped DecodeStatus = "typed"
	// DecodeOpaque means the payload was preserved in a fallback packet without
	// interpreting it as a recognized APRS packet type.
	DecodeOpaque DecodeStatus = "opaque"
	// DecodeUnknown means the packet's information-field identifier (DTI) is
	// unrecognized and no opaque fallback representation was produced. Current
	// parser paths preserve unrecognized information fields as DecodeOpaque.
	DecodeUnknown DecodeStatus = "unknown"
	// DecodePartial means a recognized packet format was only partly interpreted;
	// consult ParseResult.Warnings for details.
	DecodePartial DecodeStatus = "partial"
)

// ParseResult reports the decoded packet, decoder classification, and whether
// ParseStrict accepts it. Warnings explain partial interpretations.
type ParseResult struct {
	Packet packetmodel.Packet
	Status DecodeStatus
	// ParsedAsStrict is true when ParseStrict would accept this result. Opaque
	// status fallbacks count as accepted; partial decodes do not.
	ParsedAsStrict bool
	Warnings       []string
}

// ParseDetailed parses a TNC2 line and classifies fallback packets. Unknown or
// malformed information fields are preserved byte-for-byte as opaque
// StatusPackets, using the APRS status-report fallback for otherwise
// unrecognized packets.
func ParseDetailed(line string) (ParseResult, error) {
	decoded, err := parseLineDetailed(line, 0)
	if err != nil {
		return ParseResult{}, err
	}
	result := ParseResult{Packet: decoded.packet, Status: decoded.status, Warnings: decoded.warnings}
	_, strictErr := requireTypedPacket(result)
	result.ParsedAsStrict = strictErr == nil
	return result, nil
}

// ParseStrict requires a complete recognized or opaque representation.
// Unknown or malformed information fields are returned as opaque StatusPackets,
// preserving the original information bytes. Use ParseDetailed to inspect
// partially decoded packets and their warnings without treating them as errors.
func ParseStrict(line string) (packetmodel.Packet, error) {
	result, err := ParseDetailed(line)
	if err != nil {
		return nil, err
	}
	return requireTypedPacket(result)
}

func requireTypedPacket(result ParseResult) (packetmodel.Packet, error) {
	switch result.Status {
	case DecodeOpaque:
		return result.Packet, nil
	case DecodeUnknown:
		return nil, fmt.Errorf("aprs: unknown information-field identifier %q", result.Packet.PacketType())
	case DecodePartial:
		if len(result.Warnings) == 0 {
			return nil, fmt.Errorf("aprs: packet payload was only partially decoded")
		}
		return nil, fmt.Errorf("aprs: %s", result.Warnings[0])
	default:
		return result.Packet, nil
	}
}
