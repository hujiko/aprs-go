package packetutil

import "reflect"

// IsNilPacket reports whether packet is nil, including an interface that holds
// a typed nil packet pointer.
func IsNilPacket(packet any) bool {
	if packet == nil {
		return true
	}
	value := reflect.ValueOf(packet)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
