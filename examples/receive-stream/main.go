// receive-stream connects to APRS-IS and prints decoded packets as they arrive.
// It uses the library's default unverified read-only login.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	packetmodel "github.com/hujiko/aprs-go/packet"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main demonstrates receive stream with the aprs-go package.
func main() {
	// Cancel the connection cleanly when the user presses Ctrl-C or the process
	// receives SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Without your own callsign, leave Callsign empty. The
	// library connects with the unverified, read-only N0CALL/-1 login.
	config := aprsis.StreamConfig{
		// Replace this with your software name and version.
		Software: "my-tracker 2.3.1",
	}

	// To connect with your APRS-IS callsign, set it here; the passcode is
	// generated automatically:
	// config.Callsign = "YOURCALL"
	// Software identifies this client and version in the APRS-IS login. Supply
	// a one-word name and version separated by a space.

	// Connect opens a live TCP stream to the configured APRS-IS server. The
	// default server is rotate.aprs.net:10152.
	stream, err := aprsis.Connect(ctx, config)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		// Next blocks until a packet arrives, the connection ends, or ctx is
		// cancelled. The stream returns parsed packets, ready to inspect.
		packet, err := stream.Next()
		if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		// Every packet exposes common header fields. Its concrete type has
		// additional decoded attributes, such as message text or coordinates.
		common := packet.HeaderMetadata()
		fmt.Printf("type %q, source %s, destination %s\n",
			packet.PacketType(), common.Source, common.Destination)

		// Next returns the Packet interface. ParseStrict creates a different concrete
		// struct for each APRS packet type; this type switch checks which one
		// arrived so the matching struct's fields can be accessed.
		switch typedPacket := packet.(type) {
		case *packetmodel.MessagePacket:
			// MessagePacket exposes the addressee, text, and optional message ID.
			fmt.Printf("message from %s to %s: %q (ID %s)\n",
				typedPacket.Source, typedPacket.Addressee, typedPacket.Text, typedPacket.MessageID)
		case *packetmodel.PositionPacket:
			fmt.Printf("position: %.5f, %.5f\n", typedPacket.Latitude, typedPacket.Longitude)
		}

		// tnc2.Marshal returns the packet's TNC2 text representation.
		fmt.Println(mustMarshal(packet))
	}
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
