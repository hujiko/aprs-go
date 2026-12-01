package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"time"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example creates a live object report with a UTC timestamp and nested position.
// main constructs and prints an example APRS object packet.
func main() {
	packet := &packetmodel.ObjectPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station reporting the object.
		Destination: "APRS"}, // APRS destination for the object report.
	}, Name: "FieldTent", // Object name; APRS object names are limited to nine characters.
		Alive:         true, // true selects the live marker *; false selects the inactive marker /.
		Timestamp:     timePtr(time.Date(2026, time.December, 1, 12, 30, 0, 0, time.UTC)),
		TimestampType: "z", // z means the object timestamp is UTC.
		Position: packetmodel.PositionPacket{
			Latitude:    52.52,  // Object latitude in decimal degrees.
			Longitude:   13.405, // Object longitude in decimal degrees.
			SymbolTable: "/",    // Primary APRS symbol table.
			SymbolID:    "-",    // Object symbol code from the selected table.
		},
	}
	// tnc2.Marshal combines the name, alive marker, timestamp, and nested position into one packet.
	fmt.Println(mustMarshal(packet))
}

// timePtr returns a pointer to value.
func timePtr(value time.Time) *time.Time { return &value }

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
