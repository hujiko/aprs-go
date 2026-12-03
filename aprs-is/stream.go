// Package aprsis connects to APRS-IS servers to receive and send TNC2 packets.
package aprsis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hujiko/aprs-go/internal/packetutil"
	packetmodel "github.com/hujiko/aprs-go/packet"
	"github.com/hujiko/aprs-go/tnc2"
)

const defaultAPRSISServer = "rotate.aprs.net:10152"

// StreamConfig configures a connection to an APRS-IS server. If Callsign is
// omitted, Connect uses the standard unverified read-only login (N0CALL/-1).
// When Callsign is set, Connect generates its APRS-IS passcode. Server defaults
// to rotate.aprs.net:10152. Software is required and must contain a one-word
// name and version separated by a space.
// OnComment, when set, receives APRS-IS comment and status lines, including
// those sent while Connect waits for the login response.
// It runs synchronously while Connect or Next reads from the connection, so it
// should return promptly and must not call Next on the same stream. Connect
// snapshots the filter slices; callers may reuse or change their originals after
// Connect returns.
type StreamConfig struct {
	// Server is the APRS-IS server in host:port form. Empty selects rotate.aprs.net:10152.
	Server string
	// Callsign is the APRS-IS login callsign, optionally with an SSID. Empty
	// selects N0CALL with passcode -1.
	Callsign string
	// Software identifies the client as a one-word name and version separated
	// by a space, such as "my-tracker 2.3.1".
	Software string
	// Filter limits which parsed packets Next and NextWithRaw return.
	Filter PacketFilter
	// OnComment receives APRS-IS comment/status lines, including login responses.
	// It runs synchronously while Connect or Next reads and should return promptly.
	OnComment func(string)
	passcode  string
}

// PacketFilter selects packets by APRS data type identifier, source callsign,
// and destination. Values within each field are alternatives; populated fields
// are combined with AND. To matches the packet destination and, for directed
// messages and telemetry-definition packets, the addressee.
type PacketFilter struct {
	// Types contains accepted APRS information-field data type identifiers,
	// normally selected from the DTI constants such as DTIMessage.
	Types []packetmodel.DataTypeID
	// From contains accepted source identifiers. Comparisons trim surrounding
	// spaces and ignore letter case.
	From []string
	// To contains accepted packet destinations, directed-message addressees, or
	// telemetry-definition addressees. Comparisons trim spaces and ignore case.
	To []string
}

// Match reports whether packet passes this filter. A nil packet never matches.
func (filter PacketFilter) Match(packet packetmodel.Packet) bool {
	if packetutil.IsNilPacket(packet) {
		return false
	}
	common := packet.HeaderMetadata()
	if common == nil {
		return false
	}
	if len(filter.Types) > 0 && !containsDataType(filter.Types, packetmodel.DataTypeID(packet.PacketType())) {
		return false
	}
	if len(filter.From) > 0 && !containsCallsign(filter.From, common.Source) {
		return false
	}
	if len(filter.To) > 0 && !matchesRecipient(packet, filter.To) {
		return false
	}
	return true
}

// containsDataType reports whether candidate appears in types.
func containsDataType(types []packetmodel.DataTypeID, candidate packetmodel.DataTypeID) bool {
	for _, value := range types {
		if value == candidate {
			return true
		}
	}
	return false
}

// containsCallsign reports whether callsigns contains candidate, comparing trimmed
// callsigns without regard to letter case.
func containsCallsign(callsigns []string, candidate string) bool {
	for _, callsign := range callsigns {
		if strings.EqualFold(strings.TrimSpace(callsign), strings.TrimSpace(candidate)) {
			return true
		}
	}
	return false
}

// matchesRecipient reports whether callsigns includes one of the packet's recipients.
func matchesRecipient(packet packetmodel.Packet, callsigns []string) bool {
	for _, recipient := range packet.Recipients() {
		if containsCallsign(callsigns, recipient) {
			return true
		}
	}
	return false
}

