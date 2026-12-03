package packet

import "time"

// StatusPacket contains station status text and optional status metadata.
type StatusPacket struct {
	Base
	// Status is the free-form status text after recognized metadata is removed.
	// For an opaque status fallback, it contains the full original information
	// field, including its unrecognized DTI.
	Status string
	// OpaqueFallback marks an information field exposed as opaque status data.
	// Status contains the complete original bytes and Marshal emits them verbatim.
	OpaqueFallback bool
	// Timestamp is the APRS status timestamp, distinct from receive-time metadata in Base.
	Timestamp *time.Time
	// Maidenhead is the uppercase locator when present.
	Maidenhead string
	// SymbolTable and SymbolID identify the optional status symbol.
	SymbolTable string
	SymbolID    string
	// BeamHeading is the status heading in degrees; nil means absent.
	BeamHeading *int
	// ERPCode is the encoded ERP value paired with BeamHeading.
	ERPCode byte
	// HeadingBeforeStatus records whether the heading code preceded status text.
	HeadingBeforeStatus bool
}
