package tnc2

import (
	"strconv"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// parseInt converts input to an integer and returns zero if it is not valid.
func parseInt(input string) int { number, _ := strconv.Atoi(input); return number }

// intPtr returns a pointer to value.
func intPtr(number int) *int { return &number }

// isBeaconDestination reports whether address is a configured APRS beacon destination.
func isBeaconDestination(input string) bool {
	for _, value := range beaconAddresses {
		if input == value {
			return true
		}
	}
	return false
}

// isQConstruct reports whether entry has the three-character form of an APRS-IS q construct.
func isQConstruct(entry string) bool {
	if len(entry) != 3 || entry[0] != 'q' {
		return false
	}
	for index := 1; index < len(entry); index++ {
		if entry[index] < 'A' || entry[index] > 'Z' && (entry[index] < 'a' || entry[index] > 'z') {
			return false
		}
	}
	return true
}

// formatGenericHeader formats packet's source, destination, path, and APRS-IS q metadata.
func formatGenericHeader(packet *genericPacket) string {
	return formatTNC2Header(packet.Header)
}

// packetHeaderDestination returns the stored destination, or builds the encoded
// Mic-E destination from the packet's canonical decoded fields.
func packetHeaderDestination(packet packetContract, common *packetHeader) string {
	if micE, ok := packet.(*packetmodel.MICEPacket); ok {
		return encodeMicEDestination(micE)
	}
	return common.Destination
}

// formatHeader joins a source, destination, and optional comma-separated path into
// the header portion of an APRS-IS packet.
func formatHeader(source, destination string, path []string) string {
	header := source + ">" + destination
	if len(path) > 0 {
		header += "," + strings.Join(path, ",")
	}
	return header
}
