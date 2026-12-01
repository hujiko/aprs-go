package tnc2

import (
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func packetString(value packetmodel.Packet) string {
	line, _ := Marshal(value)
	return line
}

func assertExactError(t *testing.T, got error, want string) {
	t.Helper()
	if got == nil {
		t.Fatalf("error = nil, want %q", want)
	}
	if got.Error() != want {
		t.Fatalf("error = %q, want %q", got.Error(), want)
	}
}

func closedTCPAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

func assertDialRefused(t *testing.T, got error, address string) {
	t.Helper()
	if got == nil {
		t.Fatal("dial error = nil, want connection refusal")
	}
	var opErr *net.OpError
	if !errors.As(got, &opErr) || opErr.Op != "dial" || opErr.Net != "tcp" {
		t.Fatalf("dial error = %T %q, want *net.OpError for TCP dial", got, got)
	}
	want := fmt.Sprintf("aprs: connect to %s: dial tcp %s: connect: connection refused", address, address)
	if got.Error() != want {
		t.Errorf("dial error = %q, want %q", got.Error(), want)
	}
	if !errors.Is(got, syscall.ECONNREFUSED) {
		t.Errorf("dial error = %v, want syscall.ECONNREFUSED", got)
	}
}
