package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example creates a station status report from a source callsign and status text.
// main demonstrates create status with the aprs-go package.
func main() {
	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the status report.
		Destination: "APRS"}, // APRS destination for the report.
	}, Status: "Testing aprs-go", // Text sent after the status marker (>).
	}
	// tnc2.Marshal builds the complete TNC2 packet line from the header and status text.
	fmt.Println(mustMarshal(packet))
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
