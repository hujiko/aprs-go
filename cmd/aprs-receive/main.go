// Command aprs-receive connects to APRS-IS and prints decoded packet structs
// as JSON.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
)

// main runs the aprs-receive command and streams decoded APRS-IS packets to stdout.
func main() {
	server := flag.String("server", envOr("APRS_IS_SERVER", "rotate.aprs.net:10152"), "APRS-IS server host:port")
	callsign := flag.String("callsign", os.Getenv("APRS_CALLSIGN"), "APRS-IS login callsign (or set APRS_CALLSIGN; omit for read-only login)")
	errorsOnly := flag.Bool("errors-only", false, "print only raw packet lines that fail parsing")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := readLive(ctx, *server, strings.TrimSpace(*callsign), *errorsOnly); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "aprs-receive:", err)
		os.Exit(1)
	}
}

// readLive connects to server with callsign and prints packets until the stream
// ends or ctx is canceled. When errorsOnly is true it prints only invalid raw lines.
func readLive(ctx context.Context, server, callsign string, errorsOnly bool) error {
	fmt.Fprintf(os.Stderr, "connecting to APRS-IS server %s\n", server)
	stream, err := aprsis.Connect(ctx, aprsis.StreamConfig{
		Server: server, Callsign: callsign, Software: "github.com/hujiko/aprs-go 1.0",
		OnComment: func(line string) {
			fmt.Fprintln(os.Stderr, line)
		},
	})
	if err != nil {
		return err
	}
	defer stream.Close()
	fmt.Fprintf(os.Stderr, "connected to %s; waiting for APRS-IS packets\n", server)

	for {
		line, result, err := stream.NextWithRaw()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if line == "" {
				return err
			}
			if errorsOnly {
				if _, writeErr := fmt.Fprintln(os.Stdout, line); writeErr != nil {
					return writeErr
				}
			} else {
				fmt.Fprintf(os.Stderr, "parse packet: %v: %s\n", err, line)
			}
			continue
		}
		if errorsOnly {
			continue
		}

		encoded, err := json.Marshal(result.Packet)
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode parsed packet: %v\n", err)
			continue
		}
		if _, err := fmt.Fprintln(os.Stdout, string(encoded)); err != nil {
			return err
		}
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
