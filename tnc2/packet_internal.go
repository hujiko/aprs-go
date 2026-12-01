package tnc2

import packetmodel "github.com/hujiko/aprs-go/packet"

// Private aliases keep the TNC2 decoder concise while concrete packet models
// remain owned by packet.
type (
	packetContract                      = packetmodel.Packet
	packetHeader                        = packetmodel.Header
	packetBase                          = packetmodel.Base
	packetDataTypeID                    = packetmodel.DataTypeID
	micePacket                          = packetmodel.MICEPacket
	areaObjectDescriptor                = packetmodel.AreaObjectDescriptor
	frequencyRange                      = packetmodel.FrequencyRange
	frequencyData                       = packetmodel.FrequencyData
	stormData                           = packetmodel.StormData
	daoExtension                        = packetmodel.DAOExtension
	weatherData                         = packetmodel.WeatherData
	capabilityEntry                     = packetmodel.CapabilityEntry
	genericPacket                       = packetmodel.GenericPacket
	beaconPacket                        = packetmodel.BeaconPacket
	itemPacket                          = packetmodel.ItemPacket
	messagePacket                       = packetmodel.MessagePacket
	objectPacket                        = packetmodel.ObjectPacket
	positionPacket                      = packetmodel.PositionPacket
	positionlessWeatherPacket           = packetmodel.PositionlessWeatherPacket
	rawWeatherPacket                    = packetmodel.RawWeatherPacket
	statusPacket                        = packetmodel.StatusPacket
	thirdPartyPacket                    = packetmodel.ThirdPartyPacket
	telemetryPacket                     = packetmodel.TelemetryPacket
	nmeaPacket                          = packetmodel.NMEAPacket
	userDefinedPacket                   = packetmodel.UserDefinedPacket
	stationCapabilityPacket             = packetmodel.StationCapabilityPacket
	queryPacket                         = packetmodel.QueryPacket
	directionFindingPacket              = packetmodel.DirectionFindingPacket
	maidenheadBeaconPacket              = packetmodel.MaidenheadBeaconPacket
	testPacket                          = packetmodel.TestPacket
	telemetryParameterNamePacket        = packetmodel.TelemetryParameterNamePacket
	telemetryUnitLabelPacket            = packetmodel.TelemetryUnitLabelPacket
	telemetryEquationCoefficientsPacket = packetmodel.TelemetryEquationCoefficientsPacket
	telemetryBitSenseProjectNamePacket  = packetmodel.TelemetryBitSenseProjectNamePacket
)

const (
	dtiPosition                     = packetmodel.DTIPosition
	dtiPositionMessaging            = packetmodel.DTIPositionMessaging
	dtiTimestampedPosition          = packetmodel.DTITimestampedPosition
	dtiTimestampedPositionMessaging = packetmodel.DTITimestampedPositionMessaging
	dtiMessage                      = packetmodel.DTIMessage
	dtiObject                       = packetmodel.DTIObject
	dtiItem                         = packetmodel.DTIItem
	dtiThirdParty                   = packetmodel.DTIThirdParty
	dtiUserDefined                  = packetmodel.DTIUserDefined
	dtiStatus                       = packetmodel.DTIStatus
	dtiStationCapabilities          = packetmodel.DTIStationCapabilities
	dtiTelemetry                    = packetmodel.DTITelemetry
	dtiPositionlessWeather          = packetmodel.DTIPositionlessWeather
	dtiPeetBrosWeather              = packetmodel.DTIPeetBrosWeather
	dtiCompleteWeather              = packetmodel.DTICompleteWeather
	dtiNMEA                         = packetmodel.DTINMEA
	dtiMicEOld                      = packetmodel.DTIMicEOld
	dtiMicE                         = packetmodel.DTIMicE
	dtiQuery                        = packetmodel.DTIQuery
	dtiDirectionFinding             = packetmodel.DTIDirectionFinding
	dtiMaidenheadBeacon             = packetmodel.DTIMaidenheadBeacon
	dtiTest                         = packetmodel.DTITest
)
