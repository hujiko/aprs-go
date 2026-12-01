package tnc2

import packetmodel "github.com/hujiko/aprs-go/packet"

// Test-only aliases keep parser-focused tests terse; production callers should
// import concrete packet models from package packet.
type (
	Packet                              = packetmodel.Packet
	Header                              = packetmodel.Header
	Base                                = packetmodel.Base
	DataTypeID                          = packetmodel.DataTypeID
	MICEPacket                          = packetmodel.MICEPacket
	GenericPacket                       = packetmodel.GenericPacket
	AreaObjectDescriptor                = packetmodel.AreaObjectDescriptor
	FrequencyRange                      = packetmodel.FrequencyRange
	FrequencyData                       = packetmodel.FrequencyData
	StormData                           = packetmodel.StormData
	DAOExtension                        = packetmodel.DAOExtension
	WeatherData                         = packetmodel.WeatherData
	CapabilityEntry                     = packetmodel.CapabilityEntry
	BeaconPacket                        = packetmodel.BeaconPacket
	ItemPacket                          = packetmodel.ItemPacket
	MessagePacket                       = packetmodel.MessagePacket
	ObjectPacket                        = packetmodel.ObjectPacket
	PositionPacket                      = packetmodel.PositionPacket
	PositionlessWeatherPacket           = packetmodel.PositionlessWeatherPacket
	RawWeatherPacket                    = packetmodel.RawWeatherPacket
	StatusPacket                        = packetmodel.StatusPacket
	ThirdPartyPacket                    = packetmodel.ThirdPartyPacket
	TelemetryPacket                     = packetmodel.TelemetryPacket
	NMEAPacket                          = packetmodel.NMEAPacket
	UserDefinedPacket                   = packetmodel.UserDefinedPacket
	StationCapabilityPacket             = packetmodel.StationCapabilityPacket
	QueryPacket                         = packetmodel.QueryPacket
	DirectionFindingPacket              = packetmodel.DirectionFindingPacket
	MaidenheadBeaconPacket              = packetmodel.MaidenheadBeaconPacket
	TestPacket                          = packetmodel.TestPacket
	TelemetryParameterNamePacket        = packetmodel.TelemetryParameterNamePacket
	TelemetryUnitLabelPacket            = packetmodel.TelemetryUnitLabelPacket
	TelemetryEquationCoefficientsPacket = packetmodel.TelemetryEquationCoefficientsPacket
	TelemetryBitSenseProjectNamePacket  = packetmodel.TelemetryBitSenseProjectNamePacket
)

const (
	DTIPosition                     = packetmodel.DTIPosition
	DTIPositionMessaging            = packetmodel.DTIPositionMessaging
	DTITimestampedPosition          = packetmodel.DTITimestampedPosition
	DTITimestampedPositionMessaging = packetmodel.DTITimestampedPositionMessaging
	DTIMessage                      = packetmodel.DTIMessage
	DTIObject                       = packetmodel.DTIObject
	DTIItem                         = packetmodel.DTIItem
	DTIThirdParty                   = packetmodel.DTIThirdParty
	DTIUserDefined                  = packetmodel.DTIUserDefined
	DTIStatus                       = packetmodel.DTIStatus
	DTIStationCapabilities          = packetmodel.DTIStationCapabilities
	DTITelemetry                    = packetmodel.DTITelemetry
	DTIPositionlessWeather          = packetmodel.DTIPositionlessWeather
	DTIPeetBrosWeather              = packetmodel.DTIPeetBrosWeather
	DTICompleteWeather              = packetmodel.DTICompleteWeather
	DTINMEA                         = packetmodel.DTINMEA
	DTIMicEOld                      = packetmodel.DTIMicEOld
	DTIMicE                         = packetmodel.DTIMicE
	DTIQuery                        = packetmodel.DTIQuery
	DTIDirectionFinding             = packetmodel.DTIDirectionFinding
	DTIMaidenheadBeacon             = packetmodel.DTIMaidenheadBeacon
	DTITest                         = packetmodel.DTITest
)
