package tnc2

import (
	"fmt"
	"strings"

	"github.com/hujiko/aprs-go/packet"
)

func encodeTelemetryDefinition(addressee, prefix string, values []string) string {
	return ":" + fmt.Sprintf("%-9s", addressee) + ":" + prefix + strings.Join(values, ",")
}

func encodeTelemetry(value *packet.TelemetryPacket) string {
	values := make([]string, len(value.Values))
	for index, number := range value.Values {
		if number == float64(int(number)) {
			values[index] = fmt.Sprintf("%03.0f", number)
		} else {
			values[index] = fmt.Sprintf("%g", number)
		}
	}
	sequence := value.Sequence
	if sequence == "" {
		sequence = "000"
	}
	info := "T#" + sequence
	if len(values) > 0 {
		if sequence == "MIC" && !value.SequenceHasComma {
			info += strings.Join(values, ",")
		} else {
			info += "," + strings.Join(values, ",")
		}
	}
	if value.Bits != "" {
		if len(values) > 0 {
			info += ","
		}
		info += value.Bits
	}
	if value.Comment != "" {
		if sequence == "MIC" && len(values) == 0 && !value.SequenceHasComma {
			info += value.Comment
		} else if !strings.HasSuffix(info, ",") {
			info += ","
			info += value.Comment
		} else {
			info += value.Comment
		}
	}
	return info
}

func encodeMessage(value *packet.MessagePacket) string {
	text := value.Text
	if text == "" && value.Ack != "" {
		text = "ack" + value.Ack
	}
	if text == "" && value.Reject != "" {
		text = "rej" + value.Reject
	}
	if value.MessageID != "" && value.Ack == "" && value.Reject == "" {
		text += "{" + value.MessageID
	}
	return ":" + fmt.Sprintf("%-9s", value.Addressee) + ":" + text
}
