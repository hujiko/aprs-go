package ax25

import (
	"errors"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// MarshalAX25Bits encodes packet as AX.25 bits in transmission order. Each
// bool is one bit (false is 0, true is 1). The opening and closing flags are
// included and are not stuffed. All fields except the FCS are emitted least-
// significant bit first; the FCS is emitted most-significant bit first. The
// frame contents, including the FCS, use AX.25 zero-bit stuffing. Use
// MarshalNRZI to apply AX.25 NRZI line encoding as well.
func MarshalAX25Bits(packet packetmodel.Packet) ([]bool, error) {
	frame, err := MarshalAX25(packet)
	if err != nil {
		return nil, err
	}
	bits := make([]bool, 0, len(frame)*8+len(frame)/8)
	appendOctetBits(&bits, frame[0])
	consecutiveOnes := 0
	for _, octet := range frame[1 : len(frame)-3] {
		for bit := 0; bit < 8; bit++ {
			value := octet&(1<<bit) != 0
			bits = append(bits, value)
			if value {
				consecutiveOnes++
				if consecutiveOnes == 5 {
					bits = append(bits, false)
					consecutiveOnes = 0
				}
			} else {
				consecutiveOnes = 0
			}
		}
	}
	// The AX.25 FCS field is transmitted MSB-first as one 16-bit value.
	fcs := uint16(frame[len(frame)-3]) | uint16(frame[len(frame)-2])<<8
	for bit := 15; bit >= 0; bit-- {
		value := fcs&(1<<bit) != 0
		bits = append(bits, value)
		if value {
			consecutiveOnes++
			if consecutiveOnes == 5 {
				bits = append(bits, false)
				consecutiveOnes = 0
			}
		} else {
			consecutiveOnes = 0
		}
	}
	appendOctetBits(&bits, frame[len(frame)-1])
	return bits, nil
}

// ParseAX25Bits removes AX.25 bit stuffing from a transmission-order bit
// stream, then parses the resulting APRS UI frame. bits must contain exactly
// one opening and one closing 0x7e flag, each transmitted least-significant
// bit first. The flags themselves are not bit-stuffed.
func ParseAX25Bits(bits []bool) (packetmodel.Packet, error) {
	if len(bits) < 32 || !matchesAX25Flag(bits[:8]) || !matchesAX25Flag(bits[len(bits)-8:]) {
		return nil, errors.New("aprs: AX.25 bitstream must start and end with 0x7e flags")
	}
	bodyBits := bits[8 : len(bits)-8]
	unstuffed := make([]bool, 0, len(bodyBits))
	consecutiveOnes := 0
	for index := 0; index < len(bodyBits); index++ {
		value := bodyBits[index]
		if consecutiveOnes == 5 {
			if value {
				return nil, errors.New("aprs: invalid AX.25 bit stuffing")
			}
			consecutiveOnes = 0
			continue
		}
		unstuffed = append(unstuffed, value)
		if value {
			consecutiveOnes++
		} else {
			consecutiveOnes = 0
		}
	}
	if consecutiveOnes == 5 {
		return nil, errors.New("aprs: invalid AX.25 bit stuffing")
	}
	if len(unstuffed) < 16 {
		return nil, errors.New("aprs: AX.25 destuffed frame body is too short")
	}
	if len(unstuffed)%8 != 0 {
		return nil, errors.New("aprs: AX.25 destuffed frame body is not octet-aligned")
	}
	frame := make([]byte, 0, len(unstuffed)/8+2)
	frame = append(frame, ax25Flag)
	ordinaryBits := unstuffed[:len(unstuffed)-16]
	for offset := 0; offset < len(ordinaryBits); offset += 8 {
		var octet byte
		for bit := 0; bit < 8; bit++ {
			if ordinaryBits[offset+bit] {
				octet |= 1 << bit
			}
		}
		frame = append(frame, octet)
	}
	var fcs uint16
	for _, bit := range unstuffed[len(unstuffed)-16:] {
		fcs <<= 1
		if bit {
			fcs |= 1
		}
	}
	frame = append(frame, byte(fcs), byte(fcs>>8))
	frame = append(frame, ax25Flag)
	return ParseAX25(frame)
}

// appendOctetBits appends octet to bits least-significant bit first.
func appendOctetBits(bits *[]bool, octet byte) {
	for bit := 0; bit < 8; bit++ {
		*bits = append(*bits, octet&(1<<bit) != 0)
	}
}

// matchesAX25Flag reports whether the first eight bits encode an AX.25 frame flag.
func matchesAX25Flag(bits []bool) bool {
	if len(bits) != 8 {
		return false
	}
	for bit := 0; bit < 8; bit++ {
		if bits[bit] != (ax25Flag&(1<<bit) != 0) {
			return false
		}
	}
	return true
}
