package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// searchRadius limits the nearest-repeater search to 50 kilometres.
	searchRadius = 50_000 // metres
	// overpassURL serves the nearby OSM repeater query.
	overpassURL = "https://overpass-api.de/api/interpreter"
	// nominatimURL converts user-entered addresses to coordinates.
	nominatimURL = "https://nominatim.openstreetmap.org/search"
	// osmUserAgent identifies this example to the public OSM services.
	osmUserAgent = "aprs-go-repeater-finder/1.0 (https://github.com/hujiko/aprs-go)"
)

// httpClient bounds how long the bot waits for an OSM service response.
var httpClient = &http.Client{Timeout: 20 * time.Second}

// coordinate stores latitude and longitude in decimal degrees.
type coordinate struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// overpassResponse contains the mapped repeater elements returned by Overpass.
type overpassResponse struct {
	Elements []struct {
		Lat    float64           `json:"lat"`
		Lon    float64           `json:"lon"`
		Center *coordinate       `json:"center"`
		Tags   map[string]string `json:"tags"`
	} `json:"elements"`
}

// repeater holds the identifying and radio details needed for an APRS reply.
type repeater struct {
	call      string
	frequency string
	shift     string
	distance  float64
}

// geocodeAddress turns a one-off user address into coordinates with Nominatim.
// It identifies this client and spaces requests to respect the public service limit.
func geocodeAddress(ctx context.Context, address string) (coordinate, error) {
	// The public Nominatim service has a strict application-wide rate limit.
	// This simple delay is per process; larger deployments should use a shared
	// limiter or a geocoding provider intended for their traffic.
	select {
	case <-ctx.Done():
		return coordinate{}, ctx.Err()
	case <-time.After(time.Second):
	}
	query := url.Values{"q": {address}, "format": {"jsonv2"}, "limit": {"1"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, nominatimURL+"?"+query.Encode(), nil)
	if err != nil {
		return coordinate{}, err
	}
	req.Header.Set("User-Agent", osmUserAgent)
	response, err := httpClient.Do(req)
	if err != nil {
		return coordinate{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return coordinate{}, fmt.Errorf("Nominatim returned %s", response.Status)
	}
	var results []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&results); err != nil {
		return coordinate{}, err
	}
	if len(results) == 0 {
		return coordinate{}, errors.New("no address match")
	}
	lat, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return coordinate{}, err
	}
	lon, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return coordinate{}, err
	}
	return coordinate{Lat: lat, Lon: lon}, nil
}

// findNearestRepeater queries tagged OSM objects and selects the nearest one.
// For ways and relations it measures from Overpass's returned center point.
func findNearestRepeater(ctx context.Context, point coordinate) (*repeater, error) {
	query := fmt.Sprintf(`[out:json][timeout:15];nwr(around:%d,%.7f,%.7f)["communication:amateur_radio:repeater"];out center tags;`, searchRadius, point.Lat, point.Lon)
	form := url.Values{"data": {query}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, overpassURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", osmUserAgent)
	response, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Overpass returned %s", response.Status)
	}
	var result overpassResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 5<<20)).Decode(&result); err != nil {
		return nil, err
	}

	var nearest *repeater
	for _, element := range result.Elements {
		location := coordinate{Lat: element.Lat, Lon: element.Lon}
		if element.Center != nil {
			location = *element.Center
		}
		distance := distanceMeters(point, location)
		if nearest != nil && distance >= nearest.distance {
			continue
		}
		tags := element.Tags
		call := firstNonEmpty(tags["communication:amateur_radio:repeater"], tags["communication:amateur_radio:callsign"], tags["name"])
		if call == "" {
			call = "repeater"
		}
		nearest = &repeater{
			call:      call,
			frequency: formatFrequency(tags["communication:amateur_radio:repeater:frequency_out"]),
			shift:     tags["communication:amateur_radio:repeater:shift"],
			distance:  distance,
		}
	}
	return nearest, nil
}

// formatFrequency converts an OSM frequency value to a compact MHz string.
func formatFrequency(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if mhz, ok := parseFrequencyMHz(value); ok {
		return strconv.FormatFloat(mhz, 'f', 3, 64) + "MHz"
	}
	return value
}

// parseFrequencyMHz converts an OSM Hz, kHz, or MHz value into MHz.
func parseFrequencyMHz(value string) (float64, bool) {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(value)))
	if len(fields) == 1 {
		// A unit suffix without whitespace is common in manually edited tags.
		for _, unit := range []string{"mhz", "khz", "hz"} {
			if strings.HasSuffix(fields[0], unit) {
				fields = []string{strings.TrimSuffix(fields[0], unit), unit}
				break
			}
		}
	}
	if len(fields) < 1 || len(fields) > 2 {
		return 0, false
	}
	n, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, false
	}
	unit := "hz" // OSM stores frequency_out in Hz when no unit is written.
	if len(fields) == 2 {
		unit = fields[1]
	}
	switch unit {
	case "hz":
		return n / 1e6, true
	case "khz":
		return n / 1e3, true
	case "mhz":
		return n, true
	default:
		return 0, false
	}
}

// distanceMeters returns the great-circle distance between two coordinates.
func distanceMeters(a, b coordinate) float64 {
	const earthRadius = 6_371_000
	lat1, lat2 := a.Lat*math.Pi/180, b.Lat*math.Pi/180
	dLat := (b.Lat - a.Lat) * math.Pi / 180
	dLon := (b.Lon - a.Lon) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return earthRadius * 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
}

// firstNonEmpty returns the first value that contains non-whitespace text.
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
