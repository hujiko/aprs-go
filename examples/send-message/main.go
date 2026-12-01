// send-message creates a directed APRS message and sends it to APRS-IS.
package main

import (
	"context"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main demonstrates send message with the aprs-go package.
func main() {
	// Replace this placeholder with your verified APRS-IS callsign.
	// The packet source should use the same callsign as the login.
	const callsign = "YOURCALL"
	// Replace this with your software name and version.
	const software = "my-tracker 2.3.1"

	// ConnectSender requires APRS-IS to verify this login before it can send.
	sender, err := aprsis.ConnectSender(context.Background(), aprsis.SenderConfig{
		Callsign: callsign,
		Software: software,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer sender.Close()

	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: callsign, // Station sending the message.
		Destination: "APRS"}, // APRS destination for the message packet.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Hello there", // Message body.
		MessageID: "7",           // Optional ID used to track this message.
	}

	// SendPacket formats the directed-message marker, padded addressee, body,
	// and message ID before transmitting the packet to APRS-IS.
	if err := sender.SendPacket(packet); err != nil {
		_ = sender.Close()
		log.Fatal(err)
	}
	fmt.Printf("sent message packet: %s\n", mustMarshal(packet))
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
