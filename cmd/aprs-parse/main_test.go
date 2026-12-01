package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// TestReadPacketsErrorsOnlySkipsNoticesAndParsedPackets gives the command reader a server notice,
// one valid packet, and one malformed line. In errors-only mode, only the malformed original line
// should be written; notices and successfully parsed packets must not appear in output.
func TestReadPacketsErrorsOnlySkipsNoticesAndParsedPackets(t *testing.T) {
	input := "# aprsc server notice\n" +
		"M0ZPU-7>APRS,WIDE2-2,qAR,MB7UPE:>ready\n" +
		"not an APRS packet\n"
	var output bytes.Buffer
	if err := readPackets(bytes.NewBufferString(input), &output, true); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "not an APRS packet\n"; got != want {
		t.Errorf("errors-only output = %q, want %q", got, want)
	}
}

type failingWriter struct{ err error }

// Write returns the configured synthetic error for failure-path tests.
func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

type failingReader struct{ err error }

// Read returns the configured synthetic error for failure-path tests.
func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func assertExactError(t *testing.T, got error, want string) {
	t.Helper()
	if got == nil || got.Error() != want {
		t.Fatalf("error = %v, want %q", got, want)
	}
}

// TestReadPacketsOutputAndErrorPaths checks JSON serialization of a valid packet and diagnostic
// formatting for server comments and parse failures in normal mode. It repeats the input in errors-
// only mode, then injects marshal and parser failures to verify they become diagnostics without
// aborting the read loop.
func TestReadPacketsOutputAndErrorPaths(t *testing.T) {
	input := "# station notice\n\nN0CALL>APRS:>ready\ninvalid packet\n"
	var output, diagnostics bytes.Buffer
	if err := readPacketsWith(strings.NewReader(input), &output, &diagnostics, false, tnc2.ParseStrict, json.Marshal); err != nil {
		t.Fatal(err)
	}
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>ready")
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), string(wantJSON)+"\n"; got != want {
		t.Errorf("JSON output = %q, want %q", got, want)
	}
	_, parseErr := tnc2.ParseStrict("invalid packet")
	if got, want := diagnostics.String(), fmt.Sprintf("# station notice\nparse packet: %v: invalid packet\n", parseErr); got != want {
		t.Errorf("diagnostics = %q, want %q", got, want)
	}

	output.Reset()
	diagnostics.Reset()
	if err := readPacketsWith(strings.NewReader(input), &output, &diagnostics, true, tnc2.ParseStrict, json.Marshal); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "invalid packet\n"; got != want {
		t.Errorf("errors-only output = %q, want %q", got, want)
	}
	if diagnostics.Len() != 0 {
		t.Errorf("errors-only diagnostics = %q, want empty", diagnostics.String())
	}

	marshalErr := errors.New("marshal failed")
	diagnostics.Reset()
	if err := readPacketsWith(strings.NewReader("N0CALL>APRS:>ready\n"), io.Discard, &diagnostics, false,
		func(string) (packetmodel.Packet, error) { return packet, nil },
		func(any) ([]byte, error) { return nil, marshalErr },
	); err != nil {
		t.Fatal(err)
	}
	if got, want := diagnostics.String(), "encode parsed packet: marshal failed\n"; got != want {
		t.Errorf("marshal diagnostic = %q, want %q", got, want)
	}

	parseTestErr := errors.New("parse failed")
	var parseDiagnostics bytes.Buffer
	if err := readPacketsWith(strings.NewReader("bad\n"), io.Discard, &parseDiagnostics, false,
		func(string) (packetmodel.Packet, error) { return nil, parseTestErr }, json.Marshal,
	); err != nil {
		t.Fatal(err)
	}
	if got, want := parseDiagnostics.String(), "parse packet: parse failed: bad\n"; got != want {
		t.Errorf("parse diagnostic = %q, want %q", got, want)
	}
}

