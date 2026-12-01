package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example creates a telemetry report with four analog readings and eight digital bits.
// main demonstrates create telemetry with the aprs-go package.
func main() {
	packet := &packetmodel.TelemetryPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the telemetry report.
		Destination: "APRS"}, // APRS destination for the report.
	}, Sequence: "001", // Three-character sequence identifier.
		Values: []float64{123, 456, 789, 1}, // Analog channel readings, each formatted as three digits.
		Bits:   "01010101",                  // Eight digital channel states, written as 0s and 1s.
	}
	// tnc2.Marshal encodes the sequence, analog readings, and bit field in a telemetry packet.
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
