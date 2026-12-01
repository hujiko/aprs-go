// receive-filter-stream shows how to select packets by type, source, and
// recipient. Change the filter values to match the traffic you want to receive.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	packetmodel "github.com/hujiko/aprs-go/packet"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main demonstrates receive filter stream with the aprs-go package.
func main() {
	// Use a context so Ctrl-C closes the live APRS-IS connection.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stream, err := aprsis.Connect(ctx, aprsis.StreamConfig{
		// Replace this with your software name and version.
		Software: "my-tracker 2.3.1",
		Filter: aprsis.PacketFilter{
			// Types selects APRS data type identifiers. This accepts either
			// directed messages (':') or position reports ('!'). Add more values
			// to accept more types. Omit Types (or leave it nil) to accept all types.
			// The complete list of constants is in examples/README.md.
			Types: []packetmodel.DataTypeID{packetmodel.DTIMessage, packetmodel.DTIPosition},
			// From matches packet source callsigns. Either listed source is accepted.
			From: []string{"N0CALL", "K1ABC-9"},
			// To matches the packet destination, directed-message addressee, or
			// telemetry-definition addressee.
			To: []string{"K1ABC", "N0CALL"},
			// Entries within each field are ORed; populated fields are ANDed.
			// With both From and To set, a packet must match both groups.
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		// Packets that do not match the filter are skipped by Next.
		packet, err := stream.Next()
		if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			log.Fatal(err)
		}

		// Common header fields are available on every parsed packet.
		common := packet.HeaderMetadata()
		fmt.Printf("%s from %s to %s\n", packet.PacketType(), common.Source, common.Destination)

		// Next returns the Packet interface. ParseStrict creates a different concrete
		// struct for each APRS packet type; this type switch checks which one
		// arrived so the matching struct's fields can be accessed. The filter
		// allows both messages and positions.
		switch typedPacket := packet.(type) {
		case *packetmodel.MessagePacket:
			fmt.Printf("message for %s: %q (ID %s)\n", typedPacket.Addressee, typedPacket.Text, typedPacket.MessageID)
		case *packetmodel.PositionPacket:
			fmt.Printf("position: %.5f, %.5f\n", typedPacket.Latitude, typedPacket.Longitude)
		}
	}
}
