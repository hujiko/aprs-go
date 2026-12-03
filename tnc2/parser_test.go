package tnc2

import (
	"bufio"
	"math"
	"os"
	"strings"
	"testing"
)

// TestParsePastedPacketCapture reads the checked-in capture fixture line by line, skips blank
// lines, and parses each of its 119 packet records. Formatting uses the packet's editable fields,
// so the output may be canonicalized; it must still parse and remain stable on a second format.
func TestParsePastedPacketCapture(t *testing.T) {
	file, err := os.Open("testdata/aprs_packets.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	count := 0
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			continue
		}
		count++
		result, err := ParseDetailed(line)
		if err != nil {
			t.Errorf("line %d failed to parse: %v\n%s", lineNo, err, line)
			continue
		}
		packet := result.Packet
		formatted, err := Marshal(packet)
		if err != nil {
			t.Errorf("line %d failed to format: %v\n%s", lineNo, err, line)
			continue
		}
		reparsed, err := ParseDetailed(formatted)
		if err != nil {
			t.Errorf("line %d formatted to an unparsable packet: %v\n%s", lineNo, err, formatted)
			continue
		}
		if got := packetString(reparsed.Packet); got != formatted {
			t.Errorf("line %d formatting was not stable\n first: %s\nsecond: %s", lineNo, formatted, got)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 119 {
		t.Fatalf("fixture packet count = %d, want 119", count)
	}
}

// TestParsePastedPacketTypes selects representative records from the capture fixture by
// source/header prefix and checks that APRS dispatch chooses the expected packet type. Its cases
// inspect coordinates and symbols, compressed altitude/comment fields, object state, telemetry
// values, status text, station capabilities, and a position-like packet that must remain generic.
func TestParsePastedPacketTypes(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		check  func(*testing.T, Packet)
	}{
		{
			name:   "uncompressed position with APRS-IS station alias",
			prefix: "YG3AVI-D>",
			check: func(t *testing.T, p Packet) {
				pos, ok := p.(*PositionPacket)
				if !ok {
					t.Fatalf("packet type = %T, want *PositionPacket", p)
				}
				if math.Abs(pos.Latitude-(-7.9415)) > 0.00001 || math.Abs(pos.Longitude-112.6178333333) > 0.00001 {
					t.Errorf("coordinates = (%f, %f), want (-7.9415, 112.6178333)", pos.Latitude, pos.Longitude)
				}
				if pos.SymbolTable != "D" || pos.SymbolID != "&" {
					t.Errorf("symbol = %q%q, want D&", pos.SymbolTable, pos.SymbolID)
				}
			},
		},
		{
			name:   "compressed position with blank extension bytes and altitude",
			prefix: "G6PHF-10>",
			check: func(t *testing.T, p Packet) {
				pos, ok := p.(*PositionPacket)
				if !ok {
					t.Fatalf("packet type = %T, want *PositionPacket", p)
				}
				if !pos.Compressed || pos.Altitude != 131 || pos.Comment != "Graywolf/0.14.10" {
					t.Errorf("compressed decode = compressed:%v altitude:%d comment:%q", pos.Compressed, pos.Altitude, pos.Comment)
				}
			},
		},
		{
			name:   "object with nine-character name",
			prefix: "KD0JOU-S>",
			check: func(t *testing.T, p Packet) {
				obj, ok := p.(*ObjectPacket)
				if !ok {
					t.Fatalf("packet type = %T, want *ObjectPacket", p)
				}
				if obj.Name != "KD0JOU C" || !obj.Alive || obj.Position.Altitude != 98 || obj.Position.RadioRange != 1 {
					t.Errorf("object decode = name:%q alive:%v altitude:%d range:%d", obj.Name, obj.Alive, obj.Position.Altitude, obj.Position.RadioRange)
				}
			},
		},
		{
			name:   "message",
			prefix: "EL-DB0RWT>RXTLM-1",
			check: func(t *testing.T, p Packet) {
				msg, ok := p.(*TelemetryUnitLabelPacket)
				if !ok {
					t.Fatalf("packet type = %T, want *TelemetryUnitLabelPacket", p)
				}
				if msg.Addressee != "EL-DB0RWT" || len(msg.Units) != 7 || msg.Units[0] != "RX Erlang" {
					t.Errorf("telemetry units decode = addressee:%q units:%q", msg.Addressee, msg.Units)
				}
			},
		},
		{
			name:   "decimal telemetry",
			prefix: "ER-DB0EFT>APSVX1",
			check: func(t *testing.T, p Packet) {
				tlm, ok := p.(*TelemetryPacket)
				if !ok {
					t.Fatalf("packet type = %T, want *TelemetryPacket", p)
				}
				if tlm.Sequence != "017" || len(tlm.Values) != 5 || tlm.Bits != "00000000" || math.Abs(tlm.Values[0]) > 0.00001 {
					t.Errorf("telemetry decode = sequence:%s values:%v bits:%q", tlm.Sequence, tlm.Values, tlm.Bits)
				}
			},
		},
		{
			name:   "status",
			prefix: "CQ0EBJA>APRS",
			check: func(t *testing.T, p Packet) {
				status, ok := p.(*StatusPacket)
				if !ok || status.Status != "Transmission ended" {
					t.Errorf("status decode = %#v (type %T)", p, p)
				}
			},
		},
		{
			name:   "station capability",
			prefix: "JP5YCN-I>APIRP2,TCPIP*,qAC,JP5YCN-IS:<",
			check: func(t *testing.T, p Packet) {
				capability, ok := p.(*StationCapabilityPacket)
				if !ok || len(capability.Entries) != 3 || capability.Entries[0] != (CapabilityEntry{Name: "IGATE"}) ||
					capability.Entries[1] != (CapabilityEntry{Name: "MSG_CNT", Value: "0"}) ||
					capability.Entries[2] != (CapabilityEntry{Name: "LOC_CNT", Value: "1"}) {
					t.Errorf("capability decode = %#v (type %T)", p, p)
				}
			},
		},
		{
			name:   "malformed position-like packet preserved as opaque status",
			prefix: "OE8NDR-11>APMI06",
			check: func(t *testing.T, p Packet) {
				if status, ok := p.(*StatusPacket); !ok || !status.OpaqueFallback {
					t.Errorf("packet type = %T, want opaque *StatusPacket", p)
				}
			},
		},
	}

	lines, err := os.ReadFile("testdata/aprs_packets.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var line string
			for _, candidate := range strings.Split(string(lines), "\n") {
				if strings.HasPrefix(candidate, tt.prefix) {
					line = strings.TrimSuffix(candidate, "\r")
					break
				}
			}
			if line == "" {
				t.Fatalf("fixture packet with prefix %q not found", tt.prefix)
			}
			result, err := ParseDetailed(line)
			if err != nil {
				t.Fatalf("ParseDetailed() error = %v", err)
			}
			tt.check(t, result.Packet)
		})
	}
}

// equalInts reports whether the two input slices contain equal values in order.
func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalStrings reports whether the two input slices contain equal values in order.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
