package tnc2

import (
	"math"
	"testing"
)

// TestItemReports parses two live item reports with different coordinate/symbol encodings and one
// killed item report. It checks item name, alive state, coordinates where present, symbol table/id,
// comment text, and exact formatting for all three lines.
func TestItemReports(t *testing.T) {
	for _, tc := range []struct {
		line, name, comment string
		alive               bool
		lat, lon            float64
		table, symbol       string
	}{{
		"N0CALL>APRS:)AIDV#2!4903.50N/07201.75WA First Aid Station", "AIDV#2", " First Aid Station", true, 49.05833333333333, -72.02916666666667, "/", "A",
	}, {
		"N0CALL>APRS:)G/WB4APR!53VV.VVN\\002VV.VVWd A rare DX station", "G/WB4APR", " A rare DX station", true, 53, -2, "\\", "d",
	}, {
		"N0CALL>APRS:)AIDV#2_4903.50N/07201.75WA closed", "AIDV#2", " closed", false, 49.05833333333333, -72.02916666666667, "/", "A",
	}} {
		line := tc.line
		packet, err := ParseStrict(line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", line, err)
		}
		item, ok := packet.(*ItemPacket)
		if !ok {
			t.Fatalf("ParseStrict(%q) = %T, want *ItemPacket", line, packet)
		}
		if item.Source != "N0CALL" || item.Destination != "APRS" || item.Name != tc.name || item.Alive != tc.alive || item.Position.SymbolTable != tc.table || item.Position.SymbolID != tc.symbol || item.Position.Comment != tc.comment {
			t.Errorf("decoded item fields = name:%q alive:%v table:%q symbol:%q comment:%q position:%#v; want name %q alive %v symbol %q%q comment %q", item.Name, item.Alive, item.Position.SymbolTable, item.Position.SymbolID, item.Position.Comment, item.Position, tc.name, tc.alive, tc.table, tc.symbol, tc.comment)
		}
		if tc.lat != 0 && (math.Abs(item.Position.Latitude-tc.lat) > 1e-9 || math.Abs(item.Position.Longitude-tc.lon) > 1e-9) {
			t.Errorf("item coordinates = %.12f,%.12f, want %.12f,%.12f", item.Position.Latitude, item.Position.Longitude, tc.lat, tc.lon)
		}
		if got := packetString(item); got != line {
			t.Errorf("round-trip = %q, want %q", got, line)
		}
	}
}

// TestNMEASentences checks that NMEA sentences have one editable representation in Fields,
// including the checksum when present, and that editing a field changes formatted output.
func TestNMEASentences(t *testing.T) {
	for _, tc := range []struct {
		line, sentence string
		fields         []string
	}{
		{"N0CALL>APRS:$GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*47", "GGA", []string{"123519", "4807.038", "N", "01131.000", "E", "1", "08", "0.9", "545.4", "M", "46.9", "M", "", "*47"}},
		{"N0CALL>APRS:$GPRMC,123519,A,4807.038,N,01131.000,E,022.4,084.4,230394,003.1,W*6A", "RMC", []string{"123519", "A", "4807.038", "N", "01131.000", "E", "022.4", "084.4", "230394", "003.1", "W*6A"}},
	} {
		packet, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		nmea, ok := packet.(*NMEAPacket)
		if !ok {
			t.Fatalf("ParseStrict(%q) = %#v, want NMEA", tc.line, packet)
		}
		if nmea.Source != "N0CALL" || nmea.Destination != "APRS" || nmea.Talker != "GP" || nmea.SentenceType != tc.sentence || !equalStrings(nmea.Fields, tc.fields) {
			t.Errorf("NMEA metadata = %+v", nmea)
		}
		if got := packetString(nmea); got != tc.line {
			t.Errorf("round-trip = %q, want %q", got, tc.line)
		}
		nmea.Fields[0] = "000000"
		if got := packetString(nmea); got == tc.line {
			t.Errorf("editing NMEA Fields left old wire sentence %q", got)
		}
	}
}
