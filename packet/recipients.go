package packet

// Recipients returns the packet's destination and any protocol-level
// addressee. The returned slice is detached.
func (packet *Base) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.recipients("")
}

func (packet *Base) recipients(addressee string) []string {
	var recipients []string
	if packet.Header.Destination != "" {
		recipients = append(recipients, packet.Header.Destination)
	}
	if addressee != "" && addressee != packet.Header.Destination {
		recipients = append(recipients, addressee)
	}
	return recipients
}

// Recipients returns the message destination and its addressee.
func (packet *MessagePacket) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.Base.recipients(packet.Addressee)
}

// Recipients returns the destination and telemetry-definition addressee.
func (packet *TelemetryParameterNamePacket) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.Base.recipients(packet.Addressee)
}

// Recipients returns the destination and telemetry-definition addressee.
func (packet *TelemetryUnitLabelPacket) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.Base.recipients(packet.Addressee)
}

// Recipients returns the destination and telemetry-definition addressee.
func (packet *TelemetryEquationCoefficientsPacket) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.Base.recipients(packet.Addressee)
}

// Recipients returns the destination and telemetry-definition addressee.
func (packet *TelemetryBitSenseProjectNamePacket) Recipients() []string {
	if packet == nil {
		return nil
	}
	return packet.Base.recipients(packet.Addressee)
}
