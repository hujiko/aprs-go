package aprsis

import (
	"strconv"
	"strings"
)

// aprsISPasscode returns the APRS-IS passcode derived from a callsign. The
// SSID is ignored, as required by the APRS-IS passcode algorithm.
func aprsISPasscode(callsign string) string {
	callsign = strings.ToUpper(strings.TrimSpace(callsign))
	if ssid := strings.IndexByte(callsign, '-'); ssid >= 0 {
		callsign = callsign[:ssid]
	}

	hash := uint16(0x73e2)
	for index := 0; index < len(callsign); index += 2 {
		first := uint16(callsign[index]) << 8
		var second uint16
		if index+1 < len(callsign) {
			second = uint16(callsign[index+1])
		}
		hash ^= first | second
	}
	return strconv.Itoa(int(hash & 0x7fff))
}
