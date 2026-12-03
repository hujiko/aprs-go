package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hujiko/aprs-go/tnc2"
)

type packetEvent struct {
	raw    string
	result tnc2.ParseResult
	err    error
}

type fakePacketStream struct {
	events []packetEvent
	index  int
}

func (stream *fakePacketStream) NextWithRaw() (string, tnc2.ParseResult, error) {
	if stream.index >= len(stream.events) {
		return "", tnc2.ParseResult{}, io.EOF
	}
	event := stream.events[stream.index]
	stream.index++
	return event.raw, event.result, event.err
}

func TestCaptureRecordsStrictRejectionsAndParseErrors(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()

		if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
			serverErr <- err
			return
		}
		_, err = io.WriteString(conn,
			"# logresp N0CALL unverified, server TEST\r\n"+
				"N0CALL>APRS:>strictly accepted\r\n"+
				"N0CALL>APRS:@185501z4903.50N/07201.75W>legacy timestamp\r\n"+
				"N0CALL>APRS:\r\n"+
				"not a TNC2 packet\r\n")
		serverErr <- err
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output := filepath.Join(t.TempDir(), "rejected.txt")
	if err := capture(ctx, listener.Addr().String(), output); err != nil {
		t.Fatalf("capture: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("test server: %v", err)
	}

	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	want := "N0CALL>APRS:\nnot a TNC2 packet\n"
	if string(data) != want {
		t.Fatalf("logged packets = %q, want %q", data, want)
	}
}

func TestCaptureReturnsCleanlyAtEOF(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
			serverErr <- err
			return
		}
		_, err = io.WriteString(conn, "# logresp N0CALL unverified, server TEST\r\n")
		serverErr <- err
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err = capture(ctx, listener.Addr().String(), filepath.Join(t.TempDir(), "rejected.txt"))
	if err != nil {
		t.Fatalf("capture at EOF: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("test server: %v", err)
	}
}

func TestCaptureReportsOutputOpenFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
			serverErr <- err
			return
		}
		if _, err := io.WriteString(conn, "# logresp N0CALL unverified, server TEST\r\n"); err != nil {
			serverErr <- err
			return
		}
		_, err = io.Copy(io.Discard, conn)
		serverErr <- err
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output := filepath.Join(t.TempDir(), "missing", "out")
	err = capture(ctx, listener.Addr().String(), output)
	if err == nil || !strings.Contains(err.Error(), "open output file") {
		t.Fatalf("capture() error = %v, want output open error", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("test server: %v", err)
	}
}

func TestCaptureReturnsConnectFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := capture(ctx, "invalid-address", filepath.Join(t.TempDir(), "rejected.txt"))
	if err == nil || !strings.Contains(err.Error(), "connect to invalid-address") {
		t.Fatalf("capture() error = %v, want APRS-IS connection error", err)
	}
}

func TestRecordPacketsHandlesEmptyReadResults(t *testing.T) {
	t.Run("skips empty result without error", func(t *testing.T) {
		output := filepath.Join(t.TempDir(), "rejected.txt")
		stream := &fakePacketStream{events: []packetEvent{
			{},
			{raw: "N0CALL>APRS:"},
		}}
		if err := recordPackets(context.Background(), stream, output); err != nil {
			t.Fatalf("recordPackets: %v", err)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := string(data), "N0CALL>APRS:\n"; got != want {
			t.Errorf("logged data = %q, want %q", got, want)
		}
	})

	t.Run("returns read error without raw packet", func(t *testing.T) {
		readErr := errors.New("synthetic read failure")
		stream := &fakePacketStream{events: []packetEvent{{err: readErr}}}
		err := recordPackets(context.Background(), stream, filepath.Join(t.TempDir(), "rejected.txt"))
		if !errors.Is(err, readErr) {
			t.Fatalf("recordPackets() error = %v, want %v", err, readErr)
		}
	})

	t.Run("flushes cleanly after cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		stream := &fakePacketStream{events: []packetEvent{{err: context.Canceled}}}
		if err := recordPackets(ctx, stream, filepath.Join(t.TempDir(), "rejected.txt")); err != nil {
			t.Fatalf("recordPackets() after cancellation = %v, want nil", err)
		}
	})
}

func TestIsDocumentedStrictRejection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result tnc2.ParseResult
		want   bool
	}{
		{
			name: "legacy position timestamp",
			result: tnc2.ParseResult{
				Status:   tnc2.DecodePartial,
				Warnings: []string{"nonstandard position timestamp \"185501z\" was interpreted as HHMMSS"},
			},
			want: true,
		},
		{
			name: "zero-day object timestamp",
			result: tnc2.ParseResult{
				Status:   tnc2.DecodePartial,
				Warnings: []string{`object timestamp "000000z" has invalid day 00`},
			},
			want: true,
		},
		{
			name:   "different partial warning",
			result: tnc2.ParseResult{Status: tnc2.DecodePartial, Warnings: []string{"other warning"}},
		},
		{
			name: "typed result with matching warning",
			result: tnc2.ParseResult{
				Status:   tnc2.DecodeTyped,
				Warnings: []string{`object timestamp "000000z" has invalid day 00`},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isDocumentedStrictRejection(tc.result); got != tc.want {
				t.Errorf("isDocumentedStrictRejection() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestEnvOr(t *testing.T) {
	t.Setenv("APRS_AUDIT_TEST_VALUE", "configured")
	if got := envOr("APRS_AUDIT_TEST_VALUE", "fallback"); got != "configured" {
		t.Errorf("envOr() = %q, want configured value", got)
	}
	t.Setenv("APRS_AUDIT_TEST_VALUE", "")
	if got := envOr("APRS_AUDIT_TEST_VALUE", "fallback"); got != "fallback" {
		t.Errorf("envOr() = %q, want fallback", got)
	}
}
