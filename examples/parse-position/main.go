package main

import (
	"fmt"
	"log"

	packetmodel "github.com/hujiko/aprs-go/packet"

	"github.com/hujiko/aprs-go/tnc2"
)

// This example parses a position report and reads its decoded coordinates.
// main demonstrates parse position with the aprs-go package.
func main() {
	packet, err := tnc2.ParseStrict("N0CALL>APRS:!4903.50N/07201.75W-Test station")
	if err != nil {
		log.Fatal(err)
	}

	// PositionPacket.Latitude is about 49.0583 and Longitude about -72.0292,
	// both in decimal degrees; Comment contains "Test station". Its embedded
	// Base has Source "N0CALL" and Destination "APRS".
	position := packet.(*packetmodel.PositionPacket)
	printHeader(&position.Base)
	fmt.Printf("position: lat=%v lon=%v ambiguity=%v course=%v speed=%v altitude=%v comment=%q\n",
		position.Latitude,  // Latitude in decimal degrees: about 49.0583.
		position.Longitude, // Longitude in decimal degrees: about -72.0292.
		position.Ambiguity, // Coordinate ambiguity: 0 means full precision.
		position.Course,    // Course in degrees; 0 because none was supplied.
		position.Speed,     // Speed in knots; 0 because none was supplied.
		position.Altitude,  // Altitude in feet; 0 because none was supplied.
		position.Comment,   // Trailing comment: "Test station".
	)
	fmt.Printf("symbol: table=%q id=%q compressed=%v data-type=%q timestamp-type=%q\n",
		position.SymbolTable,   // Symbol table: "/".
		position.SymbolID,      // Symbol code: "-".
		position.Compressed,    // Whether coordinates use compressed encoding: false.
		position.DataTypeID,    // Position data type marker: "!" for this report.
		position.TimestampType, // Position timestamp type: empty because this report has no timestamp.
	)
	fmt.Printf("extensions: power=%v height=%v gain=%v directivity=%v radio-range=%v strength=%v bearing=%v number=%v df-range=%v quality=%v\n",
		position.Power,       // PHG power: 0 because no PHG extension was supplied.
		position.Height,      // Antenna height: 0 because no PHG extension was supplied.
		position.Gain,        // Antenna gain: 0 because no PHG extension was supplied.
		position.Directivity, // Antenna directivity: 0 because no PHG extension was supplied.
		position.RadioRange,  // Radio range: 0 because no range extension was supplied.
		position.Strength,    // Signal strength: 0 because no DFS extension was supplied.
		position.Bearing,     // Direction-finding bearing: 0 because none was supplied.
		position.Number,      // Direction-finding signal number: 0 because none was supplied.
		position.DfRange,     // Direction-finding range: 0 because none was supplied.
		position.Quality,     // Direction-finding quality: 0 because none was supplied.
	)
	fmt.Printf("compression: fix=%q source=%q origin=%q\n",
		position.CompressionFix,    // Compressed-position fix type: empty for uncompressed coordinates.
		position.CompressionSource, // Compression source: empty for uncompressed coordinates.
		position.CompressionOrigin, // Compression origin: empty for uncompressed coordinates.
	)
	fmt.Printf("weather=%+v weather-software=%q weather-unit=%q area=%+v frequency=%+v storm=%+v dao=%+v\n",
		position.Weather,         // Weather readings: nil because this packet has no weather extension.
		position.WeatherSoftware, // Weather software label: empty because none was supplied.
		position.WeatherUnit,     // Weather units: empty because no weather extension was supplied.
		position.AreaObject,      // Area-object descriptor: nil because this is not an area object.
		position.Frequency,       // Frequency settings, or nil when no frequency was supplied.
		position.Storm,           // Storm details: nil because none were supplied.
		position.DAO,             // DAO precision extension: nil because none was supplied.
	)
}

// printHeader prints the common source, destination, and path fields from packet.
func printHeader(packet *packetmodel.Base) {
	fmt.Printf("header: source=%q destination=%q path=%v data-type=%q timestamp=%v\n",
		packet.Source,      // Source station: "N0CALL".
		packet.Destination, // Destination: "APRS".
		packet.Path,        // Header path: empty because this sample has no path entries.
		packet.DataTypeID,  // Data type marker: "!" for an untimestamped position.
		packet.ReceivedAt,  // Receive timestamp metadata is not carried in the TNC2 input line.
	)
}
