package aprsis

import "github.com/hujiko/aprs-go/packet"

type (
	Packet                              = packet.Packet
	GenericPacket                       = packet.GenericPacket
	Base                                = packet.Base
	Header                              = packet.Header
	DataTypeID                          = packet.DataTypeID
	StatusPacket                        = packet.StatusPacket
	MessagePacket                       = packet.MessagePacket
	TelemetryBitSenseProjectNamePacket  = packet.TelemetryBitSenseProjectNamePacket
	TelemetryEquationCoefficientsPacket = packet.TelemetryEquationCoefficientsPacket
	TelemetryParameterNamePacket        = packet.TelemetryParameterNamePacket
	TelemetryUnitLabelPacket            = packet.TelemetryUnitLabelPacket
)

const (
	DTIMessage  = packet.DTIMessage
	DTIPosition = packet.DTIPosition
	DTIStatus   = packet.DTIStatus
)
