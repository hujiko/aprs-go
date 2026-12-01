package tnc2

import (
	"errors"
	"fmt"
	"strings"
)

func validateTelemetryAddressee(addressee string) error {
	if len(addressee) == 0 || len(addressee) > 9 || !addressPattern.MatchString(addressee) {
		return fmt.Errorf("aprs: invalid telemetry addressee %q", addressee)
	}
	return nil
}
func validMessageAddressee(addressee string) bool {
	if len(addressee) == 0 || len(addressee) > 9 || strings.TrimSpace(addressee) == "" {
		return false
	}
	for _, character := range addressee {
		if character != ' ' && character != '-' && (character < 'A' || character > 'Z') &&
			(character < 'a' || character > 'z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}
func validateTelemetryFields(values []string) error {
	for _, value := range values {
		if strings.Contains(value, ",") {
			return errors.New("aprs: telemetry fields cannot contain commas")
		}
	}
	return nil
}
func allDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}
