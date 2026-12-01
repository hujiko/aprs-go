package main

import (
	"encoding/hex"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/ax25"
)

// This example creates a directed APRS message with a message ID, then formats
// it as both TNC2 text and AX.25.
// main demonstrates create message ax25 with the aprs-go package.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS",               // APRS destination for the message packet.
		Path:        []string{"WIDE1-1"}}, // Digipeater path for the AX.25 frame.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Meet at the trailhead", // Message body.
		MessageID: "01",                    // Optional ID used to track this message.
	}
	// tnc2.Marshal formats the directed-message marker, padded addressee, body, and ID
	// as TNC2 text.
	fmt.Println("TNC2:", mustMarshal(packet))

	// MarshalAX25 encodes the packet as an AX.25 UI frame with flags and an FCS.
	frame, err := ax25.MarshalAX25(packet)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AX.25 frame octets (hex): %s\n", hex.EncodeToString(frame))
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
