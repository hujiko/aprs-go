package tnc2

import "testing"

func TestValidateMicE(t *testing.T) {
	if err := validateMicE(&MICEPacket{}); err != nil {
		t.Fatalf("validateMicE(zero-value packet) = %v", err)
	}

	invalid := &MICEPacket{Latitude: 91}
	if err := validateMicE(invalid); err == nil {
		t.Fatal("validateMicE accepted latitude outside -90..90")
	}

	conflictingTelemetry := &MICEPacket{Telemetry: []int{1, 2}, Status: "M0"}
	if err := validateMicE(conflictingTelemetry); err == nil {
		t.Fatal("validateMicE accepted both telemetry and status metadata")
	}
	if validMicEMessageCode("M3: Committed") {
		t.Fatal("validMicEMessageCode accepted an incorrect label")
	}
}
