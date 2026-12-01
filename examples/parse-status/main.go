package main

import (
	"fmt"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// This example parses a station status report, whose data starts with >.
// main demonstrates parse status with the aprs-go package.
func main() {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>Testing aprs-go")
	if err != nil {
		log.Fatal(err)
	}

	// StatusPacket.Status contains "Testing aprs-go". Its embedded Base
	// also provides Source ("N0CALL") and Destination ("APRS").
	status := packet.(*packetmodel.StatusPacket)
	printHeader(&status.Base)
	fmt.Printf("status: text=%q timestamp=%v maidenhead=%q symbol-table=%q symbol-id=%q beam-heading=%v erp-code=%v\n",
		status.Status,      // Status text: "Testing aprs-go".
		status.Timestamp,   // Status timestamp: nil because none was included.
		status.Maidenhead,  // Maidenhead locator: empty because none was included.
		status.SymbolTable, // Symbol table: empty because no locator was included.
		status.SymbolID,    // Symbol code: empty because no locator was included.
		status.BeamHeading, // Beam heading: nil because none was included.
		status.ERPCode,     // ERP code: zero because none was included.
	)
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.Base) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "N0CALL".
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because this sample has no path entries.
		packet.DataTypeID,  // Data type marker: ">" for a status report.
		packet.ReceivedAt,  // Receive timestamp metadata is not carried in the TNC2 input line.
	)
}
