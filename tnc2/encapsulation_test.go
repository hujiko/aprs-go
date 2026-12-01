package tnc2

import "testing"

// TestThirdPartyPacket parses a third-party wrapper whose inner packet is a position from WB4APR-14
// with a three-entry path. It checks the outer station pair, inner source/destination/path,
// coordinates and symbol, then requires the nested packet to serialize back to the original line.
func TestThirdPartyPacket(t *testing.T) {
	line := "N0CALL>APRS:}WB4APR-14>APRS,RELAY,TCPIP,G9RXG*:!4903.50N/07201.75W>"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	thirdParty, ok := packet.(*ThirdPartyPacket)
	if !ok {
		t.Fatalf("packet = %T, want *ThirdPartyPacket", packet)
	}
	if thirdParty.Source != "N0CALL" || thirdParty.Destination != "APRS" {
		t.Errorf("outer address = %s>%s, want N0CALL>APRS", thirdParty.Source, thirdParty.Destination)
	}
	inner, ok := thirdParty.Inner.(*PositionPacket)
	if !ok {
		t.Fatalf("inner packet = %T, want *PositionPacket", thirdParty.Inner)
	}
	if inner.Source != "WB4APR-14" || inner.Destination != "APRS" || len(inner.Path) != 3 || inner.Path[0] != "RELAY" || inner.Path[1] != "TCPIP" || inner.Path[2] != "G9RXG*" || inner.Latitude != 49.05833333333333 || inner.Longitude != -72.02916666666667 || inner.SymbolTable != "/" || inner.SymbolID != ">" {
		t.Errorf("inner position = %+v", inner)
	}
	if got := packetString(thirdParty); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestUserDefinedPacket parses both supported user-defined DTI forms and checks the source,
// destination, one-byte user ID, one-byte user type, and remaining payload. Each decoded packet
// must format to exactly the input line, preserving which introducer form was used.
func TestUserDefinedPacket(t *testing.T) {
	for _, tc := range []struct {
		line             string
		userID, userType byte
		payload          string
	}{{"N0CALL>APRS:{Q1qwerty", 'Q', '1', "qwerty"}, {"N0CALL>APRS:{{zasdfg", '{', 'z', "asdfg"}} {
		line := tc.line
		packet, err := ParseStrict(line)
		if err != nil {
			t.Fatal(err)
		}
		user, ok := packet.(*UserDefinedPacket)
		if !ok {
			t.Fatalf("packet = %#v, want typed user-defined packet", packet)
		}
		if user.Source != "N0CALL" || user.Destination != "APRS" || user.UserID != tc.userID || user.UserType != tc.userType || user.Payload != tc.payload {
			t.Errorf("user packet = %+v, want source N0CALL, destination APRS, id %q, type %q, payload %q", user, tc.userID, tc.userType, tc.payload)
		}
		if got := packetString(user); got != line {
			t.Errorf("round-trip = %q, want %q", got, line)
		}
	}
}
