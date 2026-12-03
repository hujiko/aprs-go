package aprsis

import (
	"bufio"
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

type nilCommonPacket struct{}

// PacketType returns the test packet type identifier.
func (nilCommonPacket) PacketType() string { return "" }

// Common returns the common packet fields used by stream tests.
func (nilCommonPacket) HeaderMetadata() *Header { return nil }
func (nilCommonPacket) Recipients() []string    { return nil }

// TestPacketFilterMatchesFieldsAndRecipients checks that an empty filter accepts an ordinary
// position while nil packets and packets with nil common fields are rejected. It then verifies
// type/source/destination matching is case-insensitive, that every configured criterion must match,
// and that recipient matching works for messages and all telemetry definition packet types.
func TestPacketFilterMatchesFieldsAndRecipients(t *testing.T) {
	position, err := ParseStrict("N0CALL>APRS:!4903.50N/07201.75W>")
	if err != nil {
		t.Fatal(err)
	}
	if !(PacketFilter{}).Match(position) {
		t.Fatal("empty filter rejected a packet")
	}
	var typedNil *StatusPacket
	if (PacketFilter{}).Match(nil) || (PacketFilter{}).Match(nilCommonPacket{}) || (PacketFilter{}).Match(typedNil) {
		t.Fatal("filter matched a nil packet or packet with nil common fields")
	}
	if !(PacketFilter{Types: []DataTypeID{DTIPosition}, From: []string{" n0call "}, To: []string{" aprs "}}).Match(position) {
		t.Fatal("filter failed to match type, source, and destination case-insensitively")
	}
	if (PacketFilter{Types: []DataTypeID{DTIMessage}}).Match(position) ||
		(PacketFilter{From: []string{"OTHER"}}).Match(position) ||
		(PacketFilter{To: []string{"OTHER"}}).Match(position) {
		t.Fatal("filter accepted a packet that did not satisfy all populated fields")
	}

	cases := []struct {
		line      string
		recipient string
	}{
		{"N0CALL>APRS::N1CALL   :hello", "n1call"},
		{"N0CALL>APRS::N1CALL   :PARM.Battery", "N1CALL"},
		{"N0CALL>APRS::N1CALL   :UNIT.volts", "N1CALL"},
		{"N0CALL>APRS::N1CALL   :EQNS.0,1,0", "N1CALL"},
		{"N0CALL>APRS::N1CALL   :BITS.10101010", "N1CALL"},
	}
	for _, tc := range cases {
		packet, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		if !(PacketFilter{To: []string{tc.recipient}}).Match(packet) {
			t.Errorf("filter did not match recipient %q in %T", tc.recipient, packet)
		}
	}
}

// TestStreamNextSkipsNoticesAndFilteredPackets feeds a server notice, blank line, nonmatching
// status, and matching status through a stream with a source/type filter. It checks the notice
// callback, returned status contents, and EOF after the input is exhausted.
func TestStreamNextSkipsNoticesAndFilteredPackets(t *testing.T) {
	input := "# server notice\r\n\r\n" +
		"K1OTHER>APRS:>ignored\r\n" +
		"N0CALL>APRS:>status\r\n"
	stream, peer := streamForReader(strings.NewReader(input), PacketFilter{Types: []DataTypeID{DTIStatus}, From: []string{"N0CALL"}})
	defer peer.Close()
	comments := make([]string, 0, 1)
	stream.onComment = func(line string) { comments = append(comments, line) }
	result, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}
	packet := result.Packet
	status, ok := packet.(*StatusPacket)
	if !ok || status.Status != "status" {
		t.Fatalf("Next() = %#v, want matching status packet", packet)
	}
	if _, err := stream.Next(); err != io.EOF {
		t.Errorf("Next() after input = %v (%T), want io.EOF", err, err)
	}
	if len(comments) != 1 || comments[0] != "# server notice" {
		t.Errorf("comments = %v, want server notice", comments)
	}
}

