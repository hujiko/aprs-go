package tnc2

import "testing"

func TestValidateTelemetryHelpers(t *testing.T) {
	if err := validateTelemetryAddressee("N1CALL"); err != nil {
		t.Fatalf("validateTelemetryAddressee(valid) = %v", err)
	}
	if err := validateTelemetryAddressee(""); err == nil {
		t.Fatal("validateTelemetryAddressee accepted an empty addressee")
	}
	if !validMessageAddressee("BLN1NEWS") || validMessageAddressee("bad address!") {
		t.Fatal("validMessageAddressee did not enforce message addressee syntax")
	}
	if err := validateTelemetryFields([]string{"volts", "amps"}); err != nil {
		t.Fatalf("validateTelemetryFields(valid) = %v", err)
	}
	if err := validateTelemetryFields([]string{"volts,amps"}); err == nil {
		t.Fatal("validateTelemetryFields accepted an embedded separator")
	}
	if !allDigits("123") || allDigits("12x") {
		t.Fatal("allDigits did not distinguish decimal strings")
	}
}
