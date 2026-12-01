package tnc2

import (
	"testing"
	"time"
)

func TestPacketHeaderIsDetachedAndKeepsReceiveTimeSeparate(t *testing.T) {
	onAir := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	received := onAir.Add(time.Minute)
	status := &StatusPacket{Base: Base{Header: Header{Source: "N0CALL", Destination: "APRS", Path: []string{"WIDE1-1"}}}, Timestamp: &onAir}
	status.Header.ReceivedAt = &received
	header := status.HeaderMetadata()
	if header.Source != "N0CALL" || header.ReceivedAt == nil || !header.ReceivedAt.Equal(received) {
		t.Fatalf("Header() = %+v, want routing and receive metadata", header)
	}
	header.Source = "N1CALL"
	header.Path[0] = "WIDE2-2"
	*header.ReceivedAt = onAir
	if status.Source != "N0CALL" || status.Path[0] != "WIDE1-1" || !status.ReceivedAt.Equal(received) {
		t.Fatalf("mutating Header() changed packet metadata: %+v", status.Base)
	}
	if status.Timestamp == nil || !status.Timestamp.Equal(onAir) {
		t.Fatalf("on-air timestamp changed with receive metadata: %v", status.Timestamp)
	}
}
