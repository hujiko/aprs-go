// Package kiss encodes and decodes KISS data frames carrying AX.25 packets.
package kiss

import (
	"fmt"

	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/packet"
)

const (
	fend  = byte(0xc0)
	fesc  = byte(0xdb)
	tfend = byte(0xdc)
	tfesc = byte(0xdd)
)

// MarshalFrame encodes packet as a KISS data frame on port 0.
func MarshalFrame(packetValue packet.Packet) ([]byte, error) {
	return MarshalFrameOnPort(packetValue, 0)
}

// MarshalFrameOnPort encodes packet as a KISS data frame on port 0 through 15.
func MarshalFrameOnPort(packetValue packet.Packet, port uint8) ([]byte, error) {
	if port > 15 {
		return nil, fmt.Errorf("aprs: KISS port %d is outside the range 0-15", port)
	}
	body, err := ax25.MarshalAX25Data(packetValue)
	if err != nil {
		return nil, err
	}
	result := make([]byte, 0, len(body)+4)
	result = append(result, fend, port<<4)
	for _, value := range body {
		result = appendEscaped(result, value)
	}
	result = append(result, fend)
	return result, nil
}

// ParseFrame decodes a KISS data frame and returns its packet and port.
func ParseFrame(frame []byte) (packet.Packet, uint8, error) {
	if len(frame) < 3 || frame[0] != fend || frame[len(frame)-1] != fend {
		return nil, 0, fmt.Errorf("aprs: KISS frame must start and end with 0xc0 delimiters")
	}
	content := make([]byte, 0, len(frame)-2)
	for index := 1; index < len(frame)-1; index++ {
		value := frame[index]
		switch value {
		case fend:
			return nil, 0, fmt.Errorf("aprs: unexpected KISS frame delimiter inside frame")
		case fesc:
			index++
			if index >= len(frame)-1 {
				return nil, 0, fmt.Errorf("aprs: incomplete KISS escape sequence")
			}
			switch frame[index] {
			case tfend:
				content = append(content, fend)
			case tfesc:
				content = append(content, fesc)
			default:
				return nil, 0, fmt.Errorf("aprs: invalid KISS escape sequence 0xdb 0x%02x", frame[index])
			}
		default:
			content = append(content, value)
		}
	}
	if len(content) < 2 {
		return nil, 0, fmt.Errorf("aprs: KISS data frame is missing its command or AX.25 data")
	}
	command := content[0]
	port := command >> 4
	if command&0x0f != 0 {
		return nil, port, fmt.Errorf("aprs: unsupported KISS command 0x%x (want data frame)", command&0x0f)
	}
	decoded, err := ax25.ParseAX25Data(content[1:])
	if err != nil {
		return nil, port, err
	}
	return decoded, port, nil
}

func appendEscaped(destination []byte, value byte) []byte {
	switch value {
	case fend:
		return append(destination, fesc, tfend)
	case fesc:
		return append(destination, fesc, tfesc)
	default:
		return append(destination, value)
	}
}
