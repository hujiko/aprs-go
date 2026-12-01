package main

import (
	"encoding/hex"
	"fmt"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/kiss"
)

// This example creates a directed APRS message and wraps it as a KISS frame.
// main demonstrates create kiss with the aprs-go package.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS",               // APRS destination for the message packet.
		Path:        []string{"WIDE1-1"}}, // Digipeater path for the AX.25 frame.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Meet at the trailhead", // Message body.
		MessageID: "01",                    // Optional ID used to track this message.
	}
	// MarshalKISSFrame creates a port-0 data frame. The TNC supplies AX.25 flags,
	// FCS, bit stuffing, and radio encoding after it receives this frame.
	frame, err := kiss.MarshalFrame(packet)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("KISS frame (hex): %s\n", hex.EncodeToString(frame))
}
