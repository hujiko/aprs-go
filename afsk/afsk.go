// Package afsk encodes and decodes AX.25 bit, NRZI, and 1200-baud AFSK streams.
package afsk

import (
	"fmt"
	"math"

	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/packet"
)

const (
	baud           = 1200
	markFrequency  = 1200.0
	spaceFrequency = 2200.0
)

// MarshalNRZI applies AX.25 NRZI encoding to an AX.25 bitstream.
func MarshalNRZI(packetValue packet.Packet) ([]bool, error) {
	bits, err := ax25.MarshalAX25Bits(packetValue)
	if err != nil {
		return nil, err
	}
	level := false
	encoded := make([]bool, len(bits))
	for index, bit := range bits {
		if !bit {
			level = !level
		}
		encoded[index] = level
	}
	return encoded, nil
}

// ParseNRZI decodes an AX.25 NRZI level stream, accepting either signal polarity.
func ParseNRZI(levels []bool) (packet.Packet, error) {
	if len(levels) == 0 {
		return nil, fmt.Errorf("aprs: empty AX.25 NRZI stream")
	}
	previousLevel := !levels[0]
	bits := make([]bool, len(levels))
	for index, level := range levels {
		bits[index] = level == previousLevel
		previousLevel = level
	}
	return ax25.ParseAX25Bits(bits)
}

// MarshalAFSK encodes packet as mono signed 16-bit PCM for 1200-baud Bell 202.
func MarshalAFSK(packetValue packet.Packet, sampleRate int) ([]int16, error) {
	if sampleRate < 8000 {
		return nil, fmt.Errorf("aprs: AFSK sample rate %d is below the minimum of 8000 Hz", sampleRate)
	}
	levels, err := MarshalNRZI(packetValue)
	if err != nil {
		return nil, err
	}
	sampleCountFloat := math.Round(float64(len(levels)) * float64(sampleRate) / baud)
	maxInt := int(^uint(0) >> 1)
	if sampleCountFloat >= float64(maxInt) {
		return nil, fmt.Errorf("aprs: AFSK output is too large")
	}
	samples := make([]int16, 0, int(sampleCountFloat))
	phase := 0.0
	previousBoundary := 0
	for index, level := range levels {
		boundary := int(math.Round(float64(index+1) * float64(sampleRate) / baud))
		frequency := spaceFrequency
		if level {
			frequency = markFrequency
		}
		for sampleIndex := previousBoundary; sampleIndex < boundary; sampleIndex++ {
			samples = append(samples, int16(0.5*math.Sin(phase)*math.MaxInt16))
			phase += 2 * math.Pi * frequency / float64(sampleRate)
			if phase >= 2*math.Pi {
				phase -= 2 * math.Pi
			}
		}
		previousBoundary = boundary
	}
	return samples, nil
}
