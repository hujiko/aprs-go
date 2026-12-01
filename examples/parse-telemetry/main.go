package main

import (
	"fmt"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// This example parses a telemetry report and prints its analog values and digital bits.
// main demonstrates parse telemetry with the aprs-go package.
func main() {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:T#001,123,456,789,001,005,01010101")
	if err != nil {
		log.Fatal(err)
	}

	// TelemetryPacket.Sequence preserves the three-character "001" identifier,
	// Values contains [123 456 789 1 5], and Bits contains "01010101".
	// Its embedded Base has Source "N0CALL" and Destination "APRS".
	telemetry := packet.(*packetmodel.TelemetryPacket)
	printHeader(&telemetry.Base)
	fmt.Printf("telemetry: sequence=%q values=%v bits=%q comment=%q\n",
		telemetry.Sequence, // Three-character sequence identifier: "001".
		telemetry.Values,   // Five analog readings: [123 456 789 1 5].
		telemetry.Bits,     // Eight digital bits: "01010101".
		telemetry.Comment,  // Telemetry comment: empty because none was included.
	)
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.Base) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "N0CALL".
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because this sample has no path entries.
		packet.DataTypeID,  // Data type marker: "T" for telemetry.
		packet.ReceivedAt,  // Receive timestamp metadata is not carried in the TNC2 input line.
	)
}
