package tnc2

import (
	"fmt"
	"strings"

	"github.com/hujiko/aprs-go/packet"
)

func encodeFrequencyData(value *packet.FrequencyData) string {
	if value == nil {
		return ""
	}
	var parts []string
	if value.ToneKind == "off" {
		parts = append(parts, "Toff")
	} else {
		if value.ToneHz != nil {
			prefix := "T"
			if value.ToneKind == "PL" && value.Bandwidth == "narrow" {
				prefix = "t"
			} else if value.ToneKind == "CTCSS" {
				prefix = "C"
			}
			parts = append(parts, fmt.Sprintf("%s%03d", prefix, *value.ToneHz))
		}
		if value.DCSCode != nil {
			parts = append(parts, fmt.Sprintf("D%03d", *value.DCSCode))
		}
		if value.ToneBurstHz != nil {
			token := "1750"
			if value.Bandwidth == "narrow" {
				token = "l750"
			}
			parts = append(parts, token)
		}
	}
	if value.OffsetKHz != nil && *value.OffsetKHz%10 == 0 {
		offset := *value.OffsetKHz / 10
		if offset >= -999 && offset <= 999 {
			sign := "+"
			if offset < 0 {
				sign, offset = "-", -offset
			}
			parts = append(parts, fmt.Sprintf("%s%03d", sign, offset))
		}
	}
	for _, frequencyRange := range value.Ranges {
		lead := "R"
		if frequencyRange.Direction != "" {
			lead = frequencyRange.Direction
		}
		parts = append(parts, fmt.Sprintf("%s%02d%s", lead, frequencyRange.Value, frequencyRange.Unit))
	}
	if frequencyBandwidthPattern.MatchString(value.Bandwidth) {
		parts = append(parts, value.Bandwidth)
	}
	options := strings.Join(parts, " ")
	if options == "" {
		return fmt.Sprintf("%.3fMHz", value.MHz)
	}
	return fmt.Sprintf("%.3fMHz %s", value.MHz, options)
}

func encodeStormData(value *packet.StormData) string {
	if value == nil {
		return ""
	}
	var builder strings.Builder
	if value.Type != "" {
		builder.WriteByte('/')
		builder.WriteString(value.Type)
	}
	if value.SustainedWindKnots != nil {
		fmt.Fprintf(&builder, "/%03d", *value.SustainedWindKnots)
	}
	if value.GustKnots != nil {
		fmt.Fprintf(&builder, "^%03d", *value.GustKnots)
	}
	if value.PressureHectopascals != nil {
		fmt.Fprintf(&builder, "/%04d", *value.PressureHectopascals)
	}
	if value.HurricaneRadiusNM != nil {
		fmt.Fprintf(&builder, ">%03d", *value.HurricaneRadiusNM)
	}
	if value.TropicalStormRadiusNM != nil {
		fmt.Fprintf(&builder, "&%03d", *value.TropicalStormRadiusNM)
	}
	if value.GaleRadiusNM != nil {
		fmt.Fprintf(&builder, "%%%03d", *value.GaleRadiusNM)
	}
	return builder.String()
}

func encodeDAO(value *packet.DAOExtension) string {
	if value == nil {
		return ""
	}
	return "!" + string(value.Datum) + string(value.LatitudePrecision) + string(value.LongitudePrecision) + "!"
}
