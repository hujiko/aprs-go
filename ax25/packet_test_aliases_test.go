package ax25

import "github.com/hujiko/aprs-go/packet"

type (
	Packet                              = packet.Packet
	GenericPacket                       = packet.GenericPacket
	Base                                = packet.Base
	Header                              = packet.Header
	DataTypeID                          = packet.DataTypeID
	BeaconPacket                        = packet.BeaconPacket
	DirectionFindingPacket              = packet.DirectionFindingPacket
	ItemPacket                          = packet.ItemPacket
	MICEPacket                          = packet.MICEPacket
	MaidenheadBeaconPacket              = packet.MaidenheadBeaconPacket
	MessagePacket                       = packet.MessagePacket
	NMEAPacket                          = packet.NMEAPacket
	ObjectPacket                        = packet.ObjectPacket
	PositionPacket                      = packet.PositionPacket
	PositionlessWeatherPacket           = packet.PositionlessWeatherPacket
	QueryPacket                         = packet.QueryPacket
	RawWeatherPacket                    = packet.RawWeatherPacket
	StationCapabilityPacket             = packet.StationCapabilityPacket
	StatusPacket                        = packet.StatusPacket
	TelemetryPacket                     = packet.TelemetryPacket
	TelemetryBitSenseProjectNamePacket  = packet.TelemetryBitSenseProjectNamePacket
	TelemetryEquationCoefficientsPacket = packet.TelemetryEquationCoefficientsPacket
	TelemetryParameterNamePacket        = packet.TelemetryParameterNamePacket
	TelemetryUnitLabelPacket            = packet.TelemetryUnitLabelPacket
	TestPacket                          = packet.TestPacket
	ThirdPartyPacket                    = packet.ThirdPartyPacket
	UserDefinedPacket                   = packet.UserDefinedPacket
)

const DTIStatus = packet.DTIStatus
