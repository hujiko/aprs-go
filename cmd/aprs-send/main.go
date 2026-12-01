// Command aprs-send builds and sends a status packet to APRS-IS.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/hujiko/aprs-go/tnc2"
	"os"
	"os/signal"
	"strings"
	"syscall"

	packetmodel "github.com/hujiko/aprs-go/packet"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main parses command-line options and sends the requested APRS status packet.
func main() {
	server := flag.String("server", envOr("APRS_IS_SERVER", "rotate.aprs.net:10152"), "APRS-IS server host:port")
	callsign := flag.String("callsign", os.Getenv("APRS_CALLSIGN"), "verified APRS-IS login callsign (or set APRS_CALLSIGN)")
	status := flag.String("status", "Testing aprs-go", "status text to send")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "aprs-send: unexpected arguments")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := sendStatus(ctx, *server, strings.TrimSpace(*callsign), *status); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "aprs-send:", err)
		os.Exit(1)
	}
}

// sendStatus connects to server as callsign and sends status as an APRS packet.
// It returns any connection, login, or transmission error.
func sendStatus(ctx context.Context, server, callsign, status string) error {
	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: callsign,
		Destination: "APRS"},
	}, Status: status,
	}

	sender, err := aprsis.ConnectSender(ctx, aprsis.SenderConfig{
		Server: server, Callsign: callsign, Software: "github.com/hujiko/aprs-go 1.0",
	})
	if err != nil {
		return err
	}
	defer sender.Close()

	if err := sender.SendPacket(packet); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "sent status packet to %s: %s\n", server, mustMarshal(packet))
	return nil
}

// envOr returns the non-empty environment value for key, or fallback otherwise.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// mustMarshal formats a packet as its TNC2 wire representation for this example.
func mustMarshal(value packetmodel.Packet) string {
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(err)
	}
	return line
}
