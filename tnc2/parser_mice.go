package tnc2

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// decodeMicE decodes the Mic-E destination and information field in packet, populating
// its position, status, telemetry, and device metadata. It returns an error when
// the address or encoded payload is invalid.
func decodeMicE(packet *micePacket, info string) error {
	if len(packet.Destination) < 6 || len(info) < 9 {
		return errors.New("aprs: Mic-E packet is too short")
	}
	address := packet.Destination[:6]
	digits := make([]byte, 6)
	messageBits := [3]byte{}
	messageKinds := [3]byte{}
	for index := 0; index < 6; index++ {
		digit, blank, kind, err := decodeMicEAddressChar(address[index])
		if err != nil {
			return err
		}
		if blank {
			digits[index] = ' '
			packet.Ambiguity++
		} else {
			digits[index] = byte('0' + digit)
		}
		if index < 3 {
			if kind != 0 {
				messageBits[index] = 1
			}
			messageKinds[index] = kind
		}
	}
	for index := 3; index < 6; index++ {
		if address[index] >= 'A' && address[index] <= 'K' {
			return errors.New("aprs: invalid Mic-E destination flag character")
		}
	}
	latDigits := strings.NewReplacer(" ", "0").Replace(string(digits))
	// decodeMicEAddressChar guarantees each byte is a decimal digit or blank.
	latDeg := int(latDigits[0]-'0')*10 + int(latDigits[1]-'0')
	latMin := int(latDigits[2]-'0')*10 + int(latDigits[3]-'0')
	latHundredths := int(latDigits[4]-'0')*10 + int(latDigits[5]-'0')
	packet.Latitude = float64(latDeg) + (float64(latMin)+float64(latHundredths)/100)/60
	if !micEFlag(address[3]) {
		packet.Latitude = -packet.Latitude
	}
	longitude, err := decodeMicELongitude(info[1:4], address[4], address[5])
	if err != nil {
		return err
	}
	packet.Longitude = longitude
	messageKind := byte(0)
	for _, kind := range messageKinds {
		if kind != 0 {
			if messageKind != 0 && kind != messageKind {
				messageKind = 3
				break
			}
			messageKind = kind
		}
	}
	bits := int(messageBits[0])<<2 | int(messageBits[1])<<1 | int(messageBits[2])
	switch messageKind {
	case 1:
		packet.MessageCode = fmt.Sprintf("C%d: Custom-%d", bits, bits)
	case 2:
		labels := []string{"Emergency", "M6: Priority", "M5: Special", "M4: Committed", "M3: Returning", "M2: In Service", "M1: En Route", "M0: Off Duty"}
		packet.MessageCode = labels[bits]
	case 3:
		packet.MessageCode = "Unknown"
	default:
		packet.MessageCode = "Emergency"
	}
	sp, dc, se := int(info[4])-28, int(info[5])-28, int(info[6])-28
	if sp >= 80 {
		sp -= 80
	}
	units := dc / 10
	courseHundreds := dc%10 - 4
	packet.Speed = float64(sp*10 + units)
	packet.Course = courseHundreds*100 + se
	if packet.Course >= 400 {
		packet.Course -= 400
	}
	packet.SymbolID, packet.SymbolTable = info[7:8], info[8:9]
	decodeMicEStatus(packet, info[9:])
	return nil
}

