package tnc2

import (
	"testing"
	"time"
)

// TestPacketTypeAndNilGenericString checks that a nil *GenericPacket returns empty strings from
// PacketType and String without panicking. It then verifies a constructed status packet reports its
// DTI and produces the expected header-plus-information-field text.
func TestPacketTypeAndNilGenericString(t *testing.T) {
	var nilPacket *GenericPacket
	if nilPacket.PacketType() != "" || packetString(nilPacket) != "" {
		t.Fatal("nil GenericPacket should return empty values")
	}
	packet := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}}
	if got := packet.PacketType(); got != string(DTIStatus) {
		t.Errorf("PacketType() = %q, want %q", got, DTIStatus)
	}
	if got, want := packetString(packet), "N0CALL>APRS:>"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// TestConstructedPacketStringers constructs packet values directly rather than parsing fixture
// lines first, then compares each String result with its complete expected TNC2 form. The cases
// cover packet-specific identifiers and metadata so formatting does not depend on fields having
// been populated by a decoder.
func TestConstructedPacketStringers(t *testing.T) {
	common := func() Base {
		return Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}
	}
	position := PositionPacket{
		Latitude: 49.0583333333, Longitude: -72.0291666667,
		SymbolTable: "/", SymbolID: ">",
	}
	stamp := time.Date(2026, time.January, 2, 3, 4, 0, 0, time.UTC)
	object := &ObjectPacket{Base: common(), Name: "BEACON", Alive: true, TimestampType: "z", Position: position}
	object.Timestamp = &stamp
	cases := []struct {
		name   string
		packet Packet
		want   string
	}{
		{"beacon", &BeaconPacket{GenericPacket: GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: "hello"}}, "N0CALL>APRS:>hello"},
		{"query", &QueryPacket{Base: common(), QueryType: "APRS", Arguments: "49,-72,100"}, "N0CALL>APRS:?APRS?49,-72,100"},
		{"item", &ItemPacket{Base: common(), Name: "AID", Alive: true, Position: position}, "N0CALL>APRS:)AID!4903.50N/07201.75W>"},
		{"item invalid name", &ItemPacket{Base: common(), Name: "x", Position: position}, ""},
		{"NMEA checksum", &NMEAPacket{Base: common(), Talker: "GP", SentenceType: "GGA", Fields: []string{"123*AB"}}, "N0CALL>APRS:$GPGGA,123*AB"},
		{"third party from inner", &ThirdPartyPacket{Base: common(), Inner: &GenericPacket{Base: Base{Header: Header{Source: "N1CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: "hello"}}, "N0CALL>APRS:}N1CALL>APRS:>hello"},
		{"object", object, "N0CALL>APRS:;BEACON   *020304z4903.50N/07201.75W>"},
		{"message ack", &MessagePacket{Base: common(), Addressee: "N1CALL", Ack: "42"}, "N0CALL>APRS::N1CALL   :ack42"},
		{"message reject", &MessagePacket{Base: common(), Addressee: "N1CALL", Reject: "43"}, "N0CALL>APRS::N1CALL   :rej43"},
		{"message frequency", &MessagePacket{Base: common(), Addressee: "N1CALL", Text: "monitor 146.520MHz C100"}, "N0CALL>APRS::N1CALL   :monitor 146.520MHz C100"},
		{"bulletin message", &MessagePacket{Base: common(), Addressee: "BLN1LOCAL", Text: "weather"}, "N0CALL>APRS::BLN1LOCAL:weather"},
		{"telemetry MIC", &TelemetryPacket{Base: common(), Sequence: "MIC", Values: []float64{1, 2.5}}, "N0CALL>APRS:T#MIC001,2.5"},
		{"status fields", &StatusPacket{Base: common(), Maidenhead: "io91sx", SymbolTable: "/", SymbolID: "-", Status: "scatter", BeamHeading: intPointer(110), ERPCode: '7'}, "N0CALL>APRS:>IO91SX/-scatter^B7"},
		{"station capabilities from entries", &StationCapabilityPacket{Base: common(), Entries: []CapabilityEntry{{Name: "IGATE"}, {Name: "MSG_CNT", Value: "3"}}}, "N0CALL>APRS:<IGATE,MSG_CNT=3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := packetString(tc.packet); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

// intPointer returns a pointer to its input value.
func intPointer(value int) *int { return &value }
