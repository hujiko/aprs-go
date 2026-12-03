// Command aprs-parse-audit records APRS-IS packets rejected by ParseStrict or
// packets that ParseDetailed cannot parse.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
	"github.com/hujiko/aprs-go/tnc2"
)

func main() {
	server := flag.String("server", envOr("APRS_IS_SERVER", "rotate.aprs.net:10152"), "APRS-IS server host:port")
	output := flag.String("output", "aprs-strict-rejected.txt", "file to append raw packets rejected by ParseStrict or ParseDetailed")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := capture(ctx, *server, *output); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "aprs-parse-audit:", err)
		os.Exit(1)
	}
}

func capture(ctx context.Context, server, output string) error {
	stream, err := aprsis.Connect(ctx, aprsis.StreamConfig{
		Server: server, Software: "aprs-parse-audit 1.0",
		OnComment: func(line string) { fmt.Fprintln(os.Stderr, line) },
	})
	if err != nil {
		return err
	}
	defer stream.Close()
	return recordPackets(ctx, stream, output)
}

type rawPacketStream interface {
	NextWithRaw() (string, tnc2.ParseResult, error)
}

func recordPackets(ctx context.Context, stream rawPacketStream, output string) error {
	file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open output file %q: %w", output, err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	var stored uint64
	for {
		raw, result, streamErr := stream.NextWithRaw()
		if errors.Is(streamErr, io.EOF) {
			return writer.Flush()
		}
		if raw == "" {
			if streamErr != nil {
				if ctx.Err() != nil {
					return writer.Flush()
				}
				return streamErr
			}
			continue
		}
		if streamErr != nil {
			// NextWithRaw returns the original line alongside ParseDetailed errors.
			// Preserve it in the audit file and report the reason separately.
			fmt.Fprintf(os.Stderr, "could not parse packet; recording raw line: %v\n", streamErr)
		} else if result.ParsedAsStrict || isDocumentedStrictRejection(result) {
			continue
		}
		if _, err := fmt.Fprintln(writer, raw); err != nil {
			return fmt.Errorf("write output file %q: %w", output, err)
		}
		if err := writer.Flush(); err != nil {
			return fmt.Errorf("flush output file %q: %w", output, err)
		}
		stored++
		if stored%100 == 0 {
			fmt.Fprintf(os.Stderr, "stored %d rejected or unparseable packets in %s\n", stored, output)
		}
	}
}

func isDocumentedStrictRejection(result tnc2.ParseResult) bool {
	if result.Status != tnc2.DecodePartial {
		return false
	}
	for _, warning := range result.Warnings {
		if strings.HasPrefix(warning, "nonstandard position timestamp ") &&
			strings.HasSuffix(warning, " was interpreted as HHMMSS") {
			return true
		}
		if warning == `object timestamp "000000z" has invalid day 00` {
			return true
		}
	}
	return false
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
