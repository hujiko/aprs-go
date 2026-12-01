package afsk

import (
	"math"
	"reflect"
	"strings"
	"testing"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/tnc2"
)

func TestMarshalNRZI(t *testing.T) {
	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", Destination: "APRS"}, DataTypeID: packetmodel.DTIStatus}, Status: "ok"}
	bits, err := ax25.MarshalAX25Bits(packet)
	if err != nil {
		t.Fatalf("MarshalAX25Bits: %v", err)
	}

	want := make([]bool, len(bits))
	level := false
	for i, bit := range bits {
		if !bit {
			level = !level
		}
		want[i] = level
	}

	got, err := MarshalNRZI(packet)
	if err != nil {
		t.Fatalf("MarshalNRZI: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MarshalNRZI() differs from NRZI encoding of AX.25 bits")
	}

	if got, err := MarshalNRZI(nil); err == nil || err.Error() != "aprs: cannot encode a nil packet as AX.25" || got != nil {
		t.Fatalf("MarshalNRZI(nil) = %v, %v; want nil, AX.25 nil-packet error", got, err)
	}
}

func TestParseNRZI(t *testing.T) {
	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", Destination: "APRS"}}, Status: "portable"}
	levels, err := MarshalNRZI(packet)
	if err != nil {
		t.Fatalf("MarshalNRZI: %v", err)
	}

	for _, invert := range []bool{false, true} {
		input := append([]bool(nil), levels...)
		if invert {
			for i := range input {
				input[i] = !input[i]
			}
		}
		got, err := ParseNRZI(input)
		if err != nil {
			t.Fatalf("ParseNRZI(invert=%t): %v", invert, err)
		}
		gotLine, err := tnc2.Marshal(got)
		if err != nil {
			t.Fatalf("MarshalTNC2(decoded packet): %v", err)
		}
		wantLine, err := tnc2.Marshal(packet)
		if err != nil {
			t.Fatalf("MarshalTNC2(original packet): %v", err)
		}
		if gotLine != wantLine {
			t.Errorf("ParseNRZI(invert=%t) packet = %q, want %q", invert, gotLine, wantLine)
		}
	}
}

func TestParseNRZIErrors(t *testing.T) {
	if _, err := ParseNRZI(nil); err == nil || err.Error() != "aprs: empty AX.25 NRZI stream" {
		t.Fatalf("ParseNRZI(nil) error = %v, want empty stream error", err)
	}
	if got, err := ParseNRZI([]bool{false}); err == nil || err.Error() != "aprs: AX.25 bitstream must start and end with 0x7e flags" || got != nil {
		t.Fatalf("ParseNRZI of an incomplete stream = %v, %v; want nil, invalid-flags error", got, err)
	}
}

func TestMarshalAFSK(t *testing.T) {
	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", Destination: "APRS"}}, Status: "ok"}
	const sampleRate = 11025
	levels, err := MarshalNRZI(packet)
	if err != nil {
		t.Fatalf("MarshalNRZI: %v", err)
	}

	samples, err := MarshalAFSK(packet, sampleRate)
	if err != nil {
		t.Fatalf("MarshalAFSK: %v", err)
	}
	wantCount := int(math.Round(float64(len(levels)) * sampleRate / baud))
	if len(samples) != wantCount {
		t.Fatalf("MarshalAFSK() returned %d samples, want %d", len(samples), wantCount)
	}
	wantSamples := referenceAFSK(levels, sampleRate)
	if !reflect.DeepEqual(samples, wantSamples) {
		t.Fatalf("MarshalAFSK() PCM samples differ from reference waveform")
	}
	frequency := spaceFrequency
	if levels[0] {
		frequency = markFrequency
	}
	wantSecondSample := int16(0.5 * math.Sin(2*math.Pi*frequency/sampleRate) * math.MaxInt16)
	if samples[1] != wantSecondSample {
		t.Errorf("second PCM sample = %d, want %d for the first NRZI level", samples[1], wantSecondSample)
	}

	var hasSignal bool
	for i, sample := range samples {
		if sample < -16383 || sample > 16383 {
			t.Errorf("sample %d = %d, outside expected half-scale PCM range", i, sample)
			break
		}
		if sample != 0 {
			hasSignal = true
		}
	}
	if !hasSignal {
		t.Fatal("MarshalAFSK() returned only zero-valued samples")
	}
}

func TestMarshalAFSKErrors(t *testing.T) {
	if got, err := MarshalAFSK(&packetmodel.StatusPacket{}, 7999); err == nil || err.Error() != "aprs: AFSK sample rate 7999 is below the minimum of 8000 Hz" || got != nil {
		t.Fatalf("MarshalAFSK with low sample rate = %v, %v; want nil, minimum-rate error", got, err)
	}
	if got, err := MarshalAFSK(nil, 8000); err == nil || err.Error() != "aprs: cannot encode a nil packet as AX.25" || got != nil {
		t.Fatalf("MarshalAFSK(nil, 8000) = %v, %v; want nil, AX.25 nil-packet error", got, err)
	}

	packet := &packetmodel.StatusPacket{Base: packetmodel.Base{Header: packetmodel.Header{Source: "N0CALL", Destination: "APRS"}}, Status: strings.Repeat("x", 255)}
	maxInt := int(^uint(0) >> 1)
	if got, err := MarshalAFSK(packet, maxInt); err == nil || err.Error() != "aprs: AFSK output is too large" || got != nil {
		t.Fatalf("MarshalAFSK with oversized output = %v, %v; want nil, output-too-large error", got, err)
	}
}

// referenceAFSK computes each sample from its bit's frequency and the phase
// accumulated over all prior samples.
func referenceAFSK(levels []bool, sampleRate int) []int16 {
	count := int(math.Round(float64(len(levels)) * float64(sampleRate) / baud))
	samples := make([]int16, count)
	phase := 0.0
	bitIndex := 0
	for sampleIndex := range samples {
		for bitIndex+1 < len(levels) && sampleIndex >= int(math.Round(float64(bitIndex+1)*float64(sampleRate)/baud)) {
			bitIndex++
		}
		frequency := spaceFrequency
		if levels[bitIndex] {
			frequency = markFrequency
		}
		samples[sampleIndex] = int16(0.5 * math.Sin(phase) * math.MaxInt16)
		phase += 2 * math.Pi * frequency / float64(sampleRate)
		if phase >= 2*math.Pi {
			phase -= 2 * math.Pi
		}
	}
	return samples
}