// Stream is a parsed APRS-IS feed. Only one goroutine may call Next or
// NextWithRaw at a time. Close may be called concurrently with a read, and
// context cancellation also closes the underlying connection.
type Stream struct {
	conn      net.Conn
	scan      *bufio.Scanner
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	filter    PacketFilter
	onComment func(string)
	pending   []string
	once      sync.Once
}

// Connect dials an APRS-IS server, sends the login line, and waits for the
// server to accept or reject it before returning a stream of parsed packets.
// It returns an error if the server rejects the login or does not respond
// within 15 seconds. It uses the APRS-IS unverified read-only login when no
// callsign is provided.
func Connect(ctx context.Context, config StreamConfig) (*Stream, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	config, err := normalizeStreamConfig(config)
	if err != nil {
		return nil, err
	}
	conn, err := dialAPRSIS(ctx, config.Server)
	if err != nil {
		return nil, err
	}
	return newStreamFromConn(ctx, conn, config)
}

// newStreamFromConn sends the configured login over conn, starts cancellation
// handling, and waits for the server response. It returns an initialized stream
// or closes the connection and returns the setup error.
func newStreamFromConn(ctx context.Context, conn net.Conn, config StreamConfig) (*Stream, error) {
	if err := writeStreamLogin(conn, config); err != nil {
		return nil, err
	}

	streamCtx, cancel, done := watchConnectionContext(ctx, conn)
	stream := &Stream{
		conn: conn, ctx: streamCtx, cancel: cancel, done: done,
		filter: config.Filter, onComment: config.OnComment,
		scan: bufio.NewScanner(conn),
	}
	stream.scan.Buffer(make([]byte, 4096), 1024*1024)
	if err := stream.awaitLoginResponse(15 * time.Second); err != nil {
		_ = stream.Close()
		return nil, err
	}
	return stream, nil
}

// awaitLoginResponse reads server comments until APRS-IS accepts or rejects the
// login, buffering any packets received first. It returns an error on rejection,
// timeout, cancellation, malformed response, or connection failure.
func (stream *Stream) awaitLoginResponse(timeout time.Duration) error {
	pending, err := awaitLoginResponse(stream.conn, stream.scan, timeout, "", false, stream.onComment)
	stream.pending = append(stream.pending, pending...)
	if err != nil && stream.ctx.Err() != nil {
		return stream.ctx.Err()
	}
	return err
}

// isLoginRejectionComment recognizes APRS-IS status comments that reject the
// login without sending a # logresp line. aprsc sends these before closing or
// leaving the connection open, so the client must stop waiting immediately.
func isLoginRejectionComment(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	return strings.HasPrefix(lower, "# invalid login") ||
		strings.HasPrefix(lower, "# login by user not allowed") ||
		strings.HasPrefix(lower, "# invalid username") ||
		strings.HasPrefix(lower, "# client certificate not accepted") ||
		strings.HasPrefix(lower, "# client certificate authentication failed")
}

// normalizeStreamConfig applies server and login defaults, validates the software
// identifier and line-break safety, and returns the normalized configuration.
func normalizeStreamConfig(config StreamConfig) (StreamConfig, error) {
	login, err := normalizeLoginConfig(config.Server, config.Callsign, config.Software, true)
	if err != nil {
		return StreamConfig{}, err
	}
	config.Server, config.Callsign, config.Software, config.passcode = login.server, login.callsign, login.software, login.passcode
	config.Filter = clonePacketFilter(config.Filter)
	return config, nil
}

func clonePacketFilter(filter PacketFilter) PacketFilter {
	filter.Types = append([]packetmodel.DataTypeID(nil), filter.Types...)
	filter.From = append([]string(nil), filter.From...)
	filter.To = append([]string(nil), filter.To...)
	return filter
}

