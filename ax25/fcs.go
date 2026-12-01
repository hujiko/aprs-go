package ax25

// ax25FCS computes the two-byte AX.25 frame check sequence for data.
func ax25FCS(data []byte) [2]byte {
	crc := uint16(0xffff)
	for _, value := range data {
		crc ^= uint16(value)
		for bit := 0; bit < 8; bit++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ 0x8408
			} else {
				crc >>= 1
			}
		}
	}
	crc = ^crc
	return [2]byte{byte(crc), byte(crc >> 8)}
}
