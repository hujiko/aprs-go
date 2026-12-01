package tnc2

import (
	"testing"
)

// TestPreviouslyUnsupportedDTIsRoundTrip checks four less-common information identifiers: APRS
// query, direction finding, Maidenhead beacon, and test packet. For each, it verifies the concrete
// packet type and unchanged wire text, then inspects query type/arguments and the beacon
// locator/comment fields.
func TestPreviouslyUnsupportedDTIsRoundTrip(t *testing.T) {
	cases := []struct {
		line string
		want func(Packet) bool
	}{
		{"N0CALL>APRS:?APRS?48.1,11.5,0100", func(p Packet) bool { _, ok := p.(*QueryPacket); return ok }},
		{"N0CALL>APRS:%123/090/3", func(p Packet) bool { _, ok := p.(*DirectionFindingPacket); return ok }},
		{"N0CALL>APRS:[IO91SX] near London", func(p Packet) bool { _, ok := p.(*MaidenheadBeaconPacket); return ok }},
		{"N0CALL>APRS:,test packet", func(p Packet) bool { _, ok := p.(*TestPacket); return ok }},
	}
	for _, tc := range cases {
		p, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		if packetString(p) != tc.line {
			t.Errorf("roundtrip %q = %q", tc.line, packetString(p))
		}
		if !tc.want(p) {
			t.Errorf("%q parsed as %T", tc.line, p)
		}
	}
	q, _ := ParseStrict("N0CALL>APRS:?APRS?48.1,11.5,0100")
	query := q.(*QueryPacket)
	if query.QueryType != "APRS" || query.Arguments != "48.1,11.5,0100" {
		t.Errorf("query fields = %+v", query)
	}
	grid, _ := ParseStrict("N0CALL>APRS:[IO91SX] near London")
	if p := grid.(*MaidenheadBeaconPacket); p.Locator != "IO91SX" || p.Comment != " near London" {
		t.Errorf("grid beacon = %+v", p)
	}
}

// TestStormDataParsingAndFormatting parses a storm descriptor surrounded by ordinary comment text
// and checks storm type, sustained/gust wind, pressure, and hurricane/tropical-storm/gale radii. It
// also checks the encoder emits the precise descriptor and that non-storm text is returned
// untouched as the remainder.
func TestStormDataParsingAndFormatting(t *testing.T) {
	storm, remainder := parseStormData("storm /HC/150^200/0980>090&030%040")
	if storm == nil || storm.Type != "HC" || storm.SustainedWindKnots == nil || *storm.SustainedWindKnots != 150 ||
		storm.GustKnots == nil || *storm.GustKnots != 200 || storm.PressureHectopascals == nil || *storm.PressureHectopascals != 980 ||
		storm.HurricaneRadiusNM == nil || *storm.HurricaneRadiusNM != 90 || storm.TropicalStormRadiusNM == nil || *storm.TropicalStormRadiusNM != 30 ||
		storm.GaleRadiusNM == nil || *storm.GaleRadiusNM != 40 || remainder != "storm " {
		t.Fatalf("storm=%#v remainder=%q", storm, remainder)
	}
	if got, want := encodeStormData(storm), "/HC/150^200/0980>090&030%040"; got != want {
		t.Errorf("encoded storm = %q, want %q", got, want)
	}
	if storm, remainder := parseStormData("ordinary comment"); storm != nil || remainder != "ordinary comment" {
		t.Errorf("non-storm parsed as storm=%#v remainder=%q", storm, remainder)
	}
}

// TestMoreNMEASentenceTypes parses VTG, GSA, GSV, and ZDA sentences and checks that all values,
// including checksums, are represented by the single Fields slice and round-trip exactly.
func TestMoreNMEASentenceTypes(t *testing.T) {
	cases := []struct {
		line, talker, typ string
		fields            []string
	}{
		{"N0CALL>APRS:$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K,A*1F", "GP", "VTG", []string{"054.7", "T", "034.4", "M", "005.5", "N", "010.2", "K", "A*1F"}},
		{"N0CALL>APRS:$GPGSA,A,3,04,05,09,12,24,25,29,02,15,18,26,,1.8,1.0,1.5*33", "GP", "GSA", []string{"A", "3", "04", "05", "09", "12", "24", "25", "29", "02", "15", "18", "26", "", "1.8", "1.0", "1.5*33"}},
		{"N0CALL>APRS:$GPGSV,2,1,08,01,40,083,41,02,17,308,42*70", "GP", "GSV", []string{"2", "1", "08", "01", "40", "083", "41", "02", "17", "308", "42*70"}},
		{"N0CALL>APRS:$GPZDA,201530.00,04,07,2002,00,00*60", "GP", "ZDA", []string{"201530.00", "04", "07", "2002", "00", "00*60"}},
	}
	for _, tc := range cases {
		p, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		nmea, ok := p.(*NMEAPacket)
		if !ok || nmea.Source != "N0CALL" || nmea.Destination != "APRS" || nmea.Talker != tc.talker || nmea.SentenceType != tc.typ || !equalStrings(nmea.Fields, tc.fields) {
			t.Fatalf("packet = %#v", p)
		}
		if packetString(p) != tc.line {
			t.Errorf("roundtrip = %q, want %q", packetString(p), tc.line)
		}
	}
}
