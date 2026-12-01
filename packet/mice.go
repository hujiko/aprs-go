package packet

// MICEPacket contains a decoded or constructible Mic-E position and status report.
type MICEPacket struct {
	Base
	// Latitude and Longitude are decimal degrees; negative values mean south or west.
	Latitude, Longitude float64
	// Ambiguity is the number of least-significant coordinate digits omitted.
	Ambiguity int
	// Course is direction of travel in degrees; Speed is in knots.
	Course int
	Speed  float64
	// SymbolTable and SymbolID are the APRS symbol table and symbol code.
	SymbolTable string
	SymbolID    string
	// MessageCode is the decoded Mic-E message/status code.
	MessageCode string
	// Status is free-form Mic-E status text.
	Status string
	// Telemetry contains decoded integer telemetry channels.
	Telemetry []int
	// TelemetryBinary indicates that the telemetry payload used the binary form.
	TelemetryBinary bool
	// Altitude is altitude in meters when decoded from the Mic-E payload.
	Altitude int
	// AltitudeTerminator preserves the encoded altitude suffix, '}' or ']'. A
	// zero value formats with the standard '}' suffix when Altitude is set.
	AltitudeTerminator byte
	// Maidenhead is the uppercase locator when present in Mic-E status text.
	Maidenhead string
	// MaidenheadSymbolTable and MaidenheadSymbolID preserve the status locator's
	// symbol independently from the position symbol above.
	MaidenheadSymbolTable string
	MaidenheadSymbolID    string
	// TypeCode is the decoded Mic-E device type code.
	TypeCode string
	// ManufacturerCode is the device manufacturer code.
	ManufacturerCode string
	// VersionCode is the device/version suffix code.
	VersionCode string
}