// TestReadPacketsWriterAndScannerErrors checks write errors while emitting errors-only lines and
// normal JSON output, including flush failures. It also sends a long invalid line through the
// errors-only path and injects a reader failure, verifying writer and scanner errors are returned
// to the caller.
func TestReadPacketsWriterAndScannerErrors(t *testing.T) {
	writeErr := errors.New("write failed")
	longInvalidLine := strings.Repeat("x", 8192) + "\n"
	if err := readPacketsWith(strings.NewReader(longInvalidLine), failingWriter{writeErr}, io.Discard, true,
		func(string) (packetmodel.Packet, error) { return nil, errors.New("invalid") }, json.Marshal,
	); err != nil {
		assertExactError(t, err, "write failed")
	} else {
		t.Error("errors-only writer failure was not returned")
	}
	if err := readPacketsWith(strings.NewReader("bad\n"), failingWriter{writeErr}, io.Discard, true,
		func(string) (packetmodel.Packet, error) { return nil, errors.New("invalid") }, json.Marshal,
	); err != nil {
		assertExactError(t, err, "write failed")
	} else {
		t.Error("errors-only flush failure was not returned")
	}

	packet, err := tnc2.ParseStrict("N0CALL>APRS:>ready")
	if err != nil {
		t.Fatal(err)
	}
	largeJSON := strings.Repeat("x", 8192)
	if err := readPacketsWith(strings.NewReader("line\n"), failingWriter{writeErr}, io.Discard, false,
		func(string) (packetmodel.Packet, error) { return packet, nil },
		func(any) ([]byte, error) { return []byte(largeJSON), nil },
	); err != nil {
		assertExactError(t, err, "write failed")
	} else {
		t.Error("JSON writer failure was not returned")
	}
	if err := readPacketsWith(strings.NewReader("line\n"), failingWriter{writeErr}, io.Discard, false,
		func(string) (packetmodel.Packet, error) { return packet, nil }, json.Marshal,
	); err != nil {
		assertExactError(t, err, "write failed")
	} else {
		t.Error("JSON flush failure was not returned")
	}

	readerErr := errors.New("read failed")
	if err := readPacketsWith(failingReader{readerErr}, io.Discard, io.Discard, false, tnc2.ParseStrict, json.Marshal); err != nil {
		assertExactError(t, err, "read failed")
		if !errors.Is(err, readerErr) {
			t.Errorf("scanner error does not wrap original error %v", readerErr)
		}
	} else {
		t.Error("scanner error was not returned")
	}
}

// TestRun checks help output and exit code, invalid-flag usage and exit code, a reader failure, and
// successful JSON output for a valid packet. It verifies diagnostics are written separately from
// packet output and that a successful run emits no diagnostics.
func TestRun(t *testing.T) {
	var output, diagnostics bytes.Buffer
	if code := run([]string{"-h"}, strings.NewReader(""), &output, &diagnostics); code != 0 {
		t.Errorf("run -h exit code = %d, want 0", code)
	}
	if !strings.Contains(diagnostics.String(), "Usage of aprs-parse:") || !strings.Contains(diagnostics.String(), "errors-only") {
		t.Errorf("run -h diagnostics = %q, want usage and errors-only flag", diagnostics.String())
	}
	output.Reset()
	diagnostics.Reset()
	if code := run([]string{"-unknown"}, strings.NewReader(""), &output, &diagnostics); code != 2 {
		t.Errorf("run invalid flag exit code = %d, want 2", code)
	}
	if !strings.Contains(diagnostics.String(), "flag provided but not defined: -unknown") || !strings.Contains(diagnostics.String(), "Usage of aprs-parse:") {
		t.Errorf("invalid flag diagnostics = %q", diagnostics.String())
	}
	output.Reset()
	diagnostics.Reset()
	if code := run(nil, failingReader{errors.New("read failed")}, &output, &diagnostics); code != 1 {
		t.Errorf("run read error exit code = %d, want 1", code)
	}
	if got, want := diagnostics.String(), "aprs: read failed\n"; got != want {
		t.Errorf("read error diagnostics = %q, want %q", got, want)
	}
	output.Reset()
	diagnostics.Reset()
	if code := run(nil, strings.NewReader("N0CALL>APRS:>ready\n"), &output, &diagnostics); code != 0 {
		t.Errorf("run success exit code = %d, want 0", code)
	}
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>ready")
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != string(want)+"\n" || diagnostics.Len() != 0 {
		t.Errorf("success output=%q diagnostics=%q, want JSON and no diagnostics", got, diagnostics.String())
	}

}

// Example_readPackets demonstrates passing one newline-delimited status packet to readPackets and
// checking its formatted output. The example prints whether the serialized result contains the
// status text, and its output assertion documents the expected true result.
func Example_readPackets() {
	var output bytes.Buffer
	_ = readPackets(strings.NewReader("N0CALL>APRS:>ready\n"), &output, false)
	fmt.Print(strings.Contains(output.String(), "ready"))
	// Output: true
}
