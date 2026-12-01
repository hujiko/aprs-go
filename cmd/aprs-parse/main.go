// Command aprs-parse reads TNC2/APRS packet lines from stdin and prints their
// decoded packet structs as JSON.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// main runs the aprs-parse command, using stdin and emitting decoded packets as JSON.
func main() {
	exitCode := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

// run parses command-line args, reads packet lines from input, and writes results
// to output and diagnostics. It returns an exit code suitable for os.Exit.
func run(args []string, input io.Reader, output, diagnostics io.Writer) int {
	flags := flag.NewFlagSet("aprs-parse", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	errorsOnly := flags.Bool("errors-only", false, "print only raw packet lines that fail parsing")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if err := readPacketsWith(input, output, diagnostics, *errorsOnly, tnc2.ParseStrict, json.Marshal); err != nil {
		fmt.Fprintln(diagnostics, "aprs:", err)
		return 1
	}
	return 0
}

// readPackets parses packet lines from input and writes either JSON packets or
// parse failures to output according to errorsOnly. It returns scanner or write errors.
func readPackets(input io.Reader, output io.Writer, errorsOnly bool) error {
	return readPacketsWith(input, output, os.Stderr, errorsOnly, tnc2.ParseStrict, json.Marshal)
}

type packetParser func(string) (packetmodel.Packet, error)
type packetJSONEncoder func(any) ([]byte, error)

// readPacketsWith parses input lines using parse and encodes successful packets
// with marshal. It writes results and diagnostics to the supplied writers and
// returns scanner, flush, or output write errors.
func readPacketsWith(input io.Reader, output, diagnostics io.Writer, errorsOnly bool, parse packetParser, marshal packetJSONEncoder) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	writer := bufio.NewWriter(output)
	defer writer.Flush()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if !errorsOnly {
				fmt.Fprintln(diagnostics, line)
			}
			continue
		}

		packet, err := parse(line)
		if err != nil {
			if errorsOnly {
				if _, writeErr := fmt.Fprintln(writer, line); writeErr != nil {
					return writeErr
				}
				if flushErr := writer.Flush(); flushErr != nil {
					return flushErr
				}
			} else {
				fmt.Fprintf(diagnostics, "parse packet: %v: %s\n", err, line)
			}
			continue
		}
		if errorsOnly {
			continue
		}
		encoded, err := marshal(packet)
		if err != nil {
			fmt.Fprintf(diagnostics, "encode parsed packet: %v\n", err)
			continue
		}
		if _, err := writer.Write(append(encoded, '\n')); err != nil {
			return err
		}
		if err := writer.Flush(); err != nil {
			return err
		}
	}
	return scanner.Err()
}
