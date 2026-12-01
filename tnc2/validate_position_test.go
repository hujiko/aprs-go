package tnc2

import "testing"

func TestValidatePosition(t *testing.T) {
	valid := &PositionPacket{Latitude: 49, Longitude: -72, SymbolTable: "/", SymbolID: ">"}
	if err := validatePosition(valid); err != nil {
		t.Fatalf("validatePosition(valid) = %v", err)
	}

	invalidLatitude := *valid
	invalidLatitude.Latitude = 91
	if err := validatePosition(&invalidLatitude); err == nil {
		t.Fatal("validatePosition accepted latitude outside -90..90")
	}

	conflictingCompression := *valid
	conflictingCompression.Compressed = true
	conflictingCompression.Ambiguity = 1
	if err := validatePosition(&conflictingCompression); err == nil {
		t.Fatal("validatePosition accepted ambiguity on compressed coordinates")
	}
}

func TestValidateNestedPositionAndExtensionPrecedence(t *testing.T) {
	valid := &PositionPacket{Latitude: 49, Longitude: -72}
	if err := validateNestedPosition(valid); err != nil {
		t.Fatalf("validateNestedPosition(valid) = %v", err)
	}

	withHeader := *valid
	withHeader.Source = "N0CALL"
	if err := validateNestedPosition(&withHeader); err == nil {
		t.Fatal("validateNestedPosition accepted packet header metadata")
	}

	conflictingExtensions := &PositionPacket{Power: 1, RadioRange: 10}
	if err := validatePositionExtensionPrecedence(conflictingExtensions); err == nil {
		t.Fatal("validatePositionExtensionPrecedence accepted conflicting PHG and range")
	}
}
