package tnc2

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var areaDescriptorPattern = regexp.MustCompile(`([0-9])([0-9]{2})/([0-9A-Fa-f])([0-9]{2})`)

var frequencyPattern = regexp.MustCompile(`([0-9]{3}\.[0-9]{2,3})\s*MHz`)

var frequencyBandwidthPattern = regexp.MustCompile(`(?i)^B(?:WIDE|NARROW|[0-9]+(?:\.[0-9]+)?k?)$`)

var daoPattern = regexp.MustCompile(`!([A-Za-z0-9])(.{2})!`)

var stormTypePattern = regexp.MustCompile(`/((?:TS)|(?:HC)|(?:TD))`)

var stormNumberPattern = regexp.MustCompile(`/([0-9]{3})`)

var stormPressurePattern = regexp.MustCompile(`/([0-9]{4})`)

// decodePosition parses an APRS position information field into packet, including its
// timestamp, coordinates, symbol, extensions, and comment. It returns an error
// when required position fields are malformed.
func decodePosition(packet *positionPacket, info string) error {
	data := info[1:]
	if info[0] == '/' || info[0] == '@' {
		if len(data) < 7 {
			return errors.New("aprs: timestamped position is too short")
		}
		stamp, typ, err := parsePositionTimestamp(data[:7])
		if err != nil {
			return err
		}
		packet.Timestamp, packet.TimestampType = &stamp, string(typ)
		data = data[7:]
	}
	return decodePositionPayload(packet, data)
}

// parsePositionTimestamp accepts the standard APRS timestamp forms and a
// common legacy variant that uses a z suffix for HHMMSS. The legacy form is
// considered only when the standard DDHHMMz interpretation is invalid, and
// is returned as an HMS timestamp so marshaling uses the standard h suffix.
func parsePositionTimestamp(value string) (time.Time, byte, error) {
	stamp, typ, err := parseTimestamp(value)
	if err == nil || len(value) != 7 || value[6] != 'z' {
		return stamp, typ, err
	}
	hour, hourErr := strconv.Atoi(value[:2])
	minute, minuteErr := strconv.Atoi(value[2:4])
	second, secondErr := strconv.Atoi(value[4:6])
	if hourErr != nil || minuteErr != nil || secondErr != nil || hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, typ, err
	}
	now := time.Now().UTC()
	year, month, day := now.Date()
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC), 'h', nil
}

// decodePositionPayload parses position payload fields without changing packet
// header or timestamp data in nested item and object positions.
func decodePositionPayload(packet *positionPacket, data string) error {
	if len(data) >= 19 && looksLikeUncompressed(data[:19]) {
		lat, ambiguity, err := parseLatitude(data[:8])
		if err != nil {
			return err
		}
		lon, err := parseLongitude(data[9:18])
		if err != nil {
			return err
		}
		packet.Latitude, packet.Longitude, packet.Ambiguity = lat, lon, ambiguity
		if strings.ContainsAny(data[:19], "Vv") {
			packet.AmbiguityMarker = 'V'
		}
		packet.SymbolTable, packet.SymbolID = data[8:9], data[18:19]
		packet.Compressed = false
		parsePositionExtensions(packet, data[19:])
		return nil
	}
	if len(data) < 13 {
		return errors.New("aprs: position payload is too short")
	}
	if err := decodeCompressed(packet, data[:13]); err != nil {
		return err
	}
	packet.SymbolTable, packet.SymbolID = data[:1], data[9:10]
	if packet.Compressed {
		packet.Comment = decodeCompressedComment(packet, data[13:])
		return nil
	}
	parsePositionExtensions(packet, data[13:])
	return nil
}

func decodeCompressedComment(packet *positionPacket, comment string) string {
	index := strings.Index(comment, "/A=")
	if index < 0 || len(comment) < index+9 || !allDigits(comment[index+3:index+9]) {
		return comment
	}
	packet.Altitude, _ = strconv.Atoi(comment[index+3 : index+9])
	packet.HasAltitude = true
	return comment[:index] + comment[index+9:]
}

// looksLikeUncompressed reports whether input begins with the fixed-width coordinate
// and symbol fields used by an uncompressed APRS position.
func looksLikeUncompressed(input string) bool {
	if len(input) < 19 || input[4] != '.' || input[14] != '.' ||
		!strings.ContainsRune("NnSs", rune(input[7])) || !strings.ContainsRune("EeWw", rune(input[17])) {
		return false
	}
	return isUncompressedCoordinate(input[:7]) && isUncompressedCoordinate(input[9:17])
}

