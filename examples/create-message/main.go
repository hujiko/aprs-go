package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example creates a directed APRS message with a message ID.
// main demonstrates create message with the aprs-go package.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS"}, // APRS destination for the message packet.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Hello there", // Message body.
		MessageID: "7",           // Optional ID used to track this message.
	}
	// tnc2.Marshal formats the directed-message marker, padded addressee, body, and ID.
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
