package tnc2

import (
	"errors"
	"testing"
)

func TestMarshalAlwaysUsesStrictPayloadValidation(t *testing.T) {
	packet := &StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Status: "ready"}
	line, err := Marshal(packet)
	if err != nil || line != "N0CALL>APRS:>ready" {
		t.Fatalf("Marshal(valid packet) = %q, %v", line, err)
	}
	if _, err := Marshal(&ItemPacket{}); err == nil {
		t.Fatal("Marshal(invalid item) succeeded")
	}
	invalidPosition := &PositionPacket{
		Base:      Base{Header: Header{Source: "N0CALL", Destination: "APRS"}},
		Latitude:  100,
		Longitude: 0,
	}
	if _, err := Marshal(invalidPosition); err == nil {
		t.Fatal("Marshal(out-of-range position) succeeded")
	}
	badLine := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: "ready\r\nN1CALL>APRS:>injected"}
	if _, err := Marshal(badLine); !errors.Is(err, ErrPacketLineBreak) {
		t.Fatalf("Marshal(line break) error = %v, want ErrPacketLineBreak", err)
	}
}
