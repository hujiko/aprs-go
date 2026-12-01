// Package ax25 encodes and decodes APRS packets in AX.25 UI frames and
// transmission-order bitstreams.
package ax25

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hujiko/aprs-go/internal/packetutil"
	packetmodel "github.com/hujiko/aprs-go/packet"
	"github.com/hujiko/aprs-go/tnc2"
)

const (
	ax25Flag       = byte(0x7e)
	ax25ControlUI  = byte(0x03)
	ax25PIDNoLayer = byte(0xf0)
)

// ParseAX25 parses one AX.25 APRS UI frame from its unstuffed octets. frame
// must include opening and closing 0x7e flags and a valid two-octet FCS. The
// frame's AX.25 addresses, digipeater path, and information field are decoded
// into the same Packet types returned by tnc2.ParseStrict. For a received over-the-air bit
// stream, use ParseAX25Bits to remove bit stuffing first.
func ParseAX25(frame []byte) (packetmodel.Packet, error) {
	if len(frame) < 2 || frame[0] != ax25Flag || frame[len(frame)-1] != ax25Flag {
		return nil, errors.New("aprs: AX.25 frame must start and end with 0x7e flags")
	}
	frame = frame[1 : len(frame)-1]
	if len(frame) < 2+14 {
		return nil, errors.New("aprs: AX.25 frame is too short")
	}
	body, gotFCS := frame[:len(frame)-2], frame[len(frame)-2:]
	wantFCS := ax25FCS(body)
	if gotFCS[0] != wantFCS[0] || gotFCS[1] != wantFCS[1] {
		return nil, errors.New("aprs: invalid AX.25 frame FCS")
	}

	return ParseAX25Data(body)
}

// ParseAX25Data parses AX.25 address, control, PID, and information octets
// without flags or FCS. It is intended for transports such as KISS that carry
// exactly this frame data.
func ParseAX25Data(body []byte) (packetmodel.Packet, error) {
	if len(body) < 14 {
		return nil, errors.New("aprs: AX.25 frame is too short")
	}
	addresses := make([]ax25Address, 0, 3)
	position := 0
	for {
		if position+7 > len(body) {
			return nil, errors.New("aprs: incomplete AX.25 address field")
		}
		address, err := decodeAX25Address(body[position : position+7])
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
		position += 7
		if body[position-1]&1 != 0 {
			break
		}
		if len(addresses) == 10 {
			return nil, errors.New("aprs: AX.25 address field exceeds source, destination, and eight digipeaters")
		}
	}
	if len(addresses) < 2 {
		return nil, errors.New("aprs: AX.25 frame must include destination and source addresses")
	}
	if position+2 > len(body) {
		return nil, errors.New("aprs: AX.25 frame is missing control or PID")
	}
	if body[position] != ax25ControlUI && body[position] != ax25ControlUI|0x10 {
		return nil, fmt.Errorf("aprs: unsupported AX.25 control field 0x%02x (want UI frame)", body[position])
	}
	if body[position+1] != ax25PIDNoLayer {
		return nil, fmt.Errorf("aprs: unsupported AX.25 PID 0x%02x (want no-layer-3 protocol)", body[position+1])
	}
	position += 2
	if len(body)-position > 256 {
		return nil, errors.New("aprs: AX.25 information field exceeds 256 octets")
	}

	path := make([]string, 0, len(addresses)-2)
	for _, address := range addresses[2:] {
		entry := address.name
		if address.repeated {
			entry += "*"
		}
		path = append(path, entry)
	}
	return tnc2.ParseFields(addresses[1].name, addresses[0].name, path, body[position:])
}

// MarshalAX25 encodes packet as an AX.25 APRS UI frame with opening and
// closing 0x7e flags and an FCS. The returned bytes are unstuffed frame octets.
// Use MarshalAX25Bits to produce a bit-stuffed stream in transmission order.
// APRS-IS q-construct metadata and TCPIP/TCPXX routing entries are omitted
// because they are not AX.25 digipeater addresses.
func MarshalAX25(packet packetmodel.Packet) ([]byte, error) {
	body, err := MarshalAX25Data(packet)
	if err != nil {
		return nil, err
	}
	fcs := ax25FCS(body)
	body = append(body, fcs[:]...)

	frame := make([]byte, 0, len(body)+2)
	frame = append(frame, ax25Flag)
	frame = append(frame, body...)
	frame = append(frame, ax25Flag)
	return frame, nil
}

// MarshalAX25Data encodes packet as AX.25 address, control, PID, and
// information octets without flags or FCS. KISS uses this representation.
func MarshalAX25Data(packet packetmodel.Packet) ([]byte, error) {
	if packetutil.IsNilPacket(packet) || packet.HeaderMetadata() == nil {
		return nil, errors.New("aprs: cannot encode a nil packet as AX.25")
	}
	common := *packet.HeaderMetadata()
	// Mic-E derives its TNC2 destination from packet fields rather than the
	// stored header, so ask the TNC2 codec to resolve that destination first.
	if _, ok := packet.(*packetmodel.MICEPacket); ok {
		var err error
		common, err = tnc2.HeaderFields(packet)
		if err != nil {
			return nil, fmt.Errorf("aprs: invalid TNC2 packet: %w", err)
		}
	}
	destination, err := encodeAX25Address(common.Destination, false, false)
	if err != nil {
		return nil, fmt.Errorf("aprs: AX.25 destination: %w", err)
	}
	path := ax25OutputPath(packet, &common)
	if len(path) > 8 {
		return nil, errors.New("aprs: AX.25 path exceeds eight digipeaters")
	}
	source, err := encodeAX25Address(common.Source, len(path) == 0, false)
	if err != nil {
		return nil, fmt.Errorf("aprs: AX.25 source: %w", err)
	}
	_, info, err := tnc2.MarshalFields(packet)
	if err != nil {
		return nil, fmt.Errorf("aprs: invalid TNC2 packet: %w", err)
	}
	if len(info) > 256 {
		return nil, errors.New("aprs: AX.25 information field exceeds 256 octets")
	}

	body := make([]byte, 0, 16+7*len(path)+len(info)+2)
	body = append(body, destination...)
	body = append(body, source...)
	for index, entry := range path {
		repeated := strings.HasSuffix(entry, "*")
		entry = strings.TrimSuffix(entry, "*")
		address, err := encodeAX25Address(entry, index == len(path)-1, repeated)
		if err != nil {
			return nil, fmt.Errorf("aprs: AX.25 path entry %q: %w", entry, err)
		}
		body = append(body, address...)
	}
	body = append(body, ax25ControlUI, ax25PIDNoLayer)
	body = append(body, info...)
	return body, nil
}
