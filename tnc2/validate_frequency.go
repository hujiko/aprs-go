package tnc2

import (
	"errors"
	"fmt"
	"math"

	packetmodel "github.com/hujiko/aprs-go/packet"
)

func validateFrequency(value *packetmodel.FrequencyData) error {
	if value == nil {
		return nil
	}
	if math.IsNaN(value.MHz) || math.IsInf(value.MHz, 0) || value.MHz <= 0 {
		return fmt.Errorf("aprs: invalid frequency %g MHz", value.MHz)
	}
	encodedFrequency := math.Round(value.MHz * 1000)
	if encodedFrequency < 1 || encodedFrequency > 999999 {
		return fmt.Errorf("aprs: frequency %g MHz is outside the three-digit TNC2 range", value.MHz)
	}
	for _, option := range []struct {
		name  string
		value *int
	}{{"tone", value.ToneHz}, {"DCS code", value.DCSCode}} {
		if option.value != nil && (*option.value < 0 || *option.value > 999) {
			return fmt.Errorf("aprs: invalid %s value %d", option.name, *option.value)
		}
	}
	if value.ToneBurstHz != nil && *value.ToneBurstHz != 1750 {
		return fmt.Errorf("aprs: unsupported tone-burst frequency %d Hz", *value.ToneBurstHz)
	}
	if value.OffsetKHz != nil && (*value.OffsetKHz%10 != 0 || *value.OffsetKHz < -9990 || *value.OffsetKHz > 9990) {
		return fmt.Errorf("aprs: unsupported repeater offset %d kHz", *value.OffsetKHz)
	}
	if value.ToneKind != "" && value.ToneKind != "PL" && value.ToneKind != "CTCSS" && value.ToneKind != "DCS" && value.ToneKind != "off" {
		return fmt.Errorf("aprs: unsupported tone kind %q", value.ToneKind)
	}
	if (value.ToneKind == "PL" || value.ToneKind == "CTCSS") && value.ToneHz == nil {
		return fmt.Errorf("aprs: tone kind %q requires a tone frequency", value.ToneKind)
	}
	if value.ToneKind == "DCS" && value.DCSCode == nil {
		return errors.New("aprs: DCS tone kind requires a DCS code")
	}
	if value.Bandwidth != "" && value.Bandwidth != "narrow" && value.Bandwidth != "wide" && !frequencyBandwidthPattern.MatchString(value.Bandwidth) {
		return fmt.Errorf("aprs: unsupported bandwidth %q", value.Bandwidth)
	}
	if value.Bandwidth == "narrow" || value.Bandwidth == "wide" {
		if value.ToneKind == "off" {
			return errors.New("aprs: bandwidth qualifier is not encoded when tone is off")
		}
		if value.ToneHz == nil && value.ToneBurstHz == nil {
			return errors.New("aprs: narrow/wide bandwidth requires a tone or tone-burst option")
		}
		if value.Bandwidth == "narrow" && value.ToneHz != nil && value.ToneKind != "PL" {
			return errors.New("aprs: narrow bandwidth with a tone frequency requires PL tone kind")
		}
	}
	for _, option := range value.Ranges {
		if option.Value < 0 || option.Value > 99 || (option.Unit != "m" && option.Unit != "k") || (option.Direction != "" && option.Direction != "E" && option.Direction != "W") {
			return fmt.Errorf("aprs: invalid frequency range %+v", option)
		}
	}
	return nil
}
