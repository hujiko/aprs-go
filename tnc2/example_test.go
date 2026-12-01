package tnc2_test

import (
	"fmt"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

func ExampleParseStrict() {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:>old status")
	if err != nil {
		panic(err)
	}

	status := packet.(*packetmodel.StatusPacket)
	status.Status = "updated status"
	fmt.Println(packetString(status))
	// Output: N0CALL>APRS:>updated status
}
