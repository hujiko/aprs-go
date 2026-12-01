package tnc2

import (
	"strings"
	"testing"
	"time"
)

// TestStatusSpecialFields parses a status beginning with a six-character Maidenhead locator, symbol
// table/id, heading, and ERP code. It checks the decoded locator, 110° heading, 490 W value,
// remaining status text, and exact round-trip formatting.
func TestStatusSpecialFields(t *testing.T) {
	line := "N0CALL>APRS:>IO91SX/- ^B7 Meteor scatter"
	packet, err := ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	status, ok := packet.(*StatusPacket)
	if !ok {
		t.Fatalf("packet = %T, want *StatusPacket", packet)
	}
	if status.Maidenhead != "IO91SX" || status.SymbolTable != "/" || status.SymbolID != "-" || status.BeamHeading == nil || *status.BeamHeading != 110 || status.ERPCode != '7' {
		t.Errorf("status fields = %+v", status)
	}
	if status.Status != " Meteor scatter" {
		t.Errorf("status text = %q", status.Status)
	}
	if got := packetString(status); got != line {
		t.Errorf("round-trip = %q, want %q", got, line)
	}
}

// TestStatusHeadingAndERPCodeBoundaries checks the first/last digit and letter heading codes,
// rejects an unsupported punctuation code, and validates ERP code mappings across digits,
// punctuation, and letters. It also checks heading encoding below zero, at representative
// boundaries, and above the maximum representable value.
func TestStatusHeadingAndERPCodeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		code byte
		want int
	}{{'0', 0}, {'9', 90}, {'A', 100}, {'Z', 350}} {
		if got, ok := decodeStatusHeading(tc.code); !ok || got != tc.want {
			t.Errorf("decodeStatusHeading(%q) = %d,%v, want %d,true", tc.code, got, ok, tc.want)
		}
	}
	if _, ok := decodeStatusHeading('!'); ok {
		t.Error("invalid status heading was accepted")
	}
	for _, tc := range []struct {
		code byte
		want int
	}{{'1', 10}, {'9', 810}, {':', 1000}, {'@', 2560}, {'A', 2890}, {'K', 7290}} {
		if got, ok := decodeERP(tc.code); !ok || got != tc.want {
			t.Errorf("decodeERP(%q) = %d,%v, want %d,true", tc.code, got, ok, tc.want)
		}
	}
	for _, code := range []byte{'0', 'L', '[', 'z'} {
		if _, ok := decodeERP(code); ok {
			t.Errorf("decodeERP(%q) accepted invalid code", code)
		}
	}
	for degrees, want := range map[int]byte{-1: '0', 0: '0', 90: '9', 100: 'A', 350: 'Z', 500: 'Z'} {
		if got := encodeStatusHeading(degrees); got != want {
			t.Errorf("encodeStatusHeading(%d) = %q, want %q", degrees, got, want)
		}
	}
}

// TestStatusEncoderWithTimestampAndPartialHeading constructs a status with a non-UTC timestamp and
// frequency text, then checks UTC timestamp conversion and that the frequency remains part of the
// editable status string. A heading without a matching ERP code is omitted.
func TestStatusEncoderWithTimestampFrequencyAndPartialHeading(t *testing.T) {
	stamp := time.Date(2026, time.January, 2, 3, 4, 0, 0, time.FixedZone("local", 3600))
	status := &StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS"}}, Timestamp: &stamp,
		Status: "available 146.520MHz C100",
	}
	got := packetString(status)
	if want := "N0CALL>APRS:>020204zavailable 146.520MHz C100"; got != want {
		t.Errorf("timestamped frequency status = %q, want %q", got, want)
	}
	status.Status = "available 144.390MHz"
	if got, want := packetString(status), "N0CALL>APRS:>020204zavailable 144.390MHz"; got != want {
		t.Errorf("status with appended frequency = %q, want %q", got, want)
	}
	status.BeamHeading = intPointer(90)
	status.ERPCode = 0
	if got := packetString(status); strings.Contains(got, "^") {
		t.Errorf("status emitted incomplete heading/ERP pair: %q", got)
	}
}

// TestStatusTimestampAndBeaconVariants checks that a valid `z` timestamp is separated from status
// text, while an invalid timestamp remains ordinary status text. It also distinguishes a short
// incomplete Maidenhead prefix from a plain status and confirms only the valid timestamped form
// populates timestamp metadata.
func TestStatusTimestampAndBeaconVariants(t *testing.T) {
	timestamped := decodeStatus(Base{}, ">011200zmaintenance")
	if timestamped.Timestamp == nil || timestamped.Status != "maintenance" {
		t.Errorf("timestamped status = %#v", timestamped)
	}
	invalidTimestamp := decodeStatus(Base{}, ">991200zmaintenance")
	if invalidTimestamp.Timestamp != nil || invalidTimestamp.Status != "991200zmaintenance" {
		t.Errorf("invalid timestamp status = %#v", invalidTimestamp)
	}
	shortBeacon := decodeStatus(Base{}, ">IO91")
	if shortBeacon.Maidenhead != "" {
		t.Errorf("incomplete Maidenhead beacon status = %#v", shortBeacon)
	}
	plain := decodeStatus(Base{}, ">ready")
	if plain.Status != "ready" || plain.Timestamp != nil || plain.Maidenhead != "" {
		t.Errorf("plain status = %#v", plain)
	}
}
