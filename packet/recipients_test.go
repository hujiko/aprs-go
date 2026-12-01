package packet

import (
	"reflect"
	"testing"
)

func TestPacketRecipients(t *testing.T) {
	base := Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}
	cases := []struct {
		name   string
		packet Packet
		want   []string
	}{
		{name: "ordinary", packet: &StatusPacket{Base: base}, want: []string{"APRS"}},
		{name: "message", packet: &MessagePacket{Base: base, Addressee: "N1CALL"}, want: []string{"APRS", "N1CALL"}},
		{name: "telemetry parameter names", packet: &TelemetryParameterNamePacket{Base: base, Addressee: "N1CALL"}, want: []string{"APRS", "N1CALL"}},
		{name: "telemetry unit labels", packet: &TelemetryUnitLabelPacket{Base: base, Addressee: "N1CALL"}, want: []string{"APRS", "N1CALL"}},
		{name: "telemetry coefficients", packet: &TelemetryEquationCoefficientsPacket{Base: base, Addressee: "N1CALL"}, want: []string{"APRS", "N1CALL"}},
		{name: "telemetry bit sense project name", packet: &TelemetryBitSenseProjectNamePacket{Base: base, Addressee: "N1CALL"}, want: []string{"APRS", "N1CALL"}},
		{name: "duplicate destination", packet: &MessagePacket{Base: base, Addressee: "APRS"}, want: []string{"APRS"}},
		{name: "empty values", packet: &GenericPacket{}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.packet.Recipients()
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Recipients() = %v, want %v", got, tc.want)
			}
			if len(got) > 0 {
				got[0] = "MUTATED"
				if second := tc.packet.Recipients(); !reflect.DeepEqual(second, tc.want) {
					t.Errorf("Recipients() reused returned storage: %v", second)
				}
			}
		})
	}

	var nilPacket *MessagePacket
	if got := nilPacket.Recipients(); got != nil {
		t.Errorf("Recipients() on nil packet = %v, want nil", got)
	}
}
