package tnc2

import (
	"testing"

	"github.com/hujiko/aprs-go/packet"
)

func TestValidateFrequency(t *testing.T) {
	if err := validateFrequency(&packet.FrequencyData{MHz: 146.52}); err != nil {
		t.Fatalf("validateFrequency(valid) = %v", err)
	}
	if err := validateFrequency(&packet.FrequencyData{MHz: 146.52, Bandwidth: "narrow"}); err == nil {
		t.Fatal("validateFrequency accepted narrow bandwidth without a tone option")
	}
	if err := validateFrequency(&packet.FrequencyData{MHz: 146.52, OffsetKHz: intPointer(5)}); err == nil {
		t.Fatal("validateFrequency accepted an offset that TNC2 cannot encode")
	}
}
