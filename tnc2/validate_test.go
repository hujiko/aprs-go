package tnc2

import "testing"

func TestValidateEntryPoint(t *testing.T) {
	valid := &StatusPacket{
		Base:   Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus},
		Status: "ready",
	}
	if err := Validate(valid); err != nil {
		t.Fatalf("Validate(valid packet) = %v", err)
	}

	var nilPacket *StatusPacket
	if err := Validate(nilPacket); err == nil || err.Error() != "aprs: cannot validate a nil packet" {
		t.Errorf("Validate(nil packet) = %v, want nil-packet error", err)
	}

	invalidHeader := &StatusPacket{
		Base:   Base{Header: Header{Source: "BAD!", Destination: "APRS"}, DataTypeID: DTIStatus},
		Status: "ready",
	}
	if err := Validate(invalidHeader); err == nil || err.Error() != "aprs: invalid source or destination address" {
		t.Errorf("Validate(invalid header) = %v, want invalid-header error", err)
	}

	invalidPayload := &StatusPacket{
		Base:   Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIPosition},
		Status: "ready",
	}
	if err := Validate(invalidPayload); err == nil || err.Error() != "aprs: packet DTI \"!\" does not match packet type DTI \">\"" {
		t.Errorf("Validate(invalid payload) = %v, want packet-type DTI error", err)
	}
}
