package aprsis

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hujiko/aprs-go/tnc2"
)

type senderTestPacket struct {
	common *GenericPacket
	text   string
}

func (p senderTestPacket) TNC2InformationField() (string, error) { return p.text, nil }
func (p senderTestPacket) PacketType() string                    { return "test" }
func (p senderTestPacket) HeaderMetadata() *Header {
	if p.common == nil {
		return nil
	}
	return &Header{Source: p.common.Source, Destination: p.common.Destination, Path: p.common.Path, QConstruct: p.common.QConstruct}
}
func (p senderTestPacket) Recipients() []string {
	if p.common == nil {
		return nil
	}
	return p.common.Recipients()
}

type senderTestConn struct {
	net.Conn
	writes   bytes.Buffer
	writeErr error
	closeErr error
	closed   bool
}

func (c *senderTestConn) Write(data []byte) (int, error) {
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	return c.writes.Write(data)
}

func (c *senderTestConn) Close() error {
	c.closed = true
	return c.closeErr
}

type senderTestDialer struct {
	conn net.Conn
	err  error
}

func (d senderTestDialer) DialContext(context.Context, string, string) (net.Conn, error) {
	return d.conn, d.err
}

type senderReadErrorConn struct {
	net.Conn
	err error
}

func (c senderReadErrorConn) Read([]byte) (int, error) { return 0, c.err }

type senderDeadlineErrorConn struct {
	net.Conn
	err error
}

func (c senderDeadlineErrorConn) SetReadDeadline(time.Time) error { return c.err }

// TestNormalizeSenderConfigRequiresValidSoftware checks missing callsign/software errors, line-
// break rejection in both fields, trimming of surrounding whitespace, and defaulting of a blank
// server. It verifies the normalized result contains only the cleaned values and the configured
// default server.
func TestNormalizeSenderConfigRequiresValidSoftware(t *testing.T) {
	_, err := normalizeSenderConfig(SenderConfig{Software: "test 1.0"})
	assertExactError(t, err, "aprs: sending requires a callsign")
	_, err = normalizeSenderConfig(SenderConfig{Callsign: "N0CALL"})
	assertExactError(t, err, "aprs: Software must contain a name and version separated by a space")
	_, err = normalizeSenderConfig(SenderConfig{Callsign: "N0CALL", Software: "test 1.0\nuser X"})
	assertExactError(t, err, "aprs: Software must not contain line breaks")
	_, err = normalizeSenderConfig(SenderConfig{Callsign: "N0\nCALL", Software: "test 1.0"})
	assertExactError(t, err, "aprs: login fields must not contain line breaks")
	config, err := normalizeSenderConfig(SenderConfig{Callsign: " N0CALL ", Software: " test 1.0 ", Server: " "})
	if err != nil {
		t.Fatal(err)
	}
	if config.Callsign != "N0CALL" || config.Software != "test 1.0" || config.Server != defaultAPRSISServer {
		t.Fatalf("normalized sender config = %+v", config)
	}
}

// TestAwaitVerifiedLoginResponses checks that the expected callsign's verified logresp is accepted
// even after a packet and notice. It exercises unverified, wrong-callsign, malformed, denied, and
// explicit rejection responses, plus connection EOF, scanner read failure, and read-deadline setup
// failure.
func TestAwaitVerifiedLoginResponses(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"verified after notices and packets", "packet before response\r\n# server notice\r\n# logresp N0CALL verified, server TEST\r\n", ""},
		{"unverified", "# logresp N0CALL unverified, server TEST\r\n", "aprs: APRS-IS login must be verified to send packets: logresp N0CALL unverified, server TEST"},
		{"wrong callsign", "# logresp OTHER verified, server TEST\r\n", "aprs: APRS-IS login must be verified to send packets: logresp OTHER verified, server TEST"},
		{"malformed logresp", "# logresp N0CALL\r\n", "aprs: malformed APRS-IS login response: # logresp N0CALL"},
		{"rejected status", "# logresp N0CALL denied, server TEST\r\n", "aprs: APRS-IS login must be verified to send packets: logresp N0CALL denied, server TEST"},
		{"rejection comment", "# Invalid login: bad software\r\n", "aprs: APRS-IS rejected login: Invalid login: bad software"},
		{"eof", "", "aprs: APRS-IS closed connection before sending a login response"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn, peer := net.Pipe()
			if tc.input != "" {
				go func() {
					_, _ = io.WriteString(peer, tc.input)
					_ = peer.Close()
				}()
			} else {
				go func() {
					time.Sleep(10 * time.Millisecond)
					_ = peer.Close()
				}()
			}
			err := awaitVerifiedLogin(conn, "N0CALL")
			_ = conn.Close()
			if tc.want == "" {
				if err != nil {
					t.Fatalf("awaitVerifiedLogin() = %v", err)
				}
			} else {
				assertExactError(t, err, tc.want)
			}
		})
	}

	conn, peer := net.Pipe()
	readErr := errors.New("synthetic sender read failure")
	err := awaitVerifiedLogin(senderReadErrorConn{Conn: conn, err: readErr}, "N0CALL")
	assertExactError(t, err, "aprs: wait for APRS-IS login response: synthetic sender read failure")
	if !errors.Is(err, readErr) {
		t.Errorf("scanner error does not wrap original error %v", readErr)
	}
	_ = conn.Close()
	_ = peer.Close()

	conn, peer = net.Pipe()
	deadlineErr := errors.New("synthetic deadline failure")
	err = awaitVerifiedLogin(senderDeadlineErrorConn{Conn: conn, err: deadlineErr}, "N0CALL")
	assertExactError(t, err, "aprs: set login response deadline: synthetic deadline failure")
	if !errors.Is(err, deadlineErr) {
		t.Errorf("deadline error does not wrap original error %v", deadlineErr)
	}
	_ = conn.Close()
	_ = peer.Close()
}

