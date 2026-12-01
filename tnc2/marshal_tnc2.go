package tnc2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hujiko/aprs-go/internal/packetutil"
	packetmodel "github.com/hujiko/aprs-go/packet"
)

// ErrPacketLineBreak reports that a packet encoding contains a line break.
var ErrPacketLineBreak = errors.New("aprs: packet line must not contain line breaks")

// MarshalFields returns a detached packet header and encoded information
// field after strict validation. External InformationFieldEncoder values must
// also implement InformationFieldValidator.
func MarshalFields(packet packetmodel.Packet) (packetmodel.Header, []byte, error) {
	header, information, err := marshalFields(packet, 0)
	if err != nil {
		return packetmodel.Header{}, nil, err
	}
	if err := validatePayload(packet); err != nil {
		return packetmodel.Header{}, nil, err
	}
	return header, information, nil
}

func marshalFields(packet packetmodel.Packet, depth int) (packetmodel.Header, []byte, error) {
	if depth > 16 {
		return packetmodel.Header{}, nil, errors.New("aprs: third-party packet nesting exceeds 16 levels")
	}
	if packetutil.IsNilPacket(packet) {
		return packetmodel.Header{}, nil, errors.New("aprs: cannot encode a nil packet")
	}
	header, err := HeaderFields(packet)
	if err != nil {
		return packetmodel.Header{}, nil, err
	}
	info, err := encodeInformationFieldDepth(packet, depth)
	if err != nil {
		return packetHeader{}, nil, err
	}
	if strings.ContainsAny(info, "\r\n") {
		return packetHeader{}, nil, ErrPacketLineBreak
	}
	return header, []byte(info), nil
}

// HeaderFields returns packet routing metadata with TNC2-specific destination
// derivation applied, and validates the header structure.
func HeaderFields(value packetmodel.Packet) (packetmodel.Header, error) {
	if packetutil.IsNilPacket(value) {
		return packetmodel.Header{}, errors.New("aprs: cannot encode a nil packet")
	}
	header := value.HeaderMetadata()
	if header == nil {
		return packetmodel.Header{}, errors.New("aprs: packet has no header metadata")
	}
	header.Destination = packetHeaderDestination(value, header)
	if err := validateHeader(*header); err != nil {
		return packetmodel.Header{}, err
	}
	return *header, nil
}

// Marshal encodes a strictly validated packet as one APRS-IS/TNC2 line.
func Marshal(packet packetmodel.Packet) (string, error) {
	header, information, err := MarshalFields(packet)
	if err != nil {
		return "", err
	}
	return formatTNC2Header(header) + ":" + string(information), nil
}

func marshalPacket(packet packetmodel.Packet, depth int) (string, error) {
	header, information, err := marshalFields(packet, depth)
	if err != nil {
		return "", err
	}
	return formatTNC2Header(header) + ":" + string(information), nil
}

// Validate checks built-in structured fields against the values the TNC2
// encoder can represent. It rejects conflicting or out-of-range values that
// would otherwise be omitted, overridden, or clamped. Protocol-defined numeric
// precision and documented precedence rules are preserved. Opaque built-in
// payloads are checked for framing; external encoders must provide an
// InformationFieldValidator or validation fails.
func Validate(value packetmodel.Packet) error {
	if packetutil.IsNilPacket(value) {
		return errors.New("aprs: cannot validate a nil packet")
	}
	if _, _, err := marshalFields(value, 0); err != nil {
		return err
	}
	return validatePayload(value)
}

func validateHeader(header packetmodel.Header) error {
	if !addressPattern.MatchString(header.Source) || !addressPattern.MatchString(header.Destination) {
		return errors.New("aprs: invalid source or destination address")
	}
	for _, entry := range header.Path {
		if entry == "" || strings.ContainsAny(entry, ">:\r\n") {
			return fmt.Errorf("aprs: invalid path entry %q", entry)
		}
	}
	if header.QConstruct != "" && !isQConstruct(header.QConstruct) {
		return fmt.Errorf("aprs: invalid q-construct %q", header.QConstruct)
	}
	return nil
}

func formatTNC2Header(header packetmodel.Header) string {
	return formatHeaderParts(header.Source, header.Destination, header.Path, header.QConstruct)
}

func formatHeaderParts(source, destination string, path []string, qConstruct string) string {
	entries := append([]string(nil), path...)
	if qConstruct != "" {
		if len(entries) == 0 {
			entries = append(entries, qConstruct)
		} else {
			station := entries[len(entries)-1]
			entries[len(entries)-1] = qConstruct
			entries = append(entries, station)
		}
	}
	return formatHeader(source, destination, entries)
}