// normalizeSoftware validates the two tokens consumed by APRS-IS after "vers".
// aprsc rejects missing names or versions, and treats "filter" in the version
// position as evidence that the version was omitted.
func normalizeSoftware(software string) (string, error) {
	if strings.ContainsAny(software, "\r\n") {
		return "", errors.New("aprs: Software must not contain line breaks")
	}
	fields := strings.Fields(strings.TrimSpace(software))
	if len(fields) != 2 {
		return "", errors.New("aprs: Software must contain a name and version separated by a space")
	}
	for _, field := range fields {
		for index := 0; index < len(field); index++ {
			if field[index] < 0x21 || field[index] > 0x7e {
				return "", errors.New("aprs: Software name and version must use printable ASCII without spaces")
			}
		}
	}
	if strings.EqualFold(fields[1], "filter") {
		return "", errors.New("aprs: Software version cannot be filter")
	}
	return fields[0] + " " + fields[1], nil
}

// writeStreamLogin writes the APRS-IS login line described by config to conn and
// returns any write error.
func writeStreamLogin(conn net.Conn, config StreamConfig) error {
	callsign := strings.TrimSpace(config.Callsign)
	passcode := config.passcode
	if callsign == "" {
		callsign, passcode = "N0CALL", "-1"
	} else if passcode == "" {
		passcode = aprsISPasscode(callsign)
	}
	if err := writeAPRSISLogin(conn, callsign, passcode, config.Software); err != nil {
		_ = conn.Close()
		return err
	}
	return nil
}

// Next returns the detailed result for the next matching packet. Decoder
// status and warnings are available even when a packet was only partially
// decoded. APRS-IS comment lines and packets rejected by the configured filter
// are skipped. Malformed TNC2 framing is returned as an error; callers may call
// Next again to continue reading.
// Only one goroutine may call Next or NextWithRaw at a time.
func (stream *Stream) Next() (tnc2.ParseResult, error) {
	_, result, err := stream.NextWithRaw()
	return result, err
}

// NextWithRaw returns the TNC2 text line and the next matching detailed parse
// result. The raw line is also returned when parsing fails, allowing callers to
// log or preserve malformed input. The result includes decoder status and
// warnings for partially decoded packets. The raw line is empty for EOF,
// cancellation, and read errors. APRS-IS comments and packets rejected by the
// filter are skipped.
func (stream *Stream) NextWithRaw() (string, tnc2.ParseResult, error) {
	if stream == nil || stream.scan == nil {
		return "", tnc2.ParseResult{}, errors.New("aprs: nil stream")
	}
	for {
		var raw string
		if len(stream.pending) > 0 {
			raw = stream.pending[0]
			stream.pending = stream.pending[1:]
		} else if stream.scan.Scan() {
			raw = stream.scan.Text()
		} else {
			break
		}
		// Trim only for blank-line and comment detection. Packet whitespace is
		// information-field data and must survive parsing and re-encoding.
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if stream.onComment != nil {
				stream.onComment(trimmed)
			}
			continue
		}
		result, err := tnc2.ParseDetailed(raw)
		if err != nil {
			return raw, tnc2.ParseResult{}, fmt.Errorf("aprs: parse stream packet: %w", err)
		}
		if stream.filter.Match(result.Packet) {
			return raw, result, nil
		}
	}
	if err := stream.ctx.Err(); err != nil {
		return "", tnc2.ParseResult{}, err
	}
	if err := stream.scan.Err(); err != nil {
		return "", tnc2.ParseResult{}, fmt.Errorf("aprs: read stream: %w", err)
	}
	return "", tnc2.ParseResult{}, io.EOF
}

// Close cancels the stream and closes its network connection. It is safe to
// call Close more than once.
func (stream *Stream) Close() error {
	if stream == nil {
		return nil
	}
	var err error
	stream.once.Do(func() {
		err = closeConnection(stream.done, stream.cancel, stream.conn)
	})
	return err
}
