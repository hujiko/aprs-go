package tnc2

import "testing"

func TestParseDetailedClassifiesTypedUnknownAndPartialPayloads(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		status DecodeStatus
		warn   bool
	}{
		{"typed position", "N0CALL>APRS:!4903.50N/07201.75W>ok", DecodeTyped, false},
		{"unknown DTI", "N0CALL>APRS:~opaque", DecodeUnknown, false},
		{"malformed known position", "N0CALL>APRS:!bad", DecodePartial, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := ParseDetailed(test.line)
			if err != nil {
				t.Fatalf("ParseDetailed: %v", err)
			}
			if result.Status != test.status {
				t.Fatalf("status = %q, want %q", result.Status, test.status)
			}
			if (len(result.Warnings) > 0) != test.warn {
				t.Fatalf("warnings = %v, want warning=%t", result.Warnings, test.warn)
			}
			if result.Packet == nil {
				t.Fatal("result packet is nil")
			}
		})
	}
}

func TestParseStrictRejectsUnknownAndPartiallyDecodedPayloads(t *testing.T) {
	for _, line := range []string{"N0CALL>APRS:~opaque", "N0CALL>APRS:!bad"} {
		if packet, err := ParseStrict(line); err == nil || packet != nil {
			t.Errorf("ParseStrict(%q) = %v, %v; want an error", line, packet, err)
		}
	}
	packet, err := ParseStrict("N0CALL>APRS:!4903.50N/07201.75W>ok")
	if err != nil || packet == nil {
		t.Fatalf("ParseStrict(valid packet) = %v, %v", packet, err)
	}
}
