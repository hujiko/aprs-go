package tnc2

import (
	"errors"
	"strings"
)

// decodeItem parses an APRS item information field from info. It returns an
// error if the item name, live/killed marker, or position is malformed.
func decodeItem(base packetBase, index string) (*itemPacket, error) {
	marker := -1
	for number := 1; number < len(index); number++ {
		if index[number] == '!' || index[number] == '_' {
			marker = number
			break
		}
	}
	if marker < 4 || marker > 10 {
		return nil, errors.New("aprs: invalid item name or missing live/killed marker")
	}
	item := &itemPacket{Base: base, Name: index[1:marker], Alive: index[marker] == '!'}
	if err := decodePositionPayload(&item.Position, index[marker+1:]); err != nil {
		return nil, err
	}
	return item, nil
}

// decodeNMEA parses an NMEA sentence into its single canonical field representation.
func decodeNMEA(base packetBase, index string) (*nmeaPacket, error) {
	comma := strings.IndexByte(index, ',')
	if len(index) < 7 || comma != 6 || index[0] != '$' {
		return nil, errors.New("aprs: malformed NMEA sentence")
	}
	identifier := index[1:comma]
	packet := &nmeaPacket{
		Base:         base,
		Talker:       identifier[:2],
		SentenceType: identifier[2:],
		Fields:       strings.Split(index[comma+1:], ","),
	}
	return packet, nil
}
