package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example creates an untimestamped position report from typed fields.
// main demonstrates create position with the aprs-go package.
func main() {
	packet := &packetmodel.PositionPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending this packet.
		Destination: "APRS"}, // APRS destination used for this report.
	}, Latitude: 49.0583, // Latitude in decimal degrees; positive is north.
		Longitude:   -72.0292,        // Longitude in decimal degrees; negative is west.
		SymbolTable: "/",             // Selects the primary APRS symbol table.
		SymbolID:    "-",             // Symbol code from that table.
		Comment:     "Hello from Go", // Free text appended after the position.
	}
	// tnc2.Marshal encodes the typed values as a TNC2 line, including the position marker.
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
