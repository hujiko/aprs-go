package tnc2

import "testing"

func TestParsedOpaqueStatusCanBeEditedAndReencoded(t *testing.T) {
	result, err := ParseDetailed("N0CALL>APRS:~old")
	if err != nil {
		t.Fatal(err)
	}
	status := result.Packet.(*StatusPacket)
	if !status.OpaqueFallback || status.Status != "~old" {
		t.Fatalf("opaque status = %+v, want original information field", status)
	}
	if got, want := packetString(status), "N0CALL>APRS:~old"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	status.Status = "~edited"
	if got, want := packetString(status), "N0CALL>APRS:~edited"; got != want {
		t.Fatalf("edited status = %q, want %q", got, want)
	}
}

func TestConstructedGenericPacketFormatsDTIAndPayload(t *testing.T) {
	packet := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: "raw"}
	if got, want := packetString(packet), "N0CALL>APRS:>raw"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNestedParsedPacketsPreserveModeledFields(t *testing.T) {
	packet, err := ParseStrict("N0CALL>APRS:}N1CALL>APRS:>status")
	if err != nil {
		t.Fatal(err)
	}
	thirdParty := packet.(*ThirdPartyPacket)
	inner := thirdParty.Inner.(*StatusPacket)
	if inner.Status != "status" {
		t.Fatalf("inner status = %q, want status", inner.Status)
	}

	packet, err = ParseStrict("N0CALL>APRS:)ITEM!4903.50N/07201.75W>")
	if err != nil {
		t.Fatal(err)
	}
	item := packet.(*ItemPacket)
	if item.Position.Latitude == 0 {
		t.Fatal("item packet lost its decoded position")
	}
}
