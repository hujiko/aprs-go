package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"time"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/ebitengine/oto/v3"
	"github.com/hujiko/aprs-go/afsk"
)

// This example creates a directed APRS message and streams its 1200-baud
// AFSK audio to the default sound device.
// main demonstrates create afsk stream with the aprs-go package.
func main() {
	packet := &packetmodel.MessagePacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", // Station sending the message.
		Destination: "APRS",               // APRS destination for the message packet.
		Path:        []string{"WIDE1-1"}}, // Digipeater path for the AX.25 frame.
	}, Addressee: "K1ABC", // Station that should receive the message.
		Text:      "Meet at the trailhead", // Message body.
		MessageID: "01",                    // Optional ID used to track this message.
	}
	const sampleRate = 48000

	// MarshalAFSK creates mono, signed 16-bit PCM samples at the selected rate.
	samples, err := afsk.MarshalAFSK(packet, sampleRate)
	if err != nil {
		log.Fatal(err)
	}
	var audio bytes.Buffer
	for _, sample := range samples {
		if err := binary.Write(&audio, binary.LittleEndian, sample); err != nil {
			log.Fatal(err)
		}
	}

	// Oto streams the PCM reader to the default audio device.
	context, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 1,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		log.Fatal(err)
	}
	<-ready
	if err := context.Err(); err != nil {
		log.Fatal(err)
	}

	player := context.NewPlayer(bytes.NewReader(audio.Bytes()))
	player.Play()
	for player.IsPlaying() {
		time.Sleep(time.Millisecond)
	}
	if err := player.Err(); err != nil {
		log.Fatal(err)
	}
}
