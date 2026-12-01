package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example shows that unknown packet data types can still be inspected and round-tripped.
// main demonstrates parse unknown with the aprs-go package.
func main() {
	result, err := tnc2.ParseDetailed("N0CALL>APRS:~custom-data")
	if err != nil {
		log.Fatal(err)
	}

	// An unrecognized packet is returned as *packet.GenericPacket. tnc2.Marshal preserves its data.
	generic := result.Packet.(*packetmodel.GenericPacket)
	printHeader(generic)
	fmt.Printf("decode status: %s\n", result.Status)
	fmt.Println(mustMarshal(result.Packet))
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.GenericPacket) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "N0CALL".
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because this sample has no path entries.
		packet.DataTypeID,  // Unrecognized data type marker: "~".
		packet.ReceivedAt,  // Receive timestamp metadata is not carried in the TNC2 input line.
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
