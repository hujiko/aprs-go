package kiss

import (
	"testing"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/afsk"
	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/packet"
	"github.com/hujiko/aprs-go/tnc2"
)

type Packet = packet.Packet
type GenericPacket = packet.GenericPacket
type Base = packet.Base
type Header = packet.Header
type BeaconPacket = packet.BeaconPacket
type DirectionFindingPacket = packet.DirectionFindingPacket
type ItemPacket = packet.ItemPacket
type MICEPacket = packet.MICEPacket
type MaidenheadBeaconPacket = packet.MaidenheadBeaconPacket
type MessagePacket = packet.MessagePacket
type NMEAPacket = packet.NMEAPacket
type ObjectPacket = packet.ObjectPacket
type PositionPacket = packet.PositionPacket
type PositionlessWeatherPacket = packet.PositionlessWeatherPacket
type QueryPacket = packet.QueryPacket
type RawWeatherPacket = packet.RawWeatherPacket
type StationCapabilityPacket = packet.StationCapabilityPacket
type StatusPacket = packet.StatusPacket
type TelemetryPacket = packet.TelemetryPacket
type TelemetryBitSenseProjectNamePacket = packet.TelemetryBitSenseProjectNamePacket
type TelemetryEquationCoefficientsPacket = packet.TelemetryEquationCoefficientsPacket
type TelemetryParameterNamePacket = packet.TelemetryParameterNamePacket
type TelemetryUnitLabelPacket = packet.TelemetryUnitLabelPacket
type TestPacket = packet.TestPacket
type ThirdPartyPacket = packet.ThirdPartyPacket
type UserDefinedPacket = packet.UserDefinedPacket

const (
	DTIStatus = packetmodel.DTIStatus
	afskBaud  = 1200
	kissFEND  = fend
	kissFESC  = fesc
	kissTFEND = tfend
	kissTFESC = tfesc
	ax25Flag  = byte(0x7e)
)

var (
	ParseStrict            = tnc2.ParseStrict
	ParseKISSFrame         = ParseFrame
	MarshalKISSFrame       = MarshalFrame
	MarshalKISSFrameOnPort = MarshalFrameOnPort
	MarshalAX25            = ax25.MarshalAX25
	MarshalAX25Bits        = ax25.MarshalAX25Bits
	ParseAX25              = ax25.ParseAX25
	ParseAX25Bits          = ax25.ParseAX25Bits
	MarshalNRZI            = afsk.MarshalNRZI
	ParseNRZI              = afsk.ParseNRZI
	MarshalAFSK            = afsk.MarshalAFSK
	appendOctetBits        = appendAX25OctetBits
)

func appendAX25OctetBits(bits *[]bool, octet byte) {
	for index := 0; index < 8; index++ {
		*bits = append(*bits, octet&(1<<index) != 0)
	}
}

func assertExactError(t *testing.T, got error, want string) {
	t.Helper()
	if got == nil || got.Error() != want {
		t.Fatalf("error = %v, want %q", got, want)
	}
}
