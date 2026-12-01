package main

import (
	"fmt"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// This example parses a directed message and reads its addressee, text, and ID.
// main demonstrates parse message with the aprs-go package.
func main() {
	// The four spaces after K1ABC pad the addressee to APRS's nine-character field.
	packet, err := tnc2.ParseStrict("N0CALL>APRS::K1ABC    :Hello there{7")
	if err != nil {
		log.Fatal(err)
	}

	// MessagePacket.Addressee is "K1ABC" (padding is removed), Text is "Hello there",
	// and MessageID is "7". Its embedded Base has Source "N0CALL"
	// and Destination "APRS".
	message := packet.(*packetmodel.MessagePacket)
	printHeader(&message.Base)
	fmt.Printf("message: to=%q text=%q id=%q ack=%q reject=%q\n",
		message.Addressee, // Addressee, with APRS padding removed: "K1ABC".
		message.Text,      // Message text: "Hello there".
		message.MessageID, // Message ID: "7".
		message.Ack,       // Acknowledgment ID: empty because this is not an acknowledgment.
		message.Reject,    // Rejection ID: empty because this is not a rejection.
	)
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.Base) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "N0CALL".
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because this sample has no path entries.
		packet.DataTypeID,  // Data type marker: ":" for a message.
		packet.ReceivedAt,  // Receive timestamp metadata is not carried in the TNC2 input line.
	)
}
