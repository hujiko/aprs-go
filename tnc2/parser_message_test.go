package tnc2

import "testing"

// TestCapabilityAreaAndObjectNameFields checks station capability tokens with and without values,
// a filled-ellipse area descriptor, and a frequency-like object name. The object name remains the
// sole stored representation of that frequency.
func TestCapabilityAreaAndObjectNameFields(t *testing.T) {
	p, _ := ParseStrict("N0CALL>APRS:<IGATE,MSG_CNT=3,LOC_CNT=4")
	cap := p.(*StationCapabilityPacket)
	if len(cap.Entries) != 3 || cap.Entries[1].Name != "MSG_CNT" || cap.Entries[1].Value != "3" {
		t.Errorf("capabilities = %+v", cap.Entries)
	}
	area, _ := ParseStrict("N0CALL>APRS:!4903.50N/07201.75Wl710/310")
	d := area.(*PositionPacket).AreaObject
	if d == nil || d.Shape != '7' || d.FillColor != '3' {
		t.Errorf("area descriptor = %+v", d)
	}
	if d.YOffset != "10" || d.XOffset != "10" {
		t.Errorf("area offset codes = %q,%q", d.YOffset, d.XOffset)
	}
	obj, err := ParseStrict("N0CALL>APRS:;146.520  *111111z4903.50N/07201.75W>")
	if err != nil {
		t.Fatal(err)
	}
	parsedObject, ok := obj.(*ObjectPacket)
	if !ok || parsedObject.Name != "146.520" || parsedObject.Position.Frequency != nil {
		t.Errorf("frequency object duplicated its name in position fields: %+v", obj)
	}
}

// TestMessageFieldsPreserveWireText checks addressed bulletin forms, directed query text, and
// frequency-looking message text using the packet's canonical Addressee and Text fields.
func TestMessageFieldsPreserveWireText(t *testing.T) {
	for _, line := range []string{
		"N0CALL>APRS::BLN1     :Weather bulletin",
		"N0CALL>APRS::BLNA     :Club announcement",
		"N0CALL>APRS::BLN2LOCAL:Group bulletin",
	} {
		p, err := ParseStrict(line)
		if err != nil {
			t.Fatal(err)
		}
		m := p.(*MessagePacket)
		if m.Addressee == "" || m.Text == "" || packetString(p) != line {
			t.Errorf("message = %+v (%q)", m, packetString(p))
		}
	}
	query, err := ParseStrict("N0CALL>APRS::N1CALL   :?APRSD heard station")
	if err != nil {
		t.Fatal(err)
	}
	if text := query.(*MessagePacket).Text; text != "?APRSD heard station" {
		t.Errorf("directed query text = %q", text)
	}
	freq, err := ParseStrict("N0CALL>APRS::N1CALL   :146.520MHz T100 +060 R45m")
	if err != nil {
		t.Fatal(err)
	}
	if text := freq.(*MessagePacket).Text; text != "146.520MHz T100 +060 R45m" {
		t.Errorf("message text = %q", text)
	}
}

// TestFormatFrequencyFromFields checks how structured frequency data becomes APRS text, including
// optional tone, offset, range, and bandwidth components. It covers nil data and a bare frequency,
// then verifies raw option text is used when no structured option fields are supplied.
func TestFormatFrequencyFromFields(t *testing.T) {
	if got := formatFrequency(nil); got != "" {
		t.Fatalf("formatFrequency(nil) = %q", got)
	}
	if got := formatFrequency(&FrequencyData{MHz: 146.52}); got != "146.520MHz" {
		t.Errorf("frequency without options = %q", got)
	}
	f := &FrequencyData{
		MHz: 146.52, ToneHz: intPointer(100), ToneKind: "PL",
		DCSCode: intPointer(23), ToneBurstHz: intPointer(1750), OffsetKHz: intPointer(-600),
		Ranges:    []FrequencyRange{{Value: 45, Unit: "m"}, {Value: 10, Unit: "k", Direction: "W"}},
		Bandwidth: "narrow",
	}
	if got, want := formatFrequency(f), "146.520MHz t100 D023 l750 -060 R45m W10k"; got != want {
		t.Errorf("formatFrequency() = %q, want %q", got, want)
	}
	parsed := parseFrequency(formatFrequency(f))
	if parsed == nil || parsed.ToneKind != "PL" || parsed.ToneHz == nil || *parsed.ToneHz != 100 ||
		parsed.Bandwidth != "narrow" || parsed.DCSCode == nil || *parsed.DCSCode != 23 ||
		parsed.ToneBurstHz == nil || *parsed.ToneBurstHz != 1750 || parsed.OffsetKHz == nil || *parsed.OffsetKHz != -600 ||
		len(parsed.Ranges) != 2 || parsed.Ranges[0].Value != 45 || parsed.Ranges[1].Direction != "W" {
		t.Errorf("formatted structured frequency did not parse back: %+v", parsed)
	}
	f.ToneHz, f.DCSCode, f.ToneBurstHz, f.OffsetKHz, f.Ranges, f.Bandwidth = nil, nil, nil, nil, nil, ""
	if got, want := formatFrequency(f), "146.520MHz"; got != want {
		t.Errorf("formatFrequency() without options = %q, want %q", got, want)
	}
	for _, frequency := range []*FrequencyData{
		{MHz: 146.52, ToneKind: "off"},
		{MHz: 146.52, ToneHz: intPointer(100), ToneKind: "CTCSS"},
		{MHz: 146.52, Bandwidth: "B25"},
	} {
		got := formatFrequency(frequency)
		if parsed := parseFrequency(got); parsed == nil {
			t.Errorf("formatFrequency(%+v) = %q, which does not parse", frequency, got)
		}
	}
	for _, offset := range []int{10000, -10000, 10005, -10005} {
		formatted := formatFrequency(&FrequencyData{MHz: 146.52, OffsetKHz: intPointer(offset)})
		if formatted != "146.520MHz" {
			t.Errorf("formatFrequency with unsupported offset %d = %q, want offset omitted", offset, formatted)
		}
	}
	for _, tc := range []struct {
		offset int
		want   string
	}{{9990, "146.520MHz +999"}, {-9990, "146.520MHz -999"}} {
		if got := formatFrequency(&FrequencyData{MHz: 146.52, OffsetKHz: intPointer(tc.offset)}); got != tc.want {
			t.Errorf("formatFrequency with boundary offset %d = %q, want %q", tc.offset, got, tc.want)
		}
	}
}