// TestConnectSenderAndSendPacket runs a local APRS-IS server that reads the login, returns a
// verified response, reads one status packet, and waits for EOF. It checks the exact login/passcode
// and packet line, CRLF framing, server-observed closure, and success of repeated Close calls.
func TestConnectSenderAndSendPacket(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	loginLine := make(chan string, 1)
	comments := make(chan string, 2)
	packetLine := make(chan string, 1)
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		line, err := reader.ReadString('\n')
		if err != nil {
			serverErr <- err
			return
		}
		loginLine <- strings.TrimSuffix(line, "\r\n")
		if _, err := io.WriteString(conn, "# server notice\r\n# logresp N0CALL verified, server TEST\r\n"); err != nil {
			serverErr <- err
			return
		}
		line, err = reader.ReadString('\n')
		if err != nil {
			serverErr <- err
			return
		}
		packetLine <- strings.TrimSuffix(line, "\r\n")
		_, err = reader.ReadString('\n')
		if err != io.EOF {
			serverErr <- fmt.Errorf("read after Close() = %v, want EOF", err)
			return
		}
		serverErr <- nil
	}()

	sender, err := ConnectSender(nil, SenderConfig{
		Server:   listener.Addr().String(),
		Callsign: "N0CALL",
		Software: "test 1.0",
		OnComment: func(line string) {
			comments <- line
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# server notice", "# logresp N0CALL verified, server TEST"} {
		if got := <-comments; got != want {
			t.Errorf("OnComment() = %q, want %q", got, want)
		}
	}
	if got, want := <-loginLine, "user N0CALL pass 13023 vers test 1.0"; got != want {
		t.Errorf("login = %q, want %q", got, want)
	}
	packet := &StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Status: "online"}
	if err := sender.SendPacket(packet); err != nil {
		t.Fatal(err)
	}
	wantPacketLine, err := tnc2.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := <-packetLine, wantPacketLine; got != want {
		t.Errorf("sent packet = %q, want %q", got, want)
	}
	if err := sender.Close(); err != nil {
		t.Errorf("Close() = %v", err)
	}
	if err := sender.Close(); err != nil {
		t.Errorf("second Close() = %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

// TestConnectSenderClosesOnContextCancellation completes a local sender login with OnComment
// omitted, cancels the caller's context, and waits for the server to observe the connection ending.
// This also verifies a nil comment callback is accepted after successful login.
func TestConnectSenderClosesOnContextCancellation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverClosed := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverClosed <- err
			return
		}
		defer conn.Close()
		if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
			serverClosed <- err
			return
		}
		if _, err := io.WriteString(conn, "# logresp N0CALL verified, server TEST\r\n"); err != nil {
			serverClosed <- err
			return
		}
		_, err = conn.Read(make([]byte, 1))
		serverClosed <- err
	}()
	ctx, cancel := context.WithCancel(context.Background())
	sender, err := ConnectSender(ctx, SenderConfig{Server: listener.Addr().String(), Callsign: "N0CALL", Software: "test 1.0"})
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-serverClosed:
		if err != io.EOF {
			t.Errorf("server read after context cancellation = %v (%T), want io.EOF", err, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not observe context cancellation")
	}
	_ = sender.Close()
}

