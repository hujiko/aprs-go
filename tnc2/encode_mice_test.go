package tnc2

import "testing"

func TestMicEAddressEncoders(t *testing.T) {
	for _, tc := range []struct {
		digit byte
		bit   byte
		kind  byte
		want  byte
	}{
		{' ', 0, 0, 'L'}, {' ', 1, 1, 'K'}, {' ', 1, 2, 'Z'},
		{'3', 1, 1, 'D'}, {'3', 1, 2, 'S'}, {'3', 0, 0, '3'},
	} {
		if got := encodeMicELatChar(tc.digit, tc.bit, tc.kind); got != tc.want {
			t.Errorf("encodeMicELatChar(%q,%d,%d) = %q, want %q", tc.digit, tc.bit, tc.kind, got, tc.want)
		}
	}
	for _, tc := range []struct {
		digit byte
		flag  bool
		want  byte
	}{{' ', true, 'Z'}, {' ', false, 'L'}, {'4', true, 'T'}, {'4', false, '4'}} {
		if got := encodeMicEFlagChar(tc.digit, tc.flag); got != tc.want {
			t.Errorf("encodeMicEFlagChar(%q,%v) = %q, want %q", tc.digit, tc.flag, got, tc.want)
		}
	}
}

func TestMicEMessageEncoding(t *testing.T) {
	for _, tc := range []struct {
		code  string
		bits  [3]byte
		kinds [3]byte
	}{
		{"Unknown", [3]byte{1, 0, 1}, [3]byte{1, 0, 2}},
		{"", [3]byte{}, [3]byte{}},
		{"x1", [3]byte{}, [3]byte{}},
		{"M7", [3]byte{}, [3]byte{}},
		{"C0", [3]byte{1, 1, 1}, [3]byte{1, 1, 1}},
		{"C6", [3]byte{0, 0, 1}, [3]byte{1, 1, 1}},
		{"Mbad", [3]byte{}, [3]byte{}},
	} {
		bits, kinds := micEMessageEncoding(tc.code)
		if bits != tc.bits || kinds != tc.kinds {
			t.Errorf("micEMessageEncoding(%q) = %v,%v, want %v,%v", tc.code, bits, kinds, tc.bits, tc.kinds)
		}
	}
}

func TestMicEEncodingStatus(t *testing.T) {
	status := &MICEPacket{TypeCode: ">", VersionCode: "^"}
	if got, want := encodeMicEStatus(status), ">^"; got != want {
		t.Errorf("Kenwood version status = %q, want %q", got, want)
	}
	status.ManufacturerCode, status.VersionCode = "_", "b"
	if got, want := encodeMicEStatus(status), ">_b"; got != want {
		t.Errorf("manufacturer status = %q, want %q", got, want)
	}
	status = &MICEPacket{Status: "hello", Maidenhead: "io91", SymbolTable: "/", SymbolID: "-", Altitude: 123, TypeCode: ">", VersionCode: "="}
	if got, want := encodeMicEStatus(status), ">IO91/-hello"+encodeBase91(10123, 3)+"}"+"="; got != want {
		t.Errorf("encoded Mic-E status = %q, want %q", got, want)
	}
}

func TestMicEPacketDestinationAndInformationField(t *testing.T) {
	for _, ambiguity := range []int{0, 1, 2, 3, 4} {
		packet := &MICEPacket{Latitude: 48.1234, Ambiguity: ambiguity, MessageCode: "M2: In Service"}
		if got := encodeMicEDestination(packet); len(got) != 6 {
			t.Errorf("EncodedDestination at ambiguity %d has length %d: %q", ambiguity, len(got), got)
		}
	}
	carry := &MICEPacket{Latitude: 48 + 7.999/60}
	address := encodeMicEDestination(carry)
	if len(address) != 6 {
		t.Fatalf("EncodedDestination() = %q, want six characters", address)
	}
	field, err := encodeInformationField(carry)
	if err != nil || len(field) == 0 {
		t.Errorf("InformationField() = %q, %v; want a non-empty field", field, err)
	}
}
