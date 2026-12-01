package aprsis

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/hujiko/aprs-go/internal/packetutil"
	packetmodel "github.com/hujiko/aprs-go/packet"
	"github.com/hujiko/aprs-go/tnc2"
)

// SenderConfig configures an authenticated connection for sending packets to
// APRS-IS. Callsign identifies the login and its APRS-IS passcode is generated
// automatically. Software is required and must contain a one-word name and
// version separated by a space. Server defaults to rotate.aprs.net:10152.
// OnComment, when set, receives APRS-IS comment and status lines, including
// those sent while ConnectSender waits for the login response. It runs
// synchronously during login and should return promptly.
type SenderConfig struct {
	// Server is the APRS-IS server in host:port form. Empty selects rotate.aprs.net:10152.
	Server string
	// Callsign is the verified APRS-IS login callsign, optionally with an SSID.
	Callsign string
	// Software identifies the client as a one-word name and version separated
	// by a space, such as "my-tracker 2.3.1".
	Software string
	// OnComment receives APRS-IS comment/status lines, including login responses.
	// It runs synchronously during ConnectSender and should return promptly.
	OnComment func(string)
}

// Sender is an authenticated APRS-IS connection used to transmit TNC2 packet
// lines. Close it when finished. Context cancellation closes the connection.
type Sender struct {
	conn   net.Conn
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
	write  sync.Mutex
}

type contextDialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}

// ConnectSender opens an APRS-IS connection for transmitting. Unlike Connect,
// it requires a non-default login and refuses the connection unless APRS-IS
// reports that the login is verified.
func ConnectSender(ctx context.Context, config SenderConfig) (*Sender, error) {
	return connectSender(ctx, config, &net.Dialer{Timeout: 15 * time.Second})
}

func connectSender(ctx context.Context, config SenderConfig, dialer contextDialer) (*Sender, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	config, err := normalizeSenderConfig(config)
	if err != nil {
		return nil, err
	}
	conn, err := dialAPRSISWithDialer(ctx, config.Server, dialer)
	if err != nil {
		return nil, err
	}
	if err := writeSenderLogin(conn, config); err != nil {
		_ = conn.Close()
		return nil, err
	}

	_, cancel, done := watchConnectionContext(ctx, conn)
	sender := &Sender{conn: conn, cancel: cancel, done: done}
	if err := awaitVerifiedLoginWithComment(conn, config.Callsign, config.OnComment); err != nil {
		_ = sender.Close()
		return nil, err
	}
	return sender, nil
}

func writeSenderLogin(conn net.Conn, config SenderConfig) error {
	return writeAPRSISLogin(conn, config.Callsign, aprsISPasscode(config.Callsign), config.Software)
}

// normalizeSenderConfig applies sender defaults and validates the server, callsign,
// and software login fields, returning the normalized config or an error.
func normalizeSenderConfig(config SenderConfig) (SenderConfig, error) {
	login, err := normalizeLoginConfig(config.Server, config.Callsign, config.Software, false)
	if err != nil {
		return SenderConfig{}, err
	}
	config.Server, config.Callsign, config.Software = login.server, login.callsign, login.software
	return config, nil
}

// awaitVerifiedLogin reads conn until APRS-IS confirms a verified login for
// callsign. It returns an error if the server rejects the login or the connection fails.
func awaitVerifiedLogin(conn net.Conn, callsign string) error {
	return awaitVerifiedLoginWithComment(conn, callsign, nil)
}

func awaitVerifiedLoginWithComment(conn net.Conn, callsign string, onComment func(string)) error {
	_, err := awaitLoginResponse(conn, nil, 15*time.Second, callsign, true, onComment)
	return err
}

// SendPacket validates and sends a packet's TNC2/APRS-IS representation.
func (sender *Sender) SendPacket(packet packetmodel.Packet) error {
	if sender == nil || sender.conn == nil {
		return errors.New("aprs: nil sender")
	}
	if packetutil.IsNilPacket(packet) {
		return errors.New("aprs: cannot send a nil packet")
	}
	line, err := tnc2.Marshal(packet)
	if err != nil {
		if errors.Is(err, tnc2.ErrPacketLineBreak) {
			return err
		}
		return fmt.Errorf("aprs: invalid packet: %w", err)
	}
	if len(line) > 512 {
		return errors.New("aprs: packet line exceeds 512 bytes")
	}
	sender.write.Lock()
	defer sender.write.Unlock()
	if _, err := fmt.Fprintf(sender.conn, "%s\r\n", line); err != nil {
		return fmt.Errorf("aprs: send packet: %w", err)
	}
	return nil
}

// Close cancels the sender and closes its network connection. It is safe to
// call Close more than once.
func (stream *Sender) Close() error {
	if stream == nil {
		return nil
	}
	var err error
	stream.once.Do(func() {
		err = closeConnection(stream.done, stream.cancel, stream.conn)
	})
	return err
}
