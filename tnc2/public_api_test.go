package tnc2_test

import (
	"strings"
	"testing"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/afsk"
	aprsis "github.com/hujiko/aprs-go/aprs-is"
	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/kiss"
	"github.com/hujiko/aprs-go/tnc2"
)

// TestPublicParseAndFormatPosition checks the library's basic consumer workflow:
// parse a position line through the exported API, inspect shared header fields
// and decoded coordinates/comment, and format the packet back to the exact line.
func TestPublicParseAndFormatPosition(t *testing.T) {
	line := "N0CALL>APRS:!4903.50N/07201.75W>test position"
	packet, err := tnc2.ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	position, ok := packet.(*packetmodel.PositionPacket)
	if !ok {
		t.Fatalf("ParseStrict() returned %T, want *packetmodel.PositionPacket", packet)
	}
	if position.Source != "N0CALL" || position.Destination != "APRS" ||
		position.Latitude < 49.0583 || position.Latitude > 49.0584 ||
		position.Longitude > -72.0291 || position.Longitude < -72.0293 ||
		position.Comment != "test position" {
		t.Fatalf("decoded public position fields = %+v", position)
	}
	if got := packetString(position); got != line {
		t.Errorf("String() = %q, want %q", got, line)
	}
}

func TestPublicParsedPacketEditsReplacePreservedWireText(t *testing.T) {
	statusPacket, err := tnc2.ParseStrict("N0CALL>APRS,WIDE1-1:>old status")
	if err != nil {
		t.Fatal(err)
	}
	status := statusPacket.(*packetmodel.StatusPacket)
	status.Source = "N1CALL"
	status.Path = []string{"WIDE2-2"}
	status.Status = "new status"
	const statusWant = "N1CALL>APRS,WIDE2-2:>new status"
	if got := packetString(status); got != statusWant {
		t.Fatalf("edited status = %q, want %q", got, statusWant)
	}
	frame, err := ax25.MarshalAX25(status)
	if err != nil {
		t.Fatal(err)
	}
	fromAX25, err := ax25.ParseAX25(frame)
	if err != nil {
		t.Fatal(err)
	}
	if got := packetString(fromAX25); got != statusWant {
		t.Fatalf("edited AX.25 round trip = %q, want %q", got, statusWant)
	}

	messagePacket, err := tnc2.ParseStrict("N0CALL>APRS::N1CALL   :old text{7")
	if err != nil {
		t.Fatal(err)
	}
	message := messagePacket.(*packetmodel.MessagePacket)
	message.Addressee = "N2CALL"
	message.Text = "new text"
	message.MessageID = "8"
	const messageWant = "N0CALL>APRS::N2CALL   :new text{8"
	if got := packetString(message); got != messageWant {
		t.Fatalf("edited message = %q, want %q", got, messageWant)
	}

	positionPacket, err := tnc2.ParseStrict("N0CALL>APRS:!4903.50N/07201.75W-146.520MHz C100 +060")
	if err != nil {
		t.Fatal(err)
	}
	position := positionPacket.(*packetmodel.PositionPacket)
	if position.Frequency == nil || position.Frequency.ToneHz == nil {
		t.Fatalf("frequency did not decode: %#v", position.Frequency)
	}
	newTone := 123
	position.Frequency.ToneHz = &newTone
	got := packetString(position)
	if strings.Contains(got, "C100") || !strings.Contains(got, "C123") {
		t.Fatalf("edited frequency retained old options: %q", got)
	}
}

// TestPublicConstructedPositionUsesStructuredFrequency builds a packet using
// only the canonical PositionPacket.Frequency structure, checks its wire text,
// then parses that text and verifies the frequency, tone, repeater offset, and
// range values remain available to a library consumer.
func TestPublicConstructedPositionUsesStructuredFrequency(t *testing.T) {
	tone, offset := 100, 600
	position := &packetmodel.PositionPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", Destination: "APRS"}}, Latitude: 49.0583333333,
		Longitude:   -72.0291666667,
		SymbolTable: "/",
		SymbolID:    "-",
		Frequency: &packetmodel.FrequencyData{
			MHz: 146.52, ToneHz: &tone, ToneKind: "CTCSS", OffsetKHz: &offset,
			Ranges: []packetmodel.FrequencyRange{{Value: 45, Unit: "m"}},
		},
	}
	want := "N0CALL>APRS:!4903.50N/07201.75W-146.520MHz C100 +060 R45m"
	if got := packetString(position); got != want {
		t.Fatalf("constructed position = %q, want %q", got, want)
	}
	packet, err := tnc2.ParseStrict(want)
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := packet.(*packetmodel.PositionPacket)
	if !ok || decoded.Frequency == nil || decoded.Frequency.MHz != 146.52 ||
		decoded.Frequency.ToneHz == nil || *decoded.Frequency.ToneHz != 100 ||
		decoded.Frequency.OffsetKHz == nil || *decoded.Frequency.OffsetKHz != 600 ||
		len(decoded.Frequency.Ranges) != 1 || decoded.Frequency.Ranges[0].Value != 45 {
		t.Fatalf("decoded structured frequency = %#v", packet)
	}
}

