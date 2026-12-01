package packet

import "time"

// ItemPacket is a named APRS item with an alive/dead marker and position fields.
type ItemPacket struct {
	Base
	// Name is the item name from the information field.
	Name string
	// Alive is true for an active item and false for a killed item.
	Alive bool
	// Position contains the item's position and extensions.
	Position PositionPacket
}

// ObjectPacket is a named APRS object with an alive/dead marker and position fields.
type ObjectPacket struct {
	Base
	// Timestamp is the on-air timestamp encoded in this object report.
	Timestamp *time.Time
	// Name is the object name, limited by the APRS wire format.
	Name string
	// Alive is true for an active object and false for a killed object.
	Alive bool
	// TimestampType is the object timestamp marker: z, /, or h.
	TimestampType string
	// Position contains the object's coordinates and extensions.
	Position PositionPacket
}
