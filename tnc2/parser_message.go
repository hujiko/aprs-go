package tnc2

import (
	"errors"
	"strconv"
	"strings"
)

// decodeObject parses an APRS object information field into packet, including its
// name, live/killed state, timestamp, position, and comment. It returns an error
// when the required fields are invalid.
func decodeObject(packet *objectPacket, info string) error {
	if len(info) < 10 {
		return errors.New("aprs: object packet is too short")
	}
	marker := objectMarkerIndex(info)
	if marker < 0 || len(info) < marker+8 {
		return errors.New("aprs: object marker or timestamp is missing")
	}
	packet.Name = strings.TrimSpace(info[1:marker])
	packet.Alive = info[marker] == '*'
	stamp, typ, err := parseTimestamp(info[marker+1 : marker+8])
	if err != nil {
		return err
	}
	packet.Timestamp, packet.TimestampType = &stamp, string(typ)
	if err := decodePositionPayload(&packet.Position, info[marker+8:]); err != nil {
		return err
	}
	return nil
}

func objectMarkerIndex(info string) int {
	if len(info) > 10 && (info[10] == '*' || info[10] == '_') {
		return 10
	}
	for index := 1; index < 10 && index < len(info); index++ {
		if info[index] == '*' || info[index] == '_' {
			return index
		}
	}
	return -1
}

// decodeMessage extracts the addressee, text, and optional message number from
// an APRS message information field and stores them in packet.
func decodeMessage(packet *messagePacket, info string) {
	if len(info) < 12 {
		packet.Text = strings.TrimPrefix(info, ":")
		return
	}
	packet.Addressee = strings.TrimSpace(info[1:10])
	text := info[11:]
	if number := strings.LastIndex(text, "{"); number >= 0 {
		packet.Text, packet.MessageID = text[:number], text[number+1:]
	} else {
		packet.Text = text
	}
	if strings.HasPrefix(packet.Text, "ack") {
		packet.Ack = strings.TrimPrefix(packet.Text, "ack")
		packet.Text = ""
	}
	if strings.HasPrefix(packet.Text, "rej") {
		packet.Reject = strings.TrimPrefix(packet.Text, "rej")
		packet.Text = ""
	}
}

// decodeStationCapabilities parses the capability list following '<' in info
// and returns it with base's common packet fields.
func decodeStationCapabilities(base packetBase, info string) *stationCapabilityPacket {
	packet := &stationCapabilityPacket{Base: base}
	for _, entry := range strings.FieldsFunc(strings.TrimPrefix(info, "<"), func(runeValue rune) bool { return runeValue == ',' || runeValue == ';' || runeValue == ' ' }) {
		name, value, ok := strings.Cut(entry, "=")
		if !ok {
			name, value, ok = strings.Cut(entry, ":")
		}
		if !ok {
			name, value = entry, ""
		}
		packet.Entries = append(packet.Entries, capabilityEntry{Name: name, Value: value})
	}
	return packet
}

// parseFrequency finds a supported frequency and optional tone or offset in text.
// It returns nil when no valid frequency option is present.
func parseFrequency(text string) *frequencyData {
	match := frequencyPattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	mhz, _ := strconv.ParseFloat(match[1], 64)
	data := &frequencyData{MHz: mhz}
	remainder := text[frequencyPattern.FindStringIndex(text)[1]:]
	for _, token := range strings.Fields(remainder) {
		if token == "Toff" || token == "toff" {
			data.ToneKind = "off"
			continue
		}
		if token == "1750" || token == "l750" {
			number := 1750
			data.ToneBurstHz = &number
			if token == "l750" {
				data.Bandwidth = "narrow"
			} else {
				data.Bandwidth = "wide"
			}
			continue
		}
		if len(token) == 4 && strings.ContainsRune("TtCD", rune(token[0])) {
			if number, err := strconv.Atoi(token[1:]); err == nil {
				switch token[0] {
				case 'T', 't':
					data.ToneHz = &number
					data.ToneKind = "PL"
					if token[0] == 't' {
						data.Bandwidth = "narrow"
					}
				case 'C':
					data.ToneHz = &number
					data.ToneKind = "CTCSS"
				case 'D':
					data.DCSCode = &number
					if data.ToneHz == nil {
						data.ToneKind = "DCS"
					}
				}
				continue
			}
		}
		if len(token) >= 2 && (token[0] == '+' || token[0] == '-') {
			if number, err := strconv.Atoi(token[1:]); err == nil {
				if token[0] == '-' {
					number = -number
				}
				data.OffsetKHz = intPtr(number * 10)
				continue
			}
		}
		if len(token) >= 3 && strings.ContainsRune("RrEW", rune(token[0])) {
			unit := token[len(token)-1:]
			if unit == "m" || unit == "k" {
				if number, err := strconv.Atoi(token[1 : len(token)-1]); err == nil {
					direction := ""
					if token[0] == 'E' || token[0] == 'W' {
						direction = token[:1]
					}
					frequencyRange := frequencyRange{Value: number, Unit: unit, Direction: direction}
					data.Ranges = append(data.Ranges, frequencyRange)
					continue
				}
			}
		}
		if frequencyBandwidthPattern.MatchString(token) {
			data.Bandwidth = token
		}
	}
	return data
}

// formatFrequency formats structured frequency and option fields.
func formatFrequency(frequency *frequencyData) string { return encodeFrequencyData(frequency) }
