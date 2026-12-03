package tnc2

import (
	"strings"

	"github.com/hujiko/aprs-go/packet"
)

func encodeStatus(value *packet.StatusPacket) string {
	if value.OpaqueFallback {
		return value.Status
	}
	var builder strings.Builder
	builder.WriteByte('>')
	if value.Maidenhead != "" {
		builder.WriteString(strings.ToUpper(value.Maidenhead))
		builder.WriteString(value.SymbolTable)
		builder.WriteString(value.SymbolID)
		if value.HeadingBeforeStatus && value.BeamHeading != nil && value.ERPCode != 0 {
			builder.WriteByte(' ')
			builder.WriteByte('^')
			builder.WriteByte(encodeStatusHeading(*value.BeamHeading))
			builder.WriteByte(value.ERPCode)
		}
		builder.WriteString(value.Status)
	} else {
		if value.Timestamp != nil {
			builder.WriteString(value.Timestamp.UTC().Format("021504"))
			builder.WriteByte('z')
		}
		builder.WriteString(value.Status)
	}
	if (!value.HeadingBeforeStatus || value.Maidenhead == "") && value.BeamHeading != nil && value.ERPCode != 0 {
		builder.WriteByte('^')
		builder.WriteByte(encodeStatusHeading(*value.BeamHeading))
		builder.WriteByte(value.ERPCode)
	}
	return builder.String()
}
