package tnc2

import (
	"errors"
	"math"
)

// decodeCompressed parses compressed latitude, longitude, symbol, and optional
// extension data from encoded into packet. It returns an error when the fields are invalid.
func decodeCompressed(packet *positionPacket, encoded string) error {
	for _, character := range encoded[:10] {
		if character < 33 || character > 123 {
			return errors.New("aprs: invalid compressed position character")
		}
	}
	for _, character := range encoded[10:12] {
		if character != ' ' && (character < 33 || character > 123) {
			return errors.New("aprs: invalid compressed extension character")
		}
	}
	if encoded[12] < 33 || encoded[12] > 123 {
		return errors.New("aprs: invalid compressed type character")
	}
	// The character range was validated above, so these digit groups cannot
	// fail base91 decoding.
	lat := base91Value(encoded[1:5])
	lon := base91Value(encoded[5:9])
	packet.Latitude = 90 - float64(lat)/380926
	packet.Longitude = -180 + float64(lon)/190463
	packet.Compressed = true
	decodeCompressedExtensions(packet, encoded[10], encoded[11], encoded[12])
	return nil
}

// decodeCompressedExtensions interprets compressed course, speed, altitude, or
// radio range data from the three extension bytes and stores supported values in packet.
func decodeCompressedExtensions(packet *positionPacket, character, speed, typeByte byte) {
	ci, si := int(character-33), int(speed-33)
	compressionType := int(typeByte - 33)
	source := (compressionType >> 3) & 0x03
	switch source {
	case 1:
		packet.CompressionSource = "GLL"
	case 2:
		packet.CompressionSource = "GGA"
	case 3:
		packet.CompressionSource = "RMC"
	default:
		packet.CompressionSource = "OTHER"
	}
	if compressionType&0x20 != 0 {
		packet.CompressionFix = "CURRENT"
	} else {
		packet.CompressionFix = "OLD"
	}
	origins := [...]string{"COMPRESSED", "TNC_BTEXT", "SOFTWARE", "TBD", "KPC3", "PICO", "OTHER", "DIGIPEATER"}
	packet.CompressionOrigin = origins[compressionType&0x07]

	if character == ' ' {
		return
	}
	if packet.CompressionSource == "GGA" {
		packet.Altitude = int(math.Round(math.Pow(1.002, float64(ci*91+si))))
	} else if character == '{' {
		packet.RadioRange = int(math.Round(2 * math.Pow(1.08, float64(si))))
	} else if ci >= 0 && ci <= 89 && si >= 0 && si <= 90 {
		packet.Course = ci * 4
		packet.Speed = math.Pow(1.08, float64(si)) - 1
	}
}

// base91 converts a non-empty base-91 string to an integer, returning an error
// if any character falls outside the encoding alphabet.
func base91(encoded string) (int, error) {
	for _, character := range encoded {
		if character < 33 || character > 123 {
			return 0, errors.New("aprs: invalid base-91 digit")
		}
	}
	return base91Value(encoded), nil
}

// base91Value converts a base-91 string to an integer, assuming its characters
// have already been validated.
func base91Value(encoded string) int {
	value := 0
	for _, character := range encoded {
		value = value*91 + int(character-33)
	}
	return value
}

// encodeBase91 encodes value as a fixed-width base-91 string using the APRS alphabet.
func encodeBase91(value, width int) string {
	out := make([]byte, width)
	for index := width - 1; index >= 0; index-- {
		out[index] = byte(value%91) + 33
		value /= 91
	}
	return string(out)
}

// encodeCompressedExtensions formats compressed course/speed or range fields.
func encodeCompressedExtensions(packet *positionPacket) (string, byte) {
	return compressedExtensionFields(packet)
}

// clamp limits value to the inclusive interval from minimum to maximum.
func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
