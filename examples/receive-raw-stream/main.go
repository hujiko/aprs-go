// receive-raw-stream shows how to keep the original TNC2 line alongside the
// parsed packet, including when a line cannot be parsed.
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

// main demonstrates receive raw stream with the aprs-go package.
func main() {
	// Cancel the stream cleanly when the user presses Ctrl-C or the process
	// receives SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// With no callsign, the library uses the unverified read-only N0CALL/-1 login.
	// Replace Software with your software name and version.
	stream, err := aprsis.Connect(ctx, aprsis.StreamConfig{
		Software: "my-tracker 2.3.1",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		// NextWithRaw returns raw as a string containing the original TNC2 line
		// (without its line ending), plus the parsed packet. On a parse failure,
		// packet is nil, err describes the problem, and raw still has the input.
		raw, packet, err := stream.NextWithRaw()
		if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			if raw != "" {
				// Preserve or inspect malformed input using raw; it is not lost just
				// because the library could not decode it into a packet struct.
				fmt.Fprintf(os.Stderr, "could not parse %q: %v\n", raw, err)
				continue
			}
			// raw is empty when NextWithRaw could not return an input line, such as
			// on a stream read error. EOF and cancellation are handled above.
			log.Fatal(err)
		}

		fmt.Printf("raw TNC2 line: %s\n", raw)

		// packet implements packet.Packet. ParseStrict chooses a concrete
		// struct based on the APRS data type; inspect that type to access fields.
		common := packet.HeaderMetadata()
		fmt.Printf("parsed %T: source=%s destination=%s\n",
			packet, common.Source, common.Destination)
		switch typedPacket := packet.(type) {
		case *packetmodel.MessagePacket:
			fmt.Printf("message to %s: %q (ID %s)\n", typedPacket.Addressee, typedPacket.Text, typedPacket.MessageID)
		case *packetmodel.PositionPacket:
			fmt.Printf("position: %.5f, %.5f\n", typedPacket.Latitude, typedPacket.Longitude)
		default:
			fmt.Printf("packet data type: %q\n", packet.PacketType())
		}
	}
}
