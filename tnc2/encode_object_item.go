package tnc2

import (
	"fmt"
	"strings"
	"time"

	"github.com/hujiko/aprs-go/packet"
)

func encodeItem(value *packet.ItemPacket) (string, error) {
	if len(value.Name) < 3 || len(value.Name) > 9 || strings.ContainsAny(value.Name, "!_\r\n") {
		return "", fmt.Errorf("aprs: invalid item name %q", value.Name)
	}
	marker := byte('_')
	if value.Alive {
		marker = '!'
	}
	position := strings.TrimPrefix(formatPositionPayload(&value.Position, packet.DTIPosition, nil, ""), string(packet.DTIPosition))
	return ")" + value.Name + string(marker) + position, nil
}

func encodeObject(value *packet.ObjectPacket) string {
	name := value.Name
	if len(name) > 9 {
		name = name[:9]
	}
	marker := byte('/')
	if value.Alive {
		marker = '*'
	}
	stampType := value.TimestampType
	if stampType == "" {
		stampType = "z"
	}
	var stamp time.Time
	if value.Timestamp != nil {
		stamp = *value.Timestamp
	}
	layout := "021504"
	if stampType == "h" {
		layout = "150405"
	}
	position := strings.TrimPrefix(formatPositionPayload(&value.Position, packet.DTIPosition, nil, ""), string(packet.DTIPosition))
	return fmt.Sprintf(";%-9s%c%s%s", name, marker, stamp.UTC().Format(layout)+stampType, position)
}