// TestStreamNextReturnsParseAndReadErrors gives Next one malformed packet line and one reader that
// fails immediately. It verifies both errors are returned with the corresponding parse/read context
// rather than being mistaken for EOF or a packet.
func TestStreamNextReturnsParseAndReadErrors(t *testing.T) {
	stream, peer := streamForReader(strings.NewReader("invalid packet\n"), PacketFilter{})
	if _, err := stream.Next(); err != nil {
		assertExactError(t, err, "aprs: parse stream packet: aprs: malformed packet header or missing information field")
	} else {
		t.Error("Next() on malformed input succeeded")
	}
	peer.Close()

	stream, peer = streamForReader(failingReader{}, PacketFilter{})
	if _, err := stream.Next(); err != nil {
		assertExactError(t, err, "aprs: read stream: synthetic read failure")
	} else {
		t.Error("Next() on failing reader succeeded")
	}
	peer.Close()
}

func TestStreamPreservesUnknownAndPartiallyDecodedPackets(t *testing.T) {
	input := "N0CALL>BEACON:opaque beacon payload\r\nN1CALL>APRS:~unknown payload\r\n"
	stream, peer := streamForReader(strings.NewReader(input), PacketFilter{})
	defer peer.Close()

	for _, want := range []struct {
		line        string
		destination string
		dti         string
	}{
		{"N0CALL>BEACON:opaque beacon payload", "BEACON", "o"},
		{"N1CALL>APRS:~unknown payload", "APRS", "~"},
	} {
		line, result, err := stream.NextWithRaw()
		if err != nil {
			t.Fatalf("NextWithRaw() for %q: %v", want.line, err)
		}
		if line != want.line {
			t.Fatalf("NextWithRaw() line = %q, want %q", line, want.line)
		}
		if got := result.Packet.HeaderMetadata().Destination; got != want.destination {
			t.Errorf("packet destination = %q, want %q", got, want.destination)
		}
		if got := result.Packet.PacketType(); got != want.dti {
			t.Errorf("packet DTI = %q, want %q", got, want.dti)
		}
	}
}

func TestStreamPreservesTrailingPacketWhitespace(t *testing.T) {
	want := "N0CALL>APRS:~opaque payload "
	stream, peer := streamForReader(strings.NewReader(want+"\r\n"), PacketFilter{})
	defer peer.Close()

	line, result, err := stream.NextWithRaw()
	if err != nil {
		t.Fatal(err)
	}
	if line != want {
		t.Fatalf("NextWithRaw() line = %q, want %q", line, want)
	}
	status, ok := result.Packet.(*StatusPacket)
	if !ok || !status.OpaqueFallback {
		t.Fatalf("packet = %#v, want opaque StatusPacket", result.Packet)
	}
	if got := status.Status; got != "~opaque payload " {
		t.Errorf("opaque status = %q, want trailing space preserved", got)
	}
	got, err := tnc2.Marshal(result.Packet)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Marshal(packet) = %q, want %q", got, want)
	}
}

// TestStreamNextReturnsContextErrorAndHandlesNil checks that calling Next on a nil Stream reports
// an error and Close on a nil Stream is safe. For a live stream it cancels the context before
// reading and requires Next to return context.Canceled.
func TestStreamNextReturnsContextErrorAndHandlesNil(t *testing.T) {
	var nilStream *Stream
	_, err := nilStream.Next()
	assertExactError(t, err, "aprs: nil stream")
	if err := nilStream.Close(); err != nil {
		t.Errorf("nil Stream.Close() = %v", err)
	}

	stream, peer := streamForReader(strings.NewReader(""), PacketFilter{})
	stream.cancel()
	if _, err := stream.Next(); err != context.Canceled {
		t.Errorf("Next() after cancellation = %v, want context.Canceled", err)
	}
	peer.Close()
}

