package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/afsk"
)

// This example parses a directed APRS message from an AX.25 NRZI level stream.
// main demonstrates parse nrzi with the aprs-go package.
func main() {
	// These levels are the NRZI-encoded, bit-stuffed stream for the message
	// shown in the create-nrzi example. Either absolute signal polarity works.
	const levelsText = "1111111011010100101011001001001100010011010101101010100101010001011110110101000100010100110101001011101101000100101011101111001100100100101101001100101100101110101010011101000111010101010111110011110111001001101000100101011011010110001010010101001010101101010100101010110100111101100010011001000110010001011000010101001001010001011000010101001010011110101100011001000101010010100111101101111001010001101100010111000101001110011011100101000101101110001111101010001001011101001011110010111011111110"
	levels := make([]bool, len(levelsText))
	for index, value := range levelsText {
		if value != '0' && value != '1' {
			log.Fatalf("invalid NRZI level %q at offset %d", value, index)
		}
		levels[index] = value == '1'
	}

	packet, err := afsk.ParseNRZI(levels)
	if err != nil {
		log.Fatal(err)
	}
	// tnc2.Marshal encodes the parsed packet as TNC2 text.
	fmt.Println("TNC2:", mustMarshal(packet))

	message := packet.(*packetmodel.MessagePacket)
	fmt.Printf("message: to=%q text=%q id=%q\n",
		message.Addressee, // Addressee: "K1ABC".
		message.Text,      // Message text: "Meet at the trailhead".
		message.MessageID, // Message ID: "01".
	)
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
