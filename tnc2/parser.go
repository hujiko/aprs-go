package tnc2

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

// APRS-IS commonly carries station identifiers that are not AX.25 callsigns
// (for example software-generated aliases containing letters after a dash).
// Keep header tokens opaque so unusual or truncated identifiers can round-trip.
var addressPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,15}$`)

func parseLineDetailed(line string, depth int) (decodeOutcome, error) {
	if depth > 16 {
		return decodeOutcome{}, errors.New("aprs: third-party packet nesting exceeds 16 levels")
	}
	line = trimLineEnding(line)
	if strings.ContainsAny(line, "\r\n") {
		return decodeOutcome{}, errors.New("aprs: packet line must not contain embedded line breaks")
	}
	gt := strings.IndexByte(line, '>')
	colon := strings.IndexByte(line, ':')
	if gt <= 0 || colon <= gt+1 {
		return decodeOutcome{}, fmt.Errorf("aprs: malformed packet header or missing information field")
	}
	if strings.IndexByte(line[gt+1:colon], '>') >= 0 {
		return decodeOutcome{}, errors.New("aprs: malformed packet header")
	}
	source := line[:gt]
	header := strings.Split(line[gt+1:colon], ",")
	destination := header[0]
	return parseTNC2FieldsDetailed(source, destination, header[1:], line[colon+1:], depth)
}

// ParseFields parses packet fields already separated by a transport decoder.
// path contains the raw ordered APRS header entries; info is the information
// field without its leading colon. It applies the same strict policy as ParseStrict.
func ParseFields(source, destination string, path []string, info []byte) (packetmodel.Packet, error) {
	decoded, err := parseTNC2FieldsDetailed(source, destination, path, string(info), 0)
	if err != nil {
		return nil, err
	}
	return requireTypedPacket(ParseResult{Packet: decoded.packet, Status: decoded.status, Warnings: decoded.warnings})
}

func parseTNC2FieldsDetailed(source, destination string, rawPath []string, info string, depth int) (decodeOutcome, error) {
	if !addressPattern.MatchString(source) || !addressPattern.MatchString(destination) {
		return decodeOutcome{}, errors.New("aprs: invalid source or destination address")
	}
	for _, hop := range rawPath {
		if hop == "" || strings.ContainsAny(hop, ">:\r\n") {
			return decodeOutcome{}, fmt.Errorf("aprs: invalid path entry %q", hop)
		}
	}
	if strings.ContainsAny(info, "\r\n") {
		return decodeOutcome{}, errors.New("aprs: information field must not contain line breaks")
	}
	dti := packetDataTypeID("")
	if info != "" {
		dti = packetDataTypeID(info[:1])
	}
	path := make([]string, 0, len(rawPath))
	qConstruct := ""
	for _, entry := range rawPath {
		if qConstruct == "" && isQConstruct(entry) {
			qConstruct = entry
			continue
		}
		path = append(path, entry)
	}
	base := packetBase{Header: packetHeader{Source: source, Destination: destination, Path: path,
		QConstruct: qConstruct}, DataTypeID: dti}
	return decodePacketValue(base, info, depth), nil
}
