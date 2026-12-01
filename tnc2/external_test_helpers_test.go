package tnc2_test

import (
	"fmt"
	"reflect"

	packetmodel "github.com/hujiko/aprs-go/packet"
	tnc2 "github.com/hujiko/aprs-go/tnc2"
)

// packetString formats a public packet for assertions in external-package tests.
func packetString(value packetmodel.Packet) string {
	if value == nil || (reflect.ValueOf(value).Kind() == reflect.Pointer && reflect.ValueOf(value).IsNil()) {
		return ""
	}
	line, err := tnc2.Marshal(value)
	if err != nil {
		panic(fmt.Errorf("marshal packet for test: %w", err))
	}
	return line
}
