package packet

// BeaconPacket represents an otherwise unclassified packet addressed to a
// beacon alias.
type BeaconPacket struct{ GenericPacket }

// NMEAPacket contains an NMEA sentence as its editable talker, sentence type,
// and comma-separated field values.
type NMEAPacket struct {
	Base
	Talker       string
	SentenceType string
	Fields       []string
}

// UserDefinedPacket contains a user-defined identifier, type, and opaque payload.
type UserDefinedPacket struct {
	Base
	UserID   byte
	UserType byte
	Payload  string
}

// StationCapabilityPacket contains parsed station capability entries.
type StationCapabilityPacket struct {
	Base
	Entries []CapabilityEntry
}

// QueryPacket contains a decoded APRS query.
type QueryPacket struct {
	Base
	QueryType string
	Arguments string
}

// DirectionFindingPacket contains an APRS direction-finding payload.
type DirectionFindingPacket struct {
	Base
	Data string
}

// MaidenheadBeaconPacket contains a Maidenhead locator beacon and comment.
type MaidenheadBeaconPacket struct {
	Base
	Locator string
	Comment string
}

// TestPacket contains the payload of an APRS test packet.
type TestPacket struct {
	Base
	Data string
}

// ThirdPartyPacket contains an encapsulated APRS packet.
type ThirdPartyPacket struct {
	Base
	// Inner is the parsed inner packet; malformed inner text may remain generic.
	Inner Packet
}