func isUncompressedCoordinate(value string) bool {
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character == '.' || character == ' ' || character == 'V' || character == 'v' {
			continue
		}
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

// parseLatitude decodes an APRS latitude field and returns its degrees, ambiguity
// level, and an error when the field is invalid.
func parseLatitude(latitudeText string) (float64, int, error) {
	if len(latitudeText) != 8 {
		return 0, 0, errors.New("aprs: invalid latitude length")
	}
	if latitudeText[4] != '.' || !strings.ContainsRune("NnSs", rune(latitudeText[7])) {
		return 0, 0, errors.New("aprs: invalid latitude")
	}
	ambiguity := strings.Count(latitudeText[:7], " ") + strings.Count(strings.ToUpper(latitudeText[:7]), "V")
	normalized := latitudeText[:7]
	if ambiguity > 0 {
		normalized = strings.NewReplacer(" ", "0", "V", "0", "v", "0").Replace(normalized)
	}
	if !isDecimalDigits(normalized[:4]) || !isDecimalDigits(normalized[5:7]) {
		return 0, 0, errors.New("aprs: invalid latitude")
	}
	deg, e1 := strconv.Atoi(normalized[:2])
	min, e2 := strconv.ParseFloat(normalized[2:4]+normalized[5:7], 64)
	if e1 != nil || e2 != nil || min >= 6000 || deg > 90 || deg == 90 && min != 0 {
		return 0, 0, errors.New("aprs: invalid latitude")
	}
	value := float64(deg) + min/6000
	if latitudeText[7] == 'S' || latitudeText[7] == 's' {
		value = -value
	}
	return value, ambiguity, nil
}

// parseLongitude decodes an APRS longitude field and returns an error when its
// degrees, minutes, hemisphere, or ambiguity markers are invalid.
func parseLongitude(longitudeText string) (float64, error) {
	if len(longitudeText) != 9 {
		return 0, errors.New("aprs: invalid longitude length")
	}
	if longitudeText[5] != '.' || !strings.ContainsRune("EeWw", rune(longitudeText[8])) {
		return 0, errors.New("aprs: invalid longitude")
	}
	degrees := strings.NewReplacer(" ", "0", "V", "0", "v", "0").Replace(longitudeText[:3])
	minutes := strings.NewReplacer(" ", "0", "V", "0", "v", "0").Replace(longitudeText[3:5] + longitudeText[6:8])
	if !isDecimalDigits(degrees) || !isDecimalDigits(minutes) {
		return 0, errors.New("aprs: invalid longitude")
	}
	deg, e1 := strconv.Atoi(degrees)
	min, e2 := strconv.ParseFloat(minutes, 64)
	if e1 != nil || e2 != nil || min >= 6000 || deg > 180 || deg == 180 && min != 0 {
		return 0, errors.New("aprs: invalid longitude")
	}
	value := float64(deg) + min/6000
	if longitudeText[8] == 'W' || longitudeText[8] == 'w' {
		value = -value
	}
	return value, nil
}

func isDecimalDigits(value string) bool {
	if value == "" {
		return false
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

// parsePositionExtensions decodes recognized course, speed, altitude, radio,
// and weather extensions from extensions and stores them in packet.
func parsePositionExtensions(packet *positionPacket, extensions string) {
	if packet.SymbolID == "_" {
		if unitMarker := strings.IndexByte(extensions, 'w'); unitMarker >= 0 {
			packet.WeatherSoftware, packet.WeatherUnit = parseWeatherSuffix(extensions[unitMarker+1:])
			extensions = extensions[:unitMarker]
		}
		weather, unparsed := parseWeatherData(extensions)
		packet.Weather = weather
		if unparsed != "" {
			packet.Comment = unparsed
		}
		return
	}
	if packet.SymbolID == "l" {
		if match := areaDescriptorPattern.FindStringSubmatchIndex(extensions); match != nil && match[0] == 0 {
			packet.AreaObject = newAreaDescriptor(extensions[match[2]], extensions[match[4]:match[5]], extensions[match[6]], extensions[match[8]:match[9]])
			extensions = extensions[match[1]:]
		}
	}
	if packet.AreaObject == nil && len(extensions) >= 7 && extensions[3] == '/' {
		packet.Course, _ = strconv.Atoi(extensions[:3])
		packet.Speed, _ = strconv.ParseFloat(extensions[4:7], 64)
		extensions = extensions[7:]
	}
	if packet.SymbolTable == "/" && packet.SymbolID == `\` && len(extensions) >= 8 && extensions[0] == '/' && extensions[4] == '/' {
		packet.Bearing, _ = strconv.Atoi(extensions[1:4])
		packet.Number, _ = strconv.ParseFloat(extensions[5:6], 64)
		packet.DfRange, _ = strconv.Atoi(extensions[6:7])
		packet.Quality, _ = strconv.Atoi(extensions[7:8])
		extensions = extensions[8:]
	}
	if index := strings.Index(extensions, "/A="); index >= 0 && len(extensions) >= index+9 {
		packet.Altitude, _ = strconv.Atoi(extensions[index+3 : index+9])
		packet.HasAltitude = true
		extensions = extensions[:index] + extensions[index+9:]
	}
	for _, extension := range []string{"PHG", "RNG", "DFS"} {
		if index := strings.Index(extensions, extension); index >= 0 && len(extensions) >= index+7 {
			value := extensions[index+3 : index+7]
			switch extension {
			case "PHG":
				packet.Power, _ = strconv.Atoi(value[:1])
				packet.Height, _ = strconv.Atoi(value[1:2])
				packet.Gain, _ = strconv.Atoi(value[2:3])
				packet.Directivity, _ = strconv.Atoi(value[3:4])
			case "RNG":
				packet.RadioRange, _ = strconv.Atoi(value)
			case "DFS":
				packet.Strength, _ = strconv.Atoi(value[:1])
				packet.Height, _ = strconv.Atoi(value[1:2])
				packet.Gain, _ = strconv.Atoi(value[2:3])
				packet.Directivity, _ = strconv.Atoi(value[3:4])
			}
			extensions = extensions[:index] + extensions[index+7:]
			break
		}
	}
	packet.Comment = decodePositionComment(packet, extensions)
}

// decodePositionComment extracts recognized DAO, storm, and weather metadata
// from comment into packet, returning the remaining user comment.
func decodePositionComment(packet *positionPacket, comment string) string {
	if match := frequencyPattern.FindStringSubmatchIndex(comment); match != nil {
		frequencyMHz, _ := strconv.ParseFloat(comment[match[2]:match[3]], 64)
		before := comment[:match[0]]
		after := comment[match[1]:]
		trimmedAfter := strings.TrimLeft(after, " \t")
		optionPrefix := len(after) - len(trimmedAfter)
		var options []string
		optionEnd := 0
		for offset := 0; offset < len(trimmedAfter); {
			wordEnd := offset
			for wordEnd < len(trimmedAfter) && trimmedAfter[wordEnd] != ' ' && trimmedAfter[wordEnd] != '\t' {
				wordEnd++
			}
			word := trimmedAfter[offset:wordEnd]
			if isFrequencyOption(word) {
				options = append(options, word)
				optionEnd = wordEnd
				offset = wordEnd
				for offset < len(trimmedAfter) && (trimmedAfter[offset] == ' ' || trimmedAfter[offset] == '\t') {
					offset++
				}
				continue
			}
			break
		}
		frequencyOptions := strings.Join(options, " ")
		if len(options) > 0 {
			after = after[optionPrefix+optionEnd:]
		}
		comment = before + after
		packet.Frequency = parseFrequency(fmt.Sprintf("%.3fMHz %s", frequencyMHz, frequencyOptions))
	}
	if storm, remainder := parseStormData(comment); storm != nil {
		packet.Storm, comment = storm, remainder
	}
	if match := daoPattern.FindStringSubmatchIndex(comment); match != nil {
		datum, latitude, longitude := comment[match[2]], comment[match[4]], comment[match[5]-1]
		if datum >= 33 && datum <= 126 && latitude >= 33 && latitude <= 126 && longitude >= 33 && longitude <= 126 {
			dao := &daoExtension{Datum: datum, LatitudePrecision: latitude, LongitudePrecision: longitude, Base91: datum >= 'a' && datum <= 'z'}
			packet.DAO = dao
			comment = comment[:match[0]] + comment[match[1]:]
		}
	}
	return comment
}

// isFrequencyOption reports whether value has the syntax of an APRS frequency option.
func isFrequencyOption(value string) bool {
	if len(value) == 4 && strings.ContainsRune("TtCD", rune(value[0])) {
		_, err := strconv.Atoi(value[1:])
		return err == nil
	}
	if value == "Toff" || value == "toff" || value == "1750" || value == "l750" {
		return true
	}
	if frequencyBandwidthPattern.MatchString(value) {
		return true
	}
	if len(value) == 4 && (value[0] == '+' || value[0] == '-') {
		_, err := strconv.Atoi(value[1:])
		return err == nil
	}
	if len(value) >= 3 && strings.ContainsRune("RrEW", rune(value[0])) {
		last := value[len(value)-1]
		_, err := strconv.Atoi(value[1 : len(value)-1])
		return err == nil && (last == 'm' || last == 'k')
	}
	return false
}

// newAreaDescriptor constructs an area descriptor from its shape, coordinates,
// color, and optional extension text, returning nil for an invalid shape.
func newAreaDescriptor(shape byte, yCoordinate string, color byte, xCoordinate string) *areaObjectDescriptor {
	return &areaObjectDescriptor{Shape: shape, YOffset: yCoordinate, FillColor: color, XOffset: xCoordinate}
}

// parseStormData extracts a supported storm-data marker and values from comment.
// It returns the parsed storm fields and the remaining comment text.
func parseStormData(comment string) (*stormData, string) {
	stormData := &stormData{}
	if match := stormTypePattern.FindStringSubmatchIndex(comment); match != nil {
		stormData.Type = comment[match[2]:match[3]]
	}
	if match := stormPressurePattern.FindStringSubmatchIndex(comment); match != nil {
		stormData.PressureHectopascals = intPtr(parseInt(comment[match[2]:match[3]]))
		comment = comment[:match[0]] + comment[match[1]:]
	}
	for _, spec := range []struct {
		marker byte
		target **int
	}{{'^', &stormData.GustKnots}, {'>', &stormData.HurricaneRadiusNM}, {'&', &stormData.TropicalStormRadiusNM}, {'%', &stormData.GaleRadiusNM}} {
		pattern := regexp.MustCompile(regexp.QuoteMeta(string(spec.marker)) + `([0-9]{3})`)
		if match := pattern.FindStringSubmatchIndex(comment); match != nil {
			*spec.target = intPtr(parseInt(comment[match[2]:match[3]]))
			comment = comment[:match[0]] + comment[match[1]:]
		}
	}
	if match := stormNumberPattern.FindStringSubmatchIndex(comment); match != nil {
		stormData.SustainedWindKnots = intPtr(parseInt(comment[match[2]:match[3]]))
		comment = comment[:match[0]] + comment[match[1]:]
	}
	if stormData.Type == "" && stormData.SustainedWindKnots == nil && stormData.GustKnots == nil && stormData.PressureHectopascals == nil && stormData.HurricaneRadiusNM == nil && stormData.TropicalStormRadiusNM == nil && stormData.GaleRadiusNM == nil {
		return nil, comment
	}
	if stormData.Type != "" {
		comment = strings.ReplaceAll(comment, "/"+stormData.Type, "")
	}
	return stormData, comment
}

func encodePosition(packet *positionPacket, identifier packetDataTypeID) string {
	if packet == nil {
		return ""
	}
	return formatPositionPayload(packet, identifier, packet.Timestamp, packet.TimestampType)
}

// applyAmbiguity replaces the least significant latitude digits with spaces to
// represent the requested APRS position ambiguity level.
func applyAmbiguity(lat []byte, ambiguity int, markers ...byte) {
	marker := byte(' ')
	if len(markers) > 0 {
		marker = markers[0]
	}
	if marker != 'V' && marker != 'v' {
		marker = ' '
	}
	switch clamp(ambiguity, 0, 4) {
	case 1:
		lat[6] = marker
	case 2:
		lat[5], lat[6] = marker, marker
	case 3:
		lat[3], lat[5], lat[6] = marker, marker, marker
	case 4:
		lat[2], lat[3], lat[5], lat[6] = marker, marker, marker, marker
	}
}

// applyLongitudeAmbiguity replaces the least significant longitude digits with
// the same placeholder style used by the latitude field.
func applyLongitudeAmbiguity(longitude []byte, ambiguity int, marker byte) {
	if marker != 'V' && marker != 'v' {
		marker = ' '
	}
	switch clamp(ambiguity, 0, 4) {
	case 1:
		longitude[7] = marker
	case 2:
		longitude[6], longitude[7] = marker, marker
	case 3:
		longitude[4], longitude[6], longitude[7] = marker, marker, marker
	case 4:
		longitude[3], longitude[4], longitude[6], longitude[7] = marker, marker, marker, marker
	}
}
