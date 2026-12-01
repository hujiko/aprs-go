package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestParseCoordinate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  coordinate
		ok    bool
	}{
		{name: "decimal degrees", input: "52.5200,13.4050", want: coordinate{Lat: 52.52, Lon: 13.405}, ok: true},
		{name: "geo URI", input: "geo:-33.9,151.2", want: coordinate{Lat: -33.9, Lon: 151.2}, ok: true},
		{name: "whitespace", input: " 0 , -180 ", want: coordinate{Lat: 0, Lon: -180}, ok: true},
		{name: "missing longitude", input: "52.5", ok: false},
		{name: "invalid number", input: "north,13", ok: false},
		{name: "latitude out of range", input: "90.1,13", ok: false},
		{name: "longitude out of range", input: "52,180.1", ok: false},
		{name: "not finite", input: "NaN,13", ok: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCoordinate(test.input)
			if (err == nil) != test.ok {
				t.Fatalf("parseCoordinate(%q) error = %v, want success %t", test.input, err, test.ok)
			}
			if test.ok && got != test.want {
				t.Errorf("parseCoordinate(%q) = %#v, want %#v", test.input, got, test.want)
			}
		})
	}
}

func TestParseFrequencyMHz(t *testing.T) {
	tests := []struct {
		input string
		want  float64
		ok    bool
	}{
		{input: "145600000", want: 145.6, ok: true},
		{input: "145.6 MHz", want: 145.6, ok: true},
		{input: "145600 kHz", want: 145.6, ok: true},
		{input: "438.800MHz", want: 438.8, ok: true},
		{input: "not a frequency", ok: false},
	}

	for _, test := range tests {
		got, ok := parseFrequencyMHz(test.input)
		if ok != test.ok || (ok && got != test.want) {
			t.Errorf("parseFrequencyMHz(%q) = (%v, %t), want (%v, %t)", test.input, got, ok, test.want, test.ok)
		}
	}

	if got := formatFrequency("145600000"); got != "145.600MHz" {
		t.Errorf("formatFrequency() = %q, want %q", got, "145.600MHz")
	}
}

func TestDistanceMeters(t *testing.T) {
	got := distanceMeters(coordinate{Lat: 0, Lon: 0}, coordinate{Lat: 0, Lon: 1})
	const want = 111_195.0
	if delta := got - want; delta < -100 || delta > 100 {
		t.Errorf("distanceMeters() = %.1f, want about %.1f metres", got, want)
	}
}

func TestFindNearestRepeater(t *testing.T) {
	previousClient := httpClient
	httpClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.String() != overpassURL {
			t.Fatalf("unexpected Overpass request: %s %s", request.Method, request.URL)
		}
		if err := request.ParseForm(); err != nil {
			t.Fatalf("parse Overpass form: %v", err)
		}
		if query := request.Form.Get("data"); !strings.Contains(query, `"communication:amateur_radio:repeater"`) {
			t.Fatalf("Overpass query does not filter for repeaters: %s", query)
		}
		body := `{"elements":[` +
			`{"lat":52.01,"lon":13,"tags":{"communication:amateur_radio:repeater":"DB0FAR"}},` +
			`{"center":{"lat":52.001,"lon":13},"tags":{"communication:amateur_radio:repeater":"DB0NEAR","communication:amateur_radio:repeater:frequency_out":"145600000","communication:amateur_radio:repeater:shift":"-600000"}}]}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() { httpClient = previousClient })

	got, err := findNearestRepeater(context.Background(), coordinate{Lat: 52, Lon: 13})
	if err != nil {
		t.Fatalf("findNearestRepeater() error = %v", err)
	}
	if got == nil {
		t.Fatal("findNearestRepeater() = nil, want nearest repeater")
	}
	if got.call != "DB0NEAR" || got.frequency != "145.600MHz" || got.shift != "-600000" {
		t.Errorf("findNearestRepeater() = %#v, want DB0NEAR with mapped frequency and shift", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}
