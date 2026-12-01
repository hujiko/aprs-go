package tnc2

import "testing"

func TestParsedPacketsKeepOnlyPublicInformationFields(t *testing.T) {
	result, err := ParseDetailed("N0CALL>APRS:~old")
	if err != nil {
		t.Fatal(err)
	}
	generic := result.Packet.(*GenericPacket)
	if generic.UnparsedInfo != "old" {
		t.Fatalf("UnparsedInfo = %q, want payload %q", generic.UnparsedInfo, "old")
	}
	if got, want := packetString(generic), "N0CALL>APRS:~old"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	generic.UnparsedInfo = "edited"
	if got, want := packetString(generic), "N0CALL>APRS:~edited"; got != want {
		t.Fatalf("edited UnparsedInfo = %q, want %q", got, want)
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
