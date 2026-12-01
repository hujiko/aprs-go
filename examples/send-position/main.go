// send-position creates an untimestamped position report and sends it to APRS-IS.
package main

import (
	"context"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main demonstrates send position with the aprs-go package.
func main() {
	// Replace this placeholder with your verified APRS-IS callsign.
	// The packet source should use the same callsign as the login.
	const callsign = "YOURCALL"
	// Replace this with your software name and version.
	const software = "my-tracker 2.3.1"

	// ConnectSender only returns after APRS-IS confirms a verified login.
	sender, err := aprsis.ConnectSender(context.Background(), aprsis.SenderConfig{
		Callsign: callsign,
		Software: software,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer sender.Close()

	packet := &packetmodel.PositionPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: callsign, // Station sending this position report.
		Destination: "APRS"}, // APRS destination used for this report.
	}, Latitude: 49.0583, // Latitude in decimal degrees; positive is north.
		Longitude:   -72.0292,        // Longitude in decimal degrees; negative is west.
		SymbolTable: "/",             // Selects the primary APRS symbol table.
		SymbolID:    "-",             // Symbol code from that table.
		Comment:     "Hello from Go", // Free text appended after the position.
	}

	// SendPacket formats the position and transmits its TNC2 packet line.
	if err := sender.SendPacket(packet); err != nil {
		_ = sender.Close()
		log.Fatal(err)
	}
	fmt.Printf("sent position packet: %s\n", mustMarshal(packet))
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
