package main

import (
	"fmt"
	"log"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/afsk"
)

// This example creates a directed APRS message and encodes it as an
// AX.25 bit-stuffed NRZI level stream.
// main demonstrates create nrzi with the aprs-go package.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS",               // APRS destination for the message packet.
		Path:        []string{"WIDE1-1"}}, // Digipeater path for the AX.25 frame.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Meet at the trailhead", // Message body.
		MessageID: "01",                    // Optional ID used to track this message.
	}
	// MarshalNRZI includes AX.25 flags and bit stuffing, then encodes each zero
	// bit as a level transition. The initial output level is low.
	levels, err := afsk.MarshalNRZI(packet)
	if err != nil {
		log.Fatal(err)
	}

	var output strings.Builder
	for _, level := range levels {
		if level {
			output.WriteByte('1')
		} else {
			output.WriteByte('0')
		}
	}
	fmt.Println("NRZI levels:", output.String())
}
