package tnc2

import (
	"fmt"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// DecodeStatus reports whether a recognized packet was decoded, its DTI was
// unknown, or a supported decoder could only partially interpret it.
type DecodeStatus string

const (
	DecodeTyped   DecodeStatus = "typed"
	DecodeUnknown DecodeStatus = "unknown"
	DecodePartial DecodeStatus = "partial"
)

// ParseResult reports the decoded packet and its decoder classification.
// Warnings explain why a known format could only be partially interpreted.
type ParseResult struct {
	Packet   packetmodel.Packet
	Status   DecodeStatus
	Warnings []string
}

// ParseDetailed parses a TNC2 line and classifies generic fallback packets.
// Unknown DTIs remain valid, preserved packets with DecodeUnknown status;
// opaque payloads to beacon destinations have DecodePartial status.
func ParseDetailed(line string) (ParseResult, error) {
	decoded, err := parseLineDetailed(line, 0)
	if err != nil {
		return ParseResult{}, err
	}
	return ParseResult{Packet: decoded.packet, Status: decoded.status, Warnings: decoded.warnings}, nil
}

// ParseStrict requires the line to use a recognized DTI with a complete typed
// representation. Use ParseDetailed to inspect unknown or partially decoded
// packets without treating them as parse errors.
func ParseStrict(line string) (packetmodel.Packet, error) {
	result, err := ParseDetailed(line)
	if err != nil {
		return nil, err
	}
	return requireTypedPacket(result)
}

func requireTypedPacket(result ParseResult) (packetmodel.Packet, error) {
	switch result.Status {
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