// TestConnectUsesDefaultsAndReadsPackets starts a local APRS-IS listener that records the login,
// sends a notice, a status packet, and an unverified log response. It checks default
// callsign/passcode values, delivery of both comments and the packet, and that repeated Close calls
// succeed.
func TestConnectUsesDefaultsAndReadsPackets(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	login := make(chan string, 1)
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		line, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			serverErr <- err
			return
		}
		login <- strings.TrimSuffix(line, "\r\n")
		_, err = io.WriteString(conn, "# test server\r\nN0CALL>APRS:>online\r\n# logresp N0CALL unverified, server TEST\r\n")
		serverErr <- err
	}()

	comments := make(chan string, 2)
	stream, err := Connect(nil, StreamConfig{
		Server: listener.Addr().String(), Software: "test 1.0",
		OnComment: func(line string) { comments <- line },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if got, want := <-login, "user N0CALL pass -1 vers test 1.0"; got != want {
		t.Errorf("login = %q, want %q", got, want)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
	if got := <-comments; got != "# test server" {
		t.Errorf("first login comment = %q", got)
	}
	if got := <-comments; got != "# logresp N0CALL unverified, server TEST" {
		t.Errorf("login response comment = %q", got)
	}
	result, err := stream.Next()
	if err != nil {
		t.Fatal(err)
	}
	if status, ok := result.Packet.(*StatusPacket); !ok || status.Status != "online" {
		t.Fatalf("stream packet = %#v", result.Packet)
	}
	if err := stream.Close(); err != nil {
		t.Errorf("Close() = %v", err)
	}
	if err := stream.Close(); err != nil {
		t.Errorf("second Close() = %v", err)
	}
}

// TestConnectRejectsInvalidConfigurationAndDialFailure checks that newlines in either the callsign
// or software name are rejected before use. It also supplies a malformed server address and
// verifies Connect returns a contextual dialing error.
func TestConnectRejectsInvalidConfigurationAndDialFailure(t *testing.T) {
	for _, tc := range []struct {
		config StreamConfig
		want   string
	}{
		{StreamConfig{Server: "127.0.0.1:1", Callsign: "N0CALL\nBAD", Software: "test 1.0"}, "aprs: login fields must not contain line breaks"},
		{StreamConfig{Server: "127.0.0.1:1", Software: "aprs-go\n1"}, "aprs: Software must not contain line breaks"},
	} {
		_, err := Connect(context.Background(), tc.config)
		assertExactError(t, err, tc.want)
	}
	address := closedTCPAddress(t)
	_, err := Connect(context.Background(), StreamConfig{Server: address, Software: "test 1.0"})
	assertDialRefused(t, err, address)
}

// TestConnectTrimsConfiguredLoginFields runs Connect against a local listener using whitespace-
// padded callsign and software values. The observed login line must contain the trimmed values and
// the correct passcode for the callsign including its SSID.
func TestConnectTrimsConfiguredLoginFields(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	login := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			login <- fmt.Sprintf("accept error: %v", err)
			return
		}
		defer conn.Close()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		login <- strings.TrimSuffix(line, "\r\n")
		_, _ = io.WriteString(conn, "# logresp N0CALL-1 verified, server TEST\r\n")
	}()
	stream, err := Connect(context.Background(), StreamConfig{
		Server: listener.Addr().String(), Callsign: " N0CALL-1 ", Software: " client 1 ",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if got, want := <-login, "user N0CALL-1 pass 13023 vers client 1"; got != want {
		t.Errorf("login = %q, want %q", got, want)
	}
}

// TestConnectClosesOnRejectedLogin has a local server return an explicit invalid-login notice after
// reading the login line. It checks Connect reports a rejected-login error and that the server
// observes the client connection closing promptly.
func TestConnectClosesOnRejectedLogin(t *testing.T) {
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
		if _, err := io.WriteString(conn, "# Invalid login: bad software\r\n"); err != nil {
			serverClosed <- err
			return
		}
		_, err = conn.Read(make([]byte, 1))
		serverClosed <- err
	}()
	if _, err := Connect(context.Background(), StreamConfig{Server: listener.Addr().String(), Software: "test 1.0"}); err != nil {
		assertExactError(t, err, "aprs: APRS-IS rejected login: Invalid login: bad software")
	} else {
		t.Error("Connect(rejected login) succeeded")
	}
	select {
	case err := <-serverClosed:
		if err != io.EOF {
			t.Errorf("server read after rejected login = %v (%T), want io.EOF", err, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not observe close after rejected login")
	}
}

// TestNormalizeStreamConfigDefaultsAndRejectsInvalidSoftware checks default server, callsign, and
// read-only passcode values when only software is configured. It also rejects callsign line breaks
// and missing, incomplete, extra-field, non-ASCII, or filter-bearing software strings.
func TestNormalizeStreamConfigDefaultsAndRejectsInvalidSoftware(t *testing.T) {
	config, err := normalizeStreamConfig(StreamConfig{Software: "github.com/hujiko/aprs-go 1.0"})
	if err != nil {
		t.Fatal(err)
	}
	if config.Server != defaultAPRSISServer || config.Callsign != "N0CALL" || config.passcode != "-1" || config.Software != "github.com/hujiko/aprs-go 1.0" {
		t.Errorf("default normalized config = %+v", config)
	}
	_, err = normalizeStreamConfig(StreamConfig{Callsign: "N0CALL\nBAD", Software: "test 1.0"})
	assertExactError(t, err, "aprs: login fields must not contain line breaks")
	for _, tc := range []struct{ software, want string }{
		{"", "aprs: Software must contain a name and version separated by a space"},
		{"client", "aprs: Software must contain a name and version separated by a space"},
		{"client 1.0 extra", "aprs: Software must contain a name and version separated by a space"},
		{"client flt\u00e9", "aprs: Software name and version must use printable ASCII without spaces"},
		{"client filter", "aprs: Software version cannot be filter"},
	} {
		_, err := normalizeSoftware(tc.software)
		assertExactError(t, err, tc.want)
	}
}

// TestWriteStreamLoginClosesConnectionOnWriteFailure closes the peer side of a pipe before stream
// initialization attempts to write its login. It checks initialization returns a contextual error,
// produces no Stream, and leaves the client connection closed.
func TestWriteStreamLoginClosesConnectionOnWriteFailure(t *testing.T) {
	conn, peer := net.Pipe()
	peer.Close()
	stream, err := newStreamFromConn(context.Background(), conn, StreamConfig{Callsign: "N0CALL", Software: "test"})
	assertExactError(t, err, "aprs: send APRS-IS login: io: read/write on closed pipe")
	if stream != nil {
		t.Errorf("newStreamFromConn() stream = %#v on login failure", stream)
	}
	if _, writeErr := conn.Write([]byte("after failure")); writeErr == nil {
		t.Error("connection remained open after login write failure")
	}
}

// TestWriteStreamLoginUsesReadOnlyFallback writes a login using only a software name and reads it
// from the other end of a pipe. It checks the exact line uses the default N0CALL callsign, read-
// only passcode `-1`, and configured software string.
func TestWriteStreamLoginUsesReadOnlyFallback(t *testing.T) {
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	gotLine := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(peer).ReadString('\n')
		gotLine <- strings.TrimSuffix(line, "\r\n")
	}()
	if err := writeStreamLogin(conn, StreamConfig{Software: "test 1.0"}); err != nil {
		t.Fatal(err)
	}
	if got, want := <-gotLine, "user N0CALL pass -1 vers test 1.0"; got != want {
		t.Errorf("login = %q, want %q", got, want)
	}
}

type streamDeadlineErrorConn struct {
	net.Conn
	err error
}

func (conn streamDeadlineErrorConn) SetReadDeadline(time.Time) error { return conn.err }

// TestAwaitLoginResponseHandlesResponsesAndReadErrors checks that blank lines are skipped, comments
// are delivered to the callback, and a packet received before the login response is queued for
// later Next calls. Separate cases cover malformed/rejected responses, server login rejection, EOF,
// scanner failure, deadline setup failure, and an already-canceled context.
func TestAwaitLoginResponseHandlesResponsesAndReadErrors(t *testing.T) {
	newStream := func(reader io.Reader, ctx context.Context, conn net.Conn, onComment func(string)) *Stream {
		return &Stream{conn: conn, scan: bufio.NewScanner(reader), ctx: ctx, onComment: onComment}
	}
	ctx := context.Background()
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	comments := make([]string, 0, 1)
	stream := newStream(strings.NewReader("\r\nN0CALL>APRS:>early\r\n# notice\r\n# logresp N0CALL unverified, server TEST\r\n"), ctx, conn, func(line string) {
		comments = append(comments, line)
	})
	if err := stream.awaitLoginResponse(time.Second); err != nil {
		t.Fatalf("awaitLoginResponse(valid): %v", err)
	}
	if len(stream.pending) != 1 || stream.pending[0] != "N0CALL>APRS:>early" || len(comments) != 2 {
		t.Errorf("pending/comments = %v / %v", stream.pending, comments)
	}

	cases := []struct{ input, want string }{
		{"# logresp N0CALL\r\n", "aprs: malformed APRS-IS login response: # logresp N0CALL"},
		{"# logresp N0CALL rejected, server TEST\r\n", "aprs: APRS-IS rejected login: logresp N0CALL rejected, server TEST"},
		{"# Invalid login: bad software\r\n", "aprs: APRS-IS rejected login: Invalid login: bad software"},
		{"", "aprs: APRS-IS closed connection before sending a login response"},
	}
	for _, tc := range cases {
		t.Run(tc.want+tc.input, func(t *testing.T) {
			readConn, readPeer := net.Pipe()
			defer readConn.Close()
			defer readPeer.Close()
			stream := newStream(strings.NewReader(tc.input), ctx, readConn, nil)
			err := stream.awaitLoginResponse(time.Second)
			assertExactError(t, err, tc.want)
		})
	}

	readConn, readPeer := net.Pipe()
	stream = newStream(failingReader{}, ctx, readConn, nil)
	err := stream.awaitLoginResponse(time.Second)
	assertExactError(t, err, "aprs: wait for APRS-IS login response: synthetic read failure")
	_ = readConn.Close()
	_ = readPeer.Close()

	readConn, readPeer = net.Pipe()
	deadlineErr := errors.New("synthetic read deadline error")
	stream = newStream(strings.NewReader(""), ctx, streamDeadlineErrorConn{Conn: readConn, err: deadlineErr}, nil)
	err = stream.awaitLoginResponse(time.Second)
	assertExactError(t, err, "aprs: set login response deadline: synthetic read deadline error")
	if !errors.Is(err, deadlineErr) {
		t.Errorf("deadline error does not wrap original error %v", deadlineErr)
	}
	_ = readConn.Close()
	_ = readPeer.Close()

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	readConn, readPeer = net.Pipe()
	stream = newStream(strings.NewReader(""), canceled, readConn, nil)
	if err := stream.awaitLoginResponse(time.Second); err != context.Canceled {
		t.Errorf("canceled login response = %v, want context.Canceled", err)
	}
	_ = readConn.Close()
	_ = readPeer.Close()
}

// TestConnectContextCancellationClosesConnection connects to a local listener, completes login,
// then cancels the context while the server waits for more client data. The test requires the
// server to observe the connection close within the timeout and then closes the Stream cleanly.
func TestConnectContextCancellationClosesConnection(t *testing.T) {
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
		if _, err := io.WriteString(conn, "# logresp N0CALL unverified, server TEST\r\n"); err != nil {
			serverClosed <- err
			return
		}
		one := make([]byte, 1)
		_, err = conn.Read(one)
		serverClosed <- err
	}()

	ctx, cancel := context.WithCancel(context.Background())
	stream, err := Connect(ctx, StreamConfig{Server: listener.Addr().String(), Software: "test 1.0"})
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
	_ = stream.Close()
}

type failingReader struct{}

// Read returns the configured synthetic error for failure-path tests.
func (failingReader) Read([]byte) (int, error) { return 0, errors.New("synthetic read failure") }

// streamForReader creates a test stream backed by reader and returns its connection.
func streamForReader(reader io.Reader, filter PacketFilter) (*Stream, net.Conn) {
	conn, peer := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	return &Stream{
		conn: conn, scan: bufio.NewScanner(reader), ctx: ctx, cancel: cancel,
		done: make(chan struct{}), filter: filter,
	}, peer
}
