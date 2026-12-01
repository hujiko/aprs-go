package packet

import (
	"testing"
	"time"
)

func TestBaseMetadataMethods(t *testing.T) {
	var nilBase *Base
	if nilBase.HeaderMetadata() != nil || nilBase.PacketType() != "" || len(nilBase.Recipients()) != 0 {
		t.Fatal("nil Base should return nil header metadata, an empty packet type, and no recipients")
	}

	stamp := time.Date(2026, time.December, 2, 12, 30, 0, 0, time.UTC)
	base := &Base{
		Header:     Header{Source: "N0CALL", Destination: "APRS", Path: []string{"WIDE1-1"}},
		DataTypeID: DTIStatus,
	}
	base.Header.ReceivedAt = &stamp
	if got := base.PacketType(); got != string(DTIStatus) {
		t.Fatalf("Base.PacketType() = %q, want %q", got, DTIStatus)
	}
	header := base.HeaderMetadata()
	if header == nil || header.ReceivedAt == nil || !header.ReceivedAt.Equal(stamp) {
		t.Fatalf("Base.HeaderMetadata() = %+v, want copied receive time %v", header, stamp)
	}
	header.Path[0] = "MUTATED"
	*header.ReceivedAt = time.Time{}
	if base.Header.Path[0] != "WIDE1-1" || !base.Header.ReceivedAt.Equal(stamp) {
		t.Fatal("Base.HeaderMetadata() did not return detached path and receive-time data")
	}
}

func TestGenericPacketMethods(t *testing.T) {
	var nilPacket *GenericPacket
	if nilPacket.HeaderMetadata() != nil || nilPacket.PacketType() != "" {
		t.Fatal("nil GenericPacket should return empty metadata and type")
	}

	stamp := time.Date(2026, time.December, 2, 13, 0, 0, 0, time.UTC)
	packet := &GenericPacket{
		Base:         Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus},
		UnparsedInfo: "opaque",
	}
	packet.Header.ReceivedAt = &stamp
	if got := packet.PacketType(); got != string(DTIStatus) {
		t.Errorf("GenericPacket.PacketType() = %q, want %q", got, DTIStatus)
	}
	if packet.UnparsedInfo != "opaque" {
		t.Errorf("GenericPacket.UnparsedInfo = %q, want opaque", packet.UnparsedInfo)
	}
	if got := packet.HeaderMetadata().ReceivedAt; got == nil || !got.Equal(stamp) {
		t.Errorf("GenericPacket receive time = %v, want %v", got, stamp)
	}
}