// TestConnectSenderRejectsConfigurationAndLogin checks immediate failure for empty configuration
// and an invalid address, then uses a local server that replies `unverified`. The final case must
// return a verification error instead of exposing a usable Sender.
func TestConnectSenderRejectsConfigurationAndLogin(t *testing.T) {
	_, err := ConnectSender(context.Background(), SenderConfig{})
	assertExactError(t, err, "aprs: sending requires a callsign")
	address := closedTCPAddress(t)
	_, err = ConnectSender(context.Background(), SenderConfig{Callsign: "N0CALL", Software: "test 1.0", Server: address})
	assertDialRefused(t, err, address)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	comments := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = bufio.NewReader(conn).ReadString('\n')
		_, _ = io.WriteString(conn, "# logresp N0CALL unverified, server TEST\r\n")
	}()
	if _, err := ConnectSender(context.Background(), SenderConfig{
		Server:   listener.Addr().String(),
		Callsign: "N0CALL",
		Software: "test 1.0",
		OnComment: func(line string) {
			comments <- line
		},
	}); err != nil {
		assertExactError(t, err, "aprs: APRS-IS login must be verified to send packets: logresp N0CALL unverified, server TEST")
	} else {
		t.Error("ConnectSender(unverified login) succeeded")
	}
	if got, want := <-comments, "# logresp N0CALL unverified, server TEST"; got != want {
		t.Errorf("OnComment() on rejected login = %q, want %q", got, want)
	}
}

// TestConnectSenderClosesConnWhenLoginWriteFails injects a connection whose Write returns a
// synthetic failure during login. It checks the error retains login context and that the connection
// returned by the test dialer is closed on the failure path.
func TestConnectSenderClosesConnWhenLoginWriteFails(t *testing.T) {
	writeErr := errors.New("synthetic login write failure")
	conn := &senderTestConn{writeErr: writeErr}
	_, err := connectSender(context.Background(), SenderConfig{Callsign: "N0CALL", Software: "test 1.0"}, senderTestDialer{conn: conn})
	assertExactError(t, err, "aprs: send APRS-IS login: synthetic login write failure")
	if !errors.Is(err, writeErr) {
		t.Errorf("connectSender() error does not wrap original error %v", writeErr)
	}
	if !conn.closed {
		t.Error("connection was not closed after login write failure")
	}
}

// TestSenderSendPacketValidationAndCloseEdges checks nil receiver and nil packet handling,
// rejection of embedded line breaks, invalid TNC2 text, and packets over the length limit. It also
// checks a valid packet is written with CRLF, write and Close errors propagate, and Close is safe
// for nil or connectionless senders.
func TestSenderSendPacketValidationAndCloseEdges(t *testing.T) {
	var nilSender *Sender
	assertExactError(t, nilSender.SendPacket(nil), "aprs: nil sender")
	if err := nilSender.Close(); err != nil {
		t.Errorf("nil sender Close() = %v", err)
	}
	if err := (&Sender{}).Close(); err != nil {
		t.Errorf("sender without conn Close() = %v", err)
	}

	conn := &senderTestConn{}
	sender := &Sender{conn: conn}
	assertExactError(t, sender.SendPacket(nil), "aprs: cannot send a nil packet")
	assertExactError(t, sender.SendPacket(senderTestPacket{common: &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}}, text: "bad\r\nline"}), "aprs: packet line must not contain line breaks")
	parsePacketErr := sender.SendPacket(senderTestPacket{text: "not a packet"})
	assertExactError(t, parsePacketErr, "aprs: invalid packet: aprs: packet has no header metadata")
	tooLong := &GenericPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: DTIStatus}, UnparsedInfo: strings.Repeat("x", 512)}
	assertExactError(t, sender.SendPacket(tooLong), "aprs: packet line exceeds 512 bytes")
	valid, err := ParseStrict("N0CALL>APRS:>ok")
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.SendPacket(valid); err != nil {
		t.Fatalf("SendPacket(valid) = %v", err)
	}
	validLine, err := tnc2.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := conn.writes.String(), validLine+"\r\n"; got != want {
		t.Errorf("written packet = %q, want %q", got, want)
	}

	writeErr := errors.New("synthetic write failure")
	writeResult := (&Sender{conn: &senderTestConn{writeErr: writeErr}}).SendPacket(valid)
	assertExactError(t, writeResult, "aprs: send packet: synthetic write failure")
	if !errors.Is(writeResult, writeErr) {
		t.Errorf("send error does not wrap original error %v", writeErr)
	}
	closeErr := errors.New("synthetic close failure")
	if err := (&Sender{conn: &senderTestConn{closeErr: closeErr}, done: make(chan struct{})}).Close(); err != closeErr {
		t.Errorf("Close() error = %v (%T), want original error %v (%T)", err, err, closeErr, closeErr)
	}
}

// TestWriteSenderLoginWriteFailure closes the receiving end of a net.Pipe before writing the login
// line. It verifies the low-level write failure is surfaced with APRS-IS login context rather than
// silently treated as success.
func TestWriteSenderLoginWriteFailure(t *testing.T) {
	conn, peer := net.Pipe()
	_ = peer.Close()
	err := writeSenderLogin(conn, SenderConfig{Callsign: "N0CALL", Software: "test 1.0"})
	_ = conn.Close()
	assertExactError(t, err, "aprs: send APRS-IS login: io: read/write on closed pipe")
}
