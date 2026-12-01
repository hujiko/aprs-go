package tnc2

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var maidenheadPattern = regexp.MustCompile(`(?i)^([A-R]{2}[0-9]{2}(?:[A-X]{2})?)`)

// decodeStatus parses a status information field, including optional frequency,
// timestamp, Maidenhead locator, symbol, beam heading, and ERP fields.
func decodeStatus(base packetBase, info string) *statusPacket {
	status := &statusPacket{Base: base, Status: strings.TrimPrefix(info, ">")}
	if len(status.Status) >= 7 && status.Status[6] == 'z' {
		if stamp, _, err := parseTimestamp(status.Status[:7]); err == nil {
			status.Timestamp = &stamp
			status.Status = status.Status[7:]
		}
	} else if match := maidenheadPattern.FindStringSubmatch(status.Status); match != nil {
		locator := match[1]
		if len(status.Status) >= len(locator)+2 {
			status.Maidenhead = strings.ToUpper(locator)
			status.SymbolTable = status.Status[len(locator) : len(locator)+1]
			status.SymbolID = status.Status[len(locator)+1 : len(locator)+2]
			status.Status = status.Status[len(locator)+2:]
		}
	}
	if index := strings.Index(status.Status, "^"); index >= 0 && len(status.Status) >= index+3 {
		heading, okH := decodeStatusHeading(status.Status[index+1])
		_, okP := decodeERP(status.Status[index+2])
		if okH && okP {
			status.BeamHeading = &heading
			status.ERPCode = status.Status[index+2]
			status.HeadingBeforeStatus = true
			status.Status = strings.TrimRight(status.Status[:index], " ") + status.Status[index+3:]
		}
	}
	return status
}

// decodeStatusHeading decodes an APRS status heading character into degrees.
// It returns false when code is outside the supported digit and uppercase-letter ranges.
func decodeStatusHeading(code byte) (int, bool) {
	switch {
	case code >= '0' && code <= '9':
		return int(code-'0') * 10, true
	case code >= 'A' && code <= 'Z':
		return (int(code-'A') + 10) * 10, true
	default:
		return 0, false
	}
}

var erpValues = []int{10, 40, 90, 160, 250, 360, 490, 640, 810, 1000, 1210, 1440, 1690, 1960, 2250, 2560, 2890, 3240, 3610, 4000, 4410, 4840, 5290, 5760, 6250, 6760, 7290}

// decodeERP maps an APRS ERP code to its watt value. It returns false for codes
// that do not identify one of the supported ERP values.
func decodeERP(code byte) (int, bool) {
	index := -1
	switch {
	case code >= '1' && code <= '9':
		index = int(code - '1')
	case code >= ':' && code <= '@':
		index = int(code-':') + 9
	case code >= 'A' && code <= 'K':
		index = int(code-'A') + 16
	}
	if index < 0 || index >= len(erpValues) {
		return 0, false
	}
	return erpValues[index], true
}

// encodeStatusHeading encodes a heading in degrees as the APRS status heading
// character, clamping the value to the representable range.
func encodeStatusHeading(degrees int) byte {
	if degrees < 100 {
		return byte('0' + clamp(degrees/10, 0, 9))
	}
	return byte('A' + clamp(degrees/10-10, 0, 25))
}

// parseTimestamp parses a seven-character APRS timestamp in UTC. It returns the
// timestamp, its format marker ('z', '/', or 'h'), and an error for malformed,
// unsupported, or out-of-range values.
func parseTimestamp(timestampText string) (time.Time, byte, error) {
	return parseTimestampAt(timestampText, time.Now().UTC())
}

func parseTimestampAt(timestampText string, now time.Time) (time.Time, byte, error) {
	if len(timestampText) != 7 {
		return time.Time{}, 0, errors.New("aprs: invalid timestamp")
	}
	typ := timestampText[6]
	if typ != 'z' && typ != '/' && typ != 'h' {
		return time.Time{}, typ, errors.New("aprs: unsupported timestamp type")
	}
	parse2 := func(part string) (int, error) { return strconv.Atoi(part) }
	now = now.UTC()
	year, month, day := now.Date()
	var hour, minute, second int
	var err error
	if typ == 'h' {
		if hour, err = parse2(timestampText[:2]); err == nil {
			minute, err = parse2(timestampText[2:4])
		}
		if err == nil {
			second, err = parse2(timestampText[4:6])
		}
	} else {
		if day, err = parse2(timestampText[:2]); err == nil {
			hour, err = parse2(timestampText[2:4])
		}
		if err == nil {
			minute, err = parse2(timestampText[4:6])
		}
	}
	if err != nil {
		return time.Time{}, typ, fmt.Errorf("aprs: invalid timestamp: %w", err)
	}
	if typ == 'h' {
		if hour > 23 || minute > 59 || second > 59 {
			return time.Time{}, typ, errors.New("aprs: timestamp time is out of range")
		}
	} else if day < 1 || day > 31 || hour > 23 || minute > 59 {
		return time.Time{}, typ, errors.New("aprs: timestamp date or time is out of range")
	}
	if typ == 'h' {
		return time.Date(year, month, day, hour, minute, second, 0, time.UTC), typ, nil
	}
	for monthOffset := 0; monthOffset < 12; monthOffset++ {
		monthStart := time.Date(year, month-time.Month(monthOffset), 1, 0, 0, 0, 0, time.UTC)
		daysInMonth := time.Date(monthStart.Year(), monthStart.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > daysInMonth {
			continue
		}
		timestamp := time.Date(monthStart.Year(), monthStart.Month(), day, hour, minute, 0, 0, time.UTC)
		if !timestamp.After(now.Add(24 * time.Hour)) {
			return timestamp, typ, nil
		}
	}
	return time.Time{}, typ, errors.New("aprs: timestamp date or time is out of range")
}