// TestPublicPacketFilterMatchesTelemetryDefinitionAddressee ensures
// PacketFilter.To matches the addressed station in telemetry-definition
// packets, with callsign matching independent of letter case.
func TestPublicPacketFilterMatchesTelemetryDefinitionAddressee(t *testing.T) {
	packet, err := tnc2.ParseStrict("N0CALL>APRS::N1CALL   :PARM.Battery")
	if err != nil {
		t.Fatal(err)
	}
	filter := aprsis.PacketFilter{To: []string{"n1call"}}
	if !filter.Match(packet) {
		t.Fatal("PacketFilter did not match telemetry-definition addressee case-insensitively")
	}
}

// TestPublicAX25AndKISSRoundTrips exercises the exported text, AX.25, and KISS
// APIs as an application would: it parses a message, encodes and decodes each
// frame format, and checks that the original TNC2 packet and KISS port survive.
func TestPublicAX25AndKISSRoundTrips(t *testing.T) {
	line := "N0CALL>APRS::N1CALL   :hello{42"
	packet, err := tnc2.ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}

	ax25Frame, err := ax25.MarshalAX25(packet)
	if err != nil {
		t.Fatal(err)
	}
	fromAX25, err := ax25.ParseAX25(ax25Frame)
	if err != nil {
		t.Fatal(err)
	}
	if got := packetString(fromAX25); got != line {
		t.Errorf("AX.25 round trip = %q, want %q", got, line)
	}

	kissFrame, err := kiss.MarshalFrameOnPort(packet, 3)
	if err != nil {
		t.Fatal(err)
	}
	fromKISS, port, err := kiss.ParseFrame(kissFrame)
	if err != nil {
		t.Fatal(err)
	}
	if port != 3 || packetString(fromKISS) != line {
		t.Errorf("KISS round trip = (%q, port %d), want (%q, port 3)", packetString(fromKISS), port, line)
	}
}

// FuzzParse checks that arbitrary TNC2 input either returns a parse error or a
// usable public packet whose common fields and formatter can be accessed.
func FuzzParse(f *testing.F) {
	f.Add("N0CALL>APRS:>status")
	f.Add("N0CALL>APRS:!4903.50N/07201.75W>position")
	f.Add("not a packet")
	f.Fuzz(func(t *testing.T, line string) {
		if len(line) > 1<<20 {
			t.Skip()
		}
		packet, err := tnc2.ParseStrict(line)
		if err != nil {
			return
		}
		if packet == nil || packet.HeaderMetadata() == nil {
			t.Fatal("Parse returned a nil packet or common fields without an error")
		}
		// Marshal may reject structured fields the TNC2 encoder cannot represent;
		// the parser result must still be safe to pass to the public formatter.
		_, _ = tnc2.Marshal(packet)
	})
}

// FuzzParseAX25 checks that arbitrary byte sequences are safely rejected or
// decoded into a usable packet by the public AX.25 frame parser.
func FuzzParseAX25(f *testing.F) {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>status")
	if err != nil {
		f.Fatal(err)
	}
	frame, err := ax25.MarshalAX25(packet)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(frame)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, frame []byte) {
		if len(frame) > 1<<20 {
			t.Skip()
		}
		packet, err := ax25.ParseAX25(frame)
		if err == nil && (packet == nil || packet.HeaderMetadata() == nil) {
			t.Fatal("ParseAX25 returned a nil packet or common fields without an error")
		}
	})
}

// FuzzParseAX25Bits checks that arbitrary bit sequences are safely rejected or
// decoded into a usable packet by the public bit-stuffed AX.25 parser.
func FuzzParseAX25Bits(f *testing.F) {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>status")
	if err != nil {
		f.Fatal(err)
	}
	bits, err := ax25.MarshalAX25Bits(packet)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(bitsToBytes(bits))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			t.Skip()
		}
		bits := bytesToBits(data)
		packet, err := ax25.ParseAX25Bits(bits)
		if err == nil && (packet == nil || packet.HeaderMetadata() == nil) {
			t.Fatal("ParseAX25Bits returned a nil packet or common fields without an error")
		}
	})
}

// FuzzParseNRZI checks that arbitrary NRZI level sequences are safely rejected
// or decoded into a usable packet by the public NRZI parser.
func FuzzParseNRZI(f *testing.F) {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>status")
	if err != nil {
		f.Fatal(err)
	}
	levels, err := afsk.MarshalNRZI(packet)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(bitsToBytes(levels))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			t.Skip()
		}
		packet, err := afsk.ParseNRZI(bytesToBits(data))
		if err == nil && (packet == nil || packet.HeaderMetadata() == nil) {
			t.Fatal("ParseNRZI returned a nil packet or common fields without an error")
		}
	})
}

// FuzzParseKISSFrame checks that arbitrary KISS frame bytes are safely rejected
// or decoded into a usable packet by the public KISS frame parser.
func FuzzParseKISSFrame(f *testing.F) {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>status")
	if err != nil {
		f.Fatal(err)
	}
	frame, err := kiss.MarshalFrame(packet)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(frame)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, frame []byte) {
		if len(frame) > 1<<20 {
			t.Skip()
		}
		packet, _, err := kiss.ParseFrame(frame)
		if err == nil && (packet == nil || packet.HeaderMetadata() == nil) {
			t.Fatal("ParseKISSFrame returned a nil packet or common fields without an error")
		}
	})
}

func bitsToBytes(bits []bool) []byte {
	data := make([]byte, len(bits))
	for index, bit := range bits {
		if bit {
			data[index] = 1
		}
	}
	return data
}

func bytesToBits(data []byte) []bool {
	bits := make([]bool, len(data))
	for index, value := range data {
		bits[index] = value&1 != 0
	}
	return bits
}
