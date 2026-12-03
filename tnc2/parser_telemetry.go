package tnc2

import (
	"math"
	"strconv"
	"strings"
)

// splitDefinition removes prefix from a telemetry definition and splits its
// remaining comma-separated values, returning nil when the prefix is absent.
func splitDefinition(data, prefix string) []string {
	value := strings.TrimPrefix(data, prefix)
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

// decodeTelemetry fills packet from a T# information field, parsing its sequence,
// analog values, digital bits, and any trailing comment.
func decodeTelemetry(packet *telemetryPacket, info string) (partial bool) {
	payload := strings.TrimPrefix(info, "T#")
	if len(payload) < 3 {
		return true
	}
	packet.Sequence = payload[:3]
	rest := payload[3:]
	if packet.Sequence == "MIC" {
		packet.SequenceHasComma = strings.HasPrefix(rest, ",")
		rest = strings.TrimLeft(rest, ",")
	} else if strings.HasPrefix(rest, ",") {
		rest = rest[1:]
	} else {
		return true
	}
	parts := strings.SplitN(rest, ",", 7)
	for index, value := range parts {
		if index < 5 {
			if !looksLikeTelemetryNumber(value) {
				packet.Comment = strings.Join(parts[index:], ",")
				return
			}
			number, err := strconv.ParseFloat(value, 64)
			if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
				return true
			}
			packet.Values = append(packet.Values, number)
			continue
		}
		if index == 5 && len(value) == 8 && strings.Trim(value, "01") == "" {
			packet.Bits = value
			if len(parts) == 7 {
				packet.Comment = parts[6]
			}
			return false
		}
		// With fewer analog readings, the first nonnumeric field is retained as comment.
		packet.Comment = strings.Join(parts[index:], ",")
		return false
	}
	return false
}

// looksLikeTelemetryNumber distinguishes a malformed numeric field from the
// free-form comment that may follow the analog values. APRS 1.2 encourages
// receivers to accept variable-width decimal values, including negatives.
func looksLikeTelemetryNumber(value string) bool {
	if value == "" {
		return true
	}
	first := value[0]
	return (first >= '0' && first <= '9') || first == '-' || first == '+' || first == '.'
}
