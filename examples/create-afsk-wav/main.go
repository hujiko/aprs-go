package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/afsk"
)

// This example creates a directed APRS message and writes its 1200-baud AFSK
// audio as a mono, 16-bit PCM WAV file.
// main creates an APRS packet, renders it as AFSK samples, and writes a WAV file.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS",               // APRS destination for the message packet.
		Path:        []string{"WIDE1-1"}}, // Digipeater path for the AX.25 frame.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Meet at the trailhead", // Message body.
		MessageID: "01",                    // Optional ID used to track this message.
	}
	const sampleRate = 48000

	// MarshalAFSK adds AX.25 flags and bit stuffing, applies NRZI, and creates
	// the 1200 Hz and 2200 Hz tones as signed 16-bit PCM samples.
	samples, err := afsk.MarshalAFSK(packet, sampleRate)
	if err != nil {
		log.Fatal(err)
	}

	file, err := os.Create("message.wav")
	if err != nil {
		log.Fatal(err)
	}
	if err := writeWAV(file, samples, sampleRate); err != nil {
		file.Close()
		log.Fatal(err)
	}
	if err := file.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Wrote %d AFSK samples to message.wav\n", len(samples))
}

// writeWAV writes mono, signed 16-bit PCM samples in the standard RIFF/WAVE
// format.
func writeWAV(file *os.File, samples []int16, sampleRate int) error {
	dataSize := uint32(len(samples) * 2)
	values := []any{
		[]byte("RIFF"), uint32(36) + dataSize, []byte("WAVE"),
		[]byte("fmt "), uint32(16), uint16(1), uint16(1),
		uint32(sampleRate), uint32(sampleRate * 2), uint16(2), uint16(16),
		[]byte("data"), dataSize,
	}
	for _, value := range values {
		if err := binary.Write(file, binary.LittleEndian, value); err != nil {
			return err
		}
	}
	for _, sample := range samples {
		if err := binary.Write(file, binary.LittleEndian, sample); err != nil {
			return err
		}
	}
	return nil
}