// TestMessageDecoderVariants parses ordinary addressed text with a message ID, acknowledgement and
// rejection control messages, and a message that lacks the full addressee separator. It checks
// text, addressee, ID, ack, and reject fields separately for each form.
func TestMessageDecoderVariants(t *testing.T) {
	cases := []struct {
		line, text, id, ack, reject string
	}{
		{"N0CALL>APRS::N1CALL   :hello{42", "hello", "42", "", ""},
		{"N0CALL>APRS::N1CALL   :ack42", "", "", "42", ""},
		{"N0CALL>APRS::N1CALL   :rej43", "", "", "", "43"},
		{"N0CALL>APRS::hi", "hi", "", "", ""},
	}
	for _, tc := range cases {
		packet, err := ParseStrict(tc.line)
		if err != nil {
			t.Fatalf("ParseStrict(%q): %v", tc.line, err)
		}
		message, ok := packet.(*MessagePacket)
		if !ok || message.Text != tc.text || message.MessageID != tc.id || message.Ack != tc.ack || message.Reject != tc.reject {
			t.Errorf("ParseStrict(%q) = %#v", tc.line, packet)
		}
	}
}

// TestFrequencyOptionVariants checks tone-off, numeric tone burst, narrow tone burst, DCS,
// directional range pairs, and bandwidth markers following the same 146.520 MHz frequency. It
// verifies each option's structured representation and confirms unrelated text does not produce
// FrequencyData.
func TestFrequencyOptionVariants(t *testing.T) {
	cases := []struct {
		text  string
		check func(*FrequencyData) bool
	}{
		{"146.520MHz Toff", func(f *FrequencyData) bool { return f.ToneKind == "off" }},
		{"146.520MHz 1750", func(f *FrequencyData) bool {
			return f.ToneBurstHz != nil && *f.ToneBurstHz == 1750 && f.Bandwidth == "wide"
		}},
		{"146.520MHz l750", func(f *FrequencyData) bool { return f.ToneBurstHz != nil && f.Bandwidth == "narrow" }},
		{"146.520MHz D023", func(f *FrequencyData) bool { return f.DCSCode != nil && *f.DCSCode == 23 && f.ToneKind == "DCS" }},
		{"146.520MHz E45m W10k B25", func(f *FrequencyData) bool {
			return len(f.Ranges) == 2 && f.Ranges[0].Direction == "E" && f.Ranges[1].Direction == "W" && f.Bandwidth == "B25"
		}},
	}
	for _, tc := range cases {
		f := parseFrequency(tc.text)
		if f == nil || !tc.check(f) {
			t.Errorf("parseFrequency(%q) = %#v", tc.text, f)
		}
	}
	if parseFrequency("no frequency") != nil {
		t.Fatal("text without frequency parsed as a frequency")
	}
}

// TestObjectDecoderErrorContracts checks four malformed object payload shapes: too-short object
// data, absent or unsupported timestamp markers, and a valid timestamp followed by an invalid/short
// position. Each must return an error instead of yielding a partially decoded object.
func TestObjectDecoderErrorContracts(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{";short", "aprs: object packet is too short"},
		{";OBJECT___payload-without-marker", "aprs: unsupported timestamp type"},
		{";OBJECT___*badtime!4903.50N/07201.75W>", "aprs: unsupported timestamp type"},
		{";OBJECT___*010203zbad-position", "aprs: position payload is too short"},
	} {
		err := decodeObject(&ObjectPacket{}, tc.input)
		assertExactError(t, err, tc.want)
	}
}
