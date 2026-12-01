package packet

// TelemetryParameterNamePacket defines names for telemetry channels.
type TelemetryParameterNamePacket struct {
	Base
	Addressee string
	Names     []string
}

// TelemetryUnitLabelPacket defines units for telemetry channels.
type TelemetryUnitLabelPacket struct {
	Base
	Addressee string
	Units     []string
}

// TelemetryEquationCoefficientsPacket defines scale/offset coefficients for telemetry channels.
type TelemetryEquationCoefficientsPacket struct {
	Base
	Addressee    string
	Coefficients []string
}

// TelemetryBitSenseProjectNamePacket defines digital bit sense and project metadata.
type TelemetryBitSenseProjectNamePacket struct {
	Base
	Addressee   string
	BitSense    string
	ProjectName string
}

// TelemetryPacket contains an APRS telemetry sequence and its analog/digital values.
type TelemetryPacket struct {
	Base
	// Sequence is the three-character sequence identifier, including numeric
	// identifiers and the special "MIC" identifier.
	Sequence string
	// SequenceHasComma records whether the optional comma before the first value
	// was present for the special textual "MIC" sequence.
	SequenceHasComma bool
	// Values contains the decoded analog readings in wire order.
	Values []float64
	// Bits is the optional eight-character digital bit field.
	Bits string
	// Comment is trailing telemetry comment text.
	Comment string
}

// MessagePacket contains an addressed message and its wire-format controls.
type MessagePacket struct {
	Base
	// Addressee is the message recipient without wire-format padding.
	Addressee string
	// Text is the message body, excluding the addressee and control suffix.
	Text string
	// MessageID is the optional identifier following the `{` marker.
	MessageID string
	// Ack is the acknowledged message identifier, or empty when not an ACK.
	Ack string
	// Reject is the rejected message identifier, or empty when not a rejection.
	Reject string
}
