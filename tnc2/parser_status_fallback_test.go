package tnc2

import "testing"

// TestMalformedCapturedPacketExamplesUseOpaqueStatusFallback covers one captured
// example for each malformed packet family found in strict-rejected.txt. The
// fallback must retain the complete information field, including control bytes,
// and remain accepted and losslessly encodable by ParseStrict.
func TestMalformedCapturedPacketExamplesUseOpaqueStatusFallback(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{
			name: "telemetry sequence wider than three characters",
			line: "PY5KT-13>APRS,TCPIP*,qAC,T2BRAZIL:T#3583,1249,454,011,240,09999,11111111",
		},
		{
			name: "telemetry with an empty analog value",
			line: "VU2IB-13>APRS,TCPIP*,qAC,T2SPAIN:T#149,250,058,007,035,,1111,Solar Power WX Station",
		},
		{
			name: "text beginning with telemetry DTI but lacking T hash",
			line: "VE4SMA-3>APRS,MB1,qAS,VE4GLS:TEXT: >local repeater @ Morris on 145.27-MHz, 127.3Hz tone",
		},
		{
			name: "timestamped position with unsupported marker",
			line: "VK4RTQ-3>APMI06,WIDE2-2,qAR,VK4RBT-1:@030836S2730.61S/15157.24E#VK4RTQ 2M 147.050 MHz 91.5 Hz Tone U=14.0V.",
		},
		{
			name: "timestamped position with day zero",
			line: "N3GJB>APMI0A,WIDE1-1,WIDE2-1,qAR,K9WK:/000000/3946.53N/07529.33W->Transmitting from Bellevue Hills, Delaware",
		},
		{
			name: "position with malformed compressed coordinates",
			line: "OE5RBO-10>APGE01,TCPIP*,qAC,T2UK:=062E)Ql.G&   APRS Igate OE5RBO-10 ADL501",
		},
		{
			name: "object with invalid zero-day timestamp",
			line: "ZL2UCX-OG>APJIO4,TCPIP*,qAC,T2ZL:;BR05     *000000z4331.13SC17236.05E- Christchurch Amateur Radio Club - NZART Branch 05",
		},
		{
			name: "object with uppercase timestamp marker",
			line: "W5TCR>APN991,qAR,KE5FUL-3:;146.850-x*111111Z3449.64N/08814.48WrT141 -060 Net T8p Mt 2nd Th",
		},
		{
			name: "object name longer than nine characters",
			line: "EA2BKH-6>APBPQ1,TCPIP*,qAC,T2UK:;144.800BPQ*111111z4141.15N/00052.30Wr%156 R15m",
		},
		{
			name: "object with out-of-range coordinates",
			line: "KD4WLE-7>APBPQ1,TCPIP*,qAC,T2SJC:;AREDNBPQ*111111z2862.11N/08082.35Wr%156 R15m",
		},
		{
			name: "item with truncated compressed coordinates",
			line: "N0GIK>APX220,TCPIP*,qAC,T2DALLAS:)BKB-XBND!/9Qdh6Xca/   147.045 MENLO <-> 444.575 ALLEMAN",
		},
		{
			name: "positionless weather with invalid month and day",
			line: "VU2CHR-13>APESPG,TCPIP*,qAC,T2SPAIN:_00000000c...s...g...t080r...p...P...h55b09180",
		},
		{
			name: "empty third-party packet",
			line: "KN4V-2>APDW18,WIDE1-1,WIDE2-1,qAR,KN4V-7:}",
		},
		{
			name: "non-Maidenhead bracketed beacon",
			line: "VK4OT-7>NODES,qAS,VK4ZZ:[ Netrom ]",
		},
		{
			name: "truncated Mic-E payload",
			line: "SP5TSA-9>UR1U57,SQ9MDD-4*,WIDE2-1,qAR,SR5TM-1:`0",
		},
		{
			name: "unknown DTI with control bytes in payload",
			line: "W2CRS>BEACON,qAO,AI0J-10:W2CRS packet station and-->EATON,--\x7f\x7f<--KaNode in Eaton, CO",
		},
		{
			name: "control byte as DTI with binary payload",
			line: "VA3BIX-10>APRS,qAO,KD2QQF:\t\x01VA\x00BIX\x00\x10\x7f",
		},
		{
			name: "unknown DTI with invalid UTF-8 payload byte",
			line: "N0CALL>APRS:~\xffraw\x00payload",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseDetailed(tc.line)
			if err != nil {
				t.Fatalf("ParseDetailed: %v", err)
			}
			if result.Status != DecodeOpaque || !result.ParsedAsStrict || len(result.Warnings) != 0 {
				t.Fatalf("ParseDetailed status=%q strict=%t warnings=%v; want opaque strict fallback", result.Status, result.ParsedAsStrict, result.Warnings)
			}
			status, ok := result.Packet.(*StatusPacket)
			if !ok || !status.OpaqueFallback || status.Status != tc.line[infoStart(tc.line):] {
				t.Fatalf("ParseDetailed packet = %#v; want opaque status preserving information field", result.Packet)
			}

			parsed, err := ParseStrict(tc.line)
			if err != nil {
				t.Fatalf("ParseStrict: %v", err)
			}
			got, err := Marshal(parsed)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if got != tc.line {
				t.Fatalf("round trip = %q, want %q", got, tc.line)
			}
		})
	}
}

func infoStart(line string) int {
	for index := 0; index < len(line); index++ {
		if line[index] == ':' {
			return index + 1
		}
	}
	return len(line)
}
