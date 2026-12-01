package tnc2

import (
	"fmt"
	"math"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func encodeMicE(packet *packetmodel.MICEPacket) string {
	dti := byte(packetmodel.DTIMicE[0])
	switch packet.DataTypeID {
	case packetmodel.DataTypeID("\x1c"), packetmodel.DataTypeID("\x1d"), packetmodel.DTIMicE, packetmodel.DTIMicEOld:
		dti = packet.DataTypeID[0]
	}
	longitude := math.Abs(packet.Longitude)
	degrees := int(longitude)
	longitudeMinutes := (longitude - float64(degrees)) * 60
	wholeMinutes := int(longitudeMinutes)
	hundredths := int(math.Round((longitudeMinutes - float64(wholeMinutes)) * 100))
	digit := degrees
	if degrees <= 9 {
		digit += 190
	} else if degrees >= 100 && degrees <= 109 {
		digit -= 20
	} else if degrees >= 110 {
		digit -= 100
	}
	degreesByte := byte(digit + 28)
	encodedMinutes := wholeMinutes
	if encodedMinutes <= 9 {
		encodedMinutes += 60
	}
	minutesByte, hundredthsByte := byte(encodedMinutes+28), byte(hundredths+28)
	speed := int(math.Round(packet.Speed))
	speedTens, speedUnits := speed/10, speed%10
	if speedTens >= 80 {
		speedTens -= 80
	}
	speedByte := byte(speedTens + 28)
	course := packet.Course
	dcByte := byte((course/100 + 4 + speedUnits*10) + 28)
	seByte := byte(course%100 + 28)
	info := []byte{dti, degreesByte, minutesByte, hundredthsByte, speedByte, dcByte, seByte, '>', '/'}
	if packet.SymbolID != "" {
		info[7] = packet.SymbolID[0]
	}
	if packet.SymbolTable != "" {
		info[8] = packet.SymbolTable[0]
	}
	info = append(info, encodeMicEStatus(packet)...)
	return string(info)
}

func encodeMicEDestination(packet *packetmodel.MICEPacket) string {
	latitude := math.Abs(packet.Latitude)
	degrees := int(latitude)
	minutes := (latitude - float64(degrees)) * 60
	wholeMinutes := int(minutes)
	hundredths := int(math.Round((minutes - float64(wholeMinutes)) * 100))
	if hundredths >= 100 {
		wholeMinutes++
		hundredths = 0
	}
	digits := fmt.Appendf(nil, "%02d%02d%02d", degrees, wholeMinutes, hundredths)
	if packet.Ambiguity >= 1 {
		digits[5] = ' '
	}
	if packet.Ambiguity >= 2 {
		digits[4] = ' '
	}
	if packet.Ambiguity >= 3 {
		digits[3] = ' '
	}
	if packet.Ambiguity >= 4 {
		digits[2] = ' '
	}
	messageBits, messageKinds := micEMessageEncoding(packet.MessageCode)
	address := make([]byte, 6)
	for index := 0; index < 3; index++ {
		address[index] = encodeMicELatChar(digits[index], messageBits[index], messageKinds[index])
	}
	address[3] = encodeMicEFlagChar(digits[3], packet.Latitude >= 0)
	address[4] = encodeMicEFlagChar(digits[4], math.Abs(packet.Longitude) >= 100)
	address[5] = encodeMicEFlagChar(digits[5], packet.Longitude < 0)
	return string(address)
}

func micEMessageEncoding(code string) ([3]byte, [3]byte) {
	var bits, kinds [3]byte
	if code == "Unknown" {
		return [3]byte{1, 0, 1}, [3]byte{1, 0, 2}
	}
	if len(code) < 2 {
		return bits, kinds
	}
	switch code[0] {
	case 'M':
		kinds = [3]byte{2, 2, 2}
	case 'C':
		kinds = [3]byte{1, 1, 1}
	default:
		return bits, kinds
	}
	var number int
	if _, err := fmt.Sscanf(code[1:2], "%d", &number); err != nil || number < 0 || number > 6 {
		return [3]byte{}, [3]byte{}
	}
	patterns := [...]int{7, 6, 5, 4, 3, 2, 1}
	for index := range bits {
		bits[index] = byte((patterns[number] >> (2 - index)) & 1)
	}
	return bits, kinds
}

func encodeMicELatChar(digit byte, bit, kind byte) byte {
	if digit == ' ' {
		switch {
		case bit == 0:
			return 'L'
		case kind == 1:
			return 'K'
		default:
			return 'Z'
		}
	}
	if bit == 1 && kind == 1 {
		return 'A' + digit - '0'
	}
	if bit == 1 && kind == 2 {
		return 'P' + digit - '0'
	}
	return digit
}

func encodeMicEFlagChar(digit byte, flag bool) byte {
	if digit == ' ' {
		if flag {
			return 'Z'
		}
		return 'L'
	}
	if flag {
		return 'P' + digit - '0'
	}
	return digit
}

func encodeMicEStatus(packet *packetmodel.MICEPacket) string {
	if len(packet.Telemetry) > 0 {
		if packet.TelemetryBinary && len(packet.Telemetry) == 5 {
			telemetry := []byte{0x1d}
			for _, value := range packet.Telemetry {
				telemetry = append(telemetry, byte(clamp(value, 0, 255)))
			}
			return string(telemetry)
		}
		count := 5
		flag := byte('\'')
		if len(packet.Telemetry) == 2 {
			count, flag = 2, '`'
		}
		telemetry := []byte{flag}
		for index := 0; index < count; index++ {
			value := 0
			if index < len(packet.Telemetry) {
				value = packet.Telemetry[index]
			}
			telemetry = append(telemetry, fmt.Sprintf("%02X", clamp(value, 0, 255))...)
		}
		return string(telemetry)
	}
	status := packet.Status
	if packet.Maidenhead != "" {
		table, symbol := packet.MaidenheadSymbolTable, packet.MaidenheadSymbolID
		if table == "" {
			table = packet.SymbolTable
		}
		if symbol == "" {
			symbol = packet.SymbolID
		}
		status = strings.ToUpper(packet.Maidenhead) + table + symbol + status
	}
	if packet.Altitude != 0 || packet.AltitudeTerminator != 0 {
		terminator := packet.AltitudeTerminator
		if terminator != '}' && terminator != ']' {
			terminator = '}'
		}
		status += encodeBase91(packet.Altitude+10000, 3) + string(terminator)
	}
	if packet.TypeCode != "" {
		status = packet.TypeCode + status
	}
	if packet.ManufacturerCode != "" {
		status += packet.ManufacturerCode + packet.VersionCode
	} else if (packet.TypeCode == ">" || packet.TypeCode == "]") && (packet.VersionCode == "=" || packet.VersionCode == "^") {
		status += packet.VersionCode
	}
	return status
}
