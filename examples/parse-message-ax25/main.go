package main

import (
	"encoding/hex"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/ax25"
)

// This example parses a directed APRS message from an AX.25 UI frame.
// main demonstrates parse message ax25 with the aprs-go package.
func main() {
	// This unstuffed frame includes its opening and closing flags and FCS.
	const frameHex = "7e" +
		"82a0a4a6404060" + // Destination APRS.
		"9c608682989860" + // Source N0CALL.
		"ae92888a624063" + // Digipeater WIDE1-1.
		"03f0" + // UI control and no-layer-3 PID.
		"3a4b31414243202020203a4d6565742061742074686520747261696c686561647b3031" + // APRS message information field.
		"4647" + // FCS.
		"7e"
	frame, err := hex.DecodeString(frameHex)
	if err != nil {
		log.Fatal(err)
	}

	packet, err := ax25.ParseAX25(frame)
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
