package ax25

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

type ax25Address struct {
	name     string
	repeated bool
}

// decodeAX25Address parses one seven-byte AX.25 address field and returns an error
// when its callsign or reserved bits are invalid.
func decodeAX25Address(field []byte) (ax25Address, error) {
	if len(field) != 7 {
		return ax25Address{}, errors.New("aprs: invalid AX.25 address field length")
	}
	if field[6]&0x60 != 0x60 {
		return ax25Address{}, errors.New("aprs: invalid AX.25 address reserved bits")
	}
	var callsign strings.Builder
	padding := false
	for _, value := range field[:6] {
		if value&1 != 0 {
			return ax25Address{}, errors.New("aprs: invalid AX.25 shifted callsign character")
		}
		character := value >> 1
		if character == ' ' {
			padding = true
			continue
		}
		if padding || !isAX25CallsignCharacter(rune(character)) {
			return ax25Address{}, fmt.Errorf("aprs: invalid AX.25 callsign character %q", character)
		}
		callsign.WriteByte(character)
	}
	base := callsign.String()
	if base == "" {
		return ax25Address{}, errors.New("aprs: empty AX.25 callsign")
	}
	ssid := (field[6] >> 1) & 0x0f
	if ssid != 0 {
		base += "-" + strconv.Itoa(int(ssid))
	}
	return ax25Address{name: base, repeated: field[6]&0x80 != 0}, nil
}

// encodeAX25Address converts an APRS address token to its seven-byte AX.25 form,
// applying the end-of-address and digipeater-repeated flags. It returns an error
// for invalid callsigns or aliases.
func encodeAX25Address(token string, end, repeated bool) ([]byte, error) {
	if token == "" || strings.Contains(token, "*") {
		return nil, errors.New("invalid callsign")
	}
	parts := strings.Split(token, "-")
	if len(parts) > 2 || parts[0] == "" || len(parts[0]) > 6 {
		return nil, errors.New("callsign must contain one to six letters or digits")
	}
	base := strings.ToUpper(parts[0])
	for _, character := range base {
		if !isAX25CallsignCharacter(character) {
			return nil, fmt.Errorf("invalid callsign character %q", character)
		}
	}
	ssid := 0
	if len(parts) == 2 {
		if parts[1] == "" {
			return nil, errors.New("empty SSID")
		}
		for _, digit := range parts[1] {
			if digit < '0' || digit > '9' {
				return nil, errors.New("SSID must be a decimal number between 0 and 15")
			}
		}
		parsed, err := strconv.Atoi(parts[1])
		if err != nil || parsed < 0 || parsed > 15 {
			return nil, errors.New("SSID must be between 0 and 15")
		}
		ssid = parsed
	}

	field := make([]byte, 7)
	for index := 0; index < 6; index++ {
		character := byte(' ')
		if index < len(base) {
			character = base[index]
		}
		field[index] = character << 1
	}
	field[6] = 0x60 | byte(ssid<<1)
	if repeated {
		field[6] |= 0x80
	}
	if end {
		field[6] |= 1
	}
	return field, nil
}

// isAX25CallsignCharacter reports whether character is allowed in an AX.25 callsign.
func isAX25CallsignCharacter(character rune) bool {
	return character >= 'A' && character <= 'Z' || character >= '0' && character <= '9'
}

// ax25OutputPath builds the AX.25 digipeater path from common's public path,
// omitting TCPIP/TCPXX entries, which are not AX.25 digipeaters.
func ax25OutputPath(_ packetmodel.Packet, common *packetmodel.Header) []string {
	path := common.Path
	if common.QConstruct != "" && len(path) > 0 {
		path = path[:len(path)-1]
	}
	result := make([]string, 0, len(path))
	for _, entry := range path {
		upper := strings.ToUpper(strings.TrimSuffix(entry, "*"))
		if upper == "TCPIP" || upper == "TCPXX" {
			break
		}
		result = append(result, entry)
	}
	return result
}
