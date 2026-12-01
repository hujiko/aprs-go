package main

import (
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// This example parses a third-party packet and then reads the encapsulated status.
// main demonstrates parse third party with the aprs-go package.
func main() {
	packet, err := tnc2.ParseStrict("IGATE>APRS:}N0CALL>APRS:>Hello from inside")
	if err != nil {
		log.Fatal(err)
	}

	// Inner is the encapsulated packet parsed separately. This sample's Inner is
	// a StatusPacket with Status text "Hello from inside".
	thirdParty := packet.(*packetmodel.ThirdPartyPacket)
	inner := thirdParty.Inner.(*packetmodel.StatusPacket)
	printHeader(&thirdParty.Base)
	fmt.Printf("encapsulation: text=%q inner-type=%q\n",
		mustMarshal(thirdParty.Inner), // Encapsulated packet text: "N0CALL>APRS:>Hello from inside".
		thirdParty.Inner.PacketType(), // Inner data type marker: ">" for a status report.
	)
	printHeader(&inner.Base)
	fmt.Printf("inner status: text=%q timestamp=%v maidenhead=%q symbol-table=%q symbol-id=%q beam-heading=%v erp-code=%v\n",
		inner.Status,      // Inner status text: "Hello from inside".
		inner.Timestamp,   // Status timestamp: nil because none was included.
		inner.Maidenhead,  // Maidenhead locator: empty because none was included.
		inner.SymbolTable, // Symbol table: empty because no locator was included.
		inner.SymbolID,    // Symbol code: empty because no locator was included.
		inner.BeamHeading, // Beam heading: nil because none was included.
		inner.ERPCode,     // ERP code: zero because none was included.
	)
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.Base) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "IGATE" for the outer packet or "N0CALL" for the inner packet.
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because these samples have no path entries.
		packet.DataTypeID,  // Data type marker: "}" outside and ">" inside.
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
