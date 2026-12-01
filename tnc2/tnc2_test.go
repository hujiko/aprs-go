package tnc2_test

import (
	"testing"

	"github.com/hujiko/aprs-go/tnc2"
)

func TestCodecEntryPoints(t *testing.T) {
	const line = "N0CALL>APRS,WIDE1-1:>status"

	packet, err := tnc2.ParseStrict(line)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := tnc2.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	if encoded != line {
		t.Fatalf("Marshal(ParseStrict(%q)) = %q", line, encoded)
	}

	fields, err := tnc2.ParseFields("N0CALL", "APRS", []string{"WIDE1-1"}, []byte(">status"))
	if err != nil {
		t.Fatal(err)
	}
	fieldLine, err := tnc2.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	if fieldLine != line {
		t.Fatalf("Marshal(ParseFields(...)) = %q, want %q", fieldLine, line)
	}

	header, information, err := tnc2.MarshalFields(fields)
	if err != nil {
		t.Fatal(err)
	}
	if header.Source != "N0CALL" || header.Destination != "APRS" || len(header.Path) != 1 || header.Path[0] != "WIDE1-1" {
		t.Fatalf("MarshalFields header = %+v", header)
	}
	if string(information) != ">status" {
		t.Fatalf("MarshalFields information = %q, want %q", information, ">status")
	}
}