// decodeMicEStatus interprets Mic-E status bits and device information from data
// and stores the decoded values in packet.
func decodeMicEStatus(packet *micePacket, data string) {
	if len(data) > 0 {
		switch data[0] {
		case '`':
			if len(data) >= 5 {
				if values, ok := parseMicETelemetry(data[1:5]); ok {
					packet.Telemetry = values
					return
				}
			}
		case '\'':
			if len(data) >= 11 {
				if values, ok := parseMicETelemetry(data[1:11]); ok {
					packet.Telemetry = values
					return
				}
			}
		case 0x1d:
			if len(data) >= 6 {
				packet.TelemetryBinary = true
				for index := 1; index < 6; index++ {
					packet.Telemetry = append(packet.Telemetry, int(data[index]))
				}
				return
			}
		}
	}
	if len(data) > 0 && strings.ContainsRune(" >]`'T", rune(data[0])) {
		packet.TypeCode = data[:1]
		data = data[1:]
		if len(data) >= 2 {
			manufacturer, version := data[len(data)-2], data[len(data)-1]
			if isMicEManufacturer(manufacturer) {
				packet.ManufacturerCode, packet.VersionCode = string(manufacturer), string(version)
				data = data[:len(data)-2]
			}
		}
		if len(data) > 0 && (packet.TypeCode == ">" || packet.TypeCode == "]") {
			last := data[len(data)-1]
			if last == '=' || last == '^' {
				packet.VersionCode = string(last)
				data = data[:len(data)-1]
			}
		}
	}
	status := data
	if len(data) >= 4 && (data[len(data)-1] == '}' || data[len(data)-1] == ']') {
		if altitude, err := decodeMicEAltitude(data[len(data)-4 : len(data)-1]); err == nil {
			packet.Altitude = altitude
			packet.AltitudeTerminator = data[len(data)-1]
			status = data[:len(data)-4]
		}
	}
	trimmed := strings.TrimLeft(status, ">]")
	if match := maidenheadPattern.FindStringSubmatch(trimmed); len(match) == 2 && len(trimmed) >= len(match[1])+2 {
		packet.Maidenhead = strings.ToUpper(match[1])
		packet.MaidenheadSymbolTable = trimmed[len(match[1]) : len(match[1])+1]
		packet.MaidenheadSymbolID = trimmed[len(match[1])+1 : len(match[1])+2]
		packet.Status = trimmed[len(match[1])+2:]
	} else {
		packet.Status = status
	}
}

// isMicEManufacturer reports whether character encodes a recognized Mic-E manufacturer.
func isMicEManufacturer(character byte) bool {
	return strings.ContainsRune("_\"#$%)(01358X|:^*/\\~';-", rune(character))
}

// parseMicETelemetry decodes the telemetry digits in data and reports whether
// the payload contains a valid Mic-E telemetry sequence.
func parseMicETelemetry(data string) ([]int, bool) {
	values := make([]int, 0, len(data)/2)
	for index := 0; index+1 < len(data); index += 2 {
		value, err := strconv.ParseUint(data[index:index+2], 16, 8)
		if err != nil {
			return nil, false
		}
		values = append(values, int(value))
	}
	return values, true
}

// decodeMicEAddressChar maps one Mic-E destination character to its digit, blank
// flag, and message-kind bit. It returns an error for characters outside the encoding.
func decodeMicEAddressChar(character byte) (digit int, blank bool, messageKind byte, err error) {
	switch {
	case character >= '0' && character <= '9':
		return int(character - '0'), false, 0, nil
	case character >= 'A' && character <= 'J':
		return int(character - 'A'), false, 1, nil
	case character >= 'P' && character <= 'Y':
		return int(character - 'P'), false, 2, nil
	case character == 'K':
		return 0, true, 1, nil
	case character == 'L':
		return 0, true, 0, nil
	case character == 'Z':
		return 0, true, 2, nil
	default:
		return 0, false, 0, fmt.Errorf("aprs: invalid Mic-E destination character %q", character)
	}
}

// micEFlag reports whether character is in the Mic-E flag-character range P through Z.
func micEFlag(character byte) bool { return character >= 'P' && character <= 'Z' }

// decodeMicELongitude decodes the Mic-E longitude digits and applies its offset
// and hemisphere flags. It returns an error for malformed encoded values.
func decodeMicELongitude(encoded string, offsetFlag, westFlag byte) (float64, error) {
	degrees := int(encoded[0]) - 28
	if micEFlag(offsetFlag) {
		degrees += 100
	}
	if degrees >= 180 && degrees <= 189 {
		degrees -= 80
	} else if degrees >= 190 && degrees <= 199 {
		degrees -= 190
	}
	minutes := int(encoded[1]) - 28
	if minutes >= 60 {
		minutes -= 60
	}
	hundredths := int(encoded[2]) - 28
	if degrees < 0 || degrees > 180 || minutes < 0 || minutes >= 60 || hundredths < 0 || hundredths > 99 {
		return 0, errors.New("aprs: invalid Mic-E longitude")
	}
	value := float64(degrees) + (float64(minutes)+float64(hundredths)/100)/60
	if micEFlag(westFlag) {
		value = -value
	}
	return value, nil
}

// decodeMicEAltitude converts the three encoded Mic-E altitude characters to
// meters, returning an error when the field is malformed.
func decodeMicEAltitude(encoded string) (int, error) {
	value, err := base91(encoded)
	if err != nil {
		return 0, err
	}
	return value - 10000, nil
}
