// repeater-finder is an APRS-IS message bot. Send it "latitude,longitude"
// (or "geo:latitude,longitude") or an address; it replies with the nearest
// OpenStreetMap-mapped amateur radio repeater within 50 km.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	aprsis "github.com/hujiko/aprs-go/aprs-is"
	packetmodel "github.com/hujiko/aprs-go/packet"
)

const (
	// Set this to the verified callsign used by your APRS-IS account.
	botCallsign = "YOURCALL-13"
	// software identifies this program in APRS-IS login records.
	software = "aprs-repeater-finder 1.0"

	// aprsISServer is the APRS-IS endpoint used for both receiving and sending.
	aprsISServer = "rotate.aprs.net:10152"
)

// main receives directed requests, looks up repeater information, and replies.
func main() {
	if strings.EqualFold(botCallsign, "YOURCALL-13") {
		log.Fatal("edit botCallsign in main.go and set it to your verified APRS-IS callsign")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config := aprsis.StreamConfig{
		Server:   aprsISServer,
		Callsign: botCallsign,
		Software: software,
		Filter: aprsis.PacketFilter{
			// Process only APRS messages addressed to this bot callsign.
			Types: []packetmodel.DataTypeID{packetmodel.DTIMessage},
			To:    []string{botCallsign},
		},
		OnComment: func(line string) { log.Printf("APRS-IS: %s", line) },
	}

	// Reconnect with exponential backoff, capped at one minute. A stable
	// connection resets the delay so a later outage gets a quick first retry.
	delay := time.Second
	for ctx.Err() == nil {
		stream, err := aprsis.Connect(ctx, config)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("connect to APRS-IS: %v; retrying in %s", err, delay)
			if !sleepContext(ctx, delay) {
				return
			}
			delay = nextDelay(delay)
			continue
		}
		log.Printf("connected to APRS-IS as %s", botCallsign)
		connectedAt := time.Now()

		for ctx.Err() == nil {
			result, err := stream.Next()
			if err != nil {
				if ctx.Err() == nil && !errors.Is(err, io.EOF) {
					log.Printf("APRS-IS stream: %v", err)
				}
				break
			}
			message, ok := result.Packet.(*packetmodel.MessagePacket)
			if !ok || message.Ack != "" || message.Reject != "" {
				continue
			}
			if err := handleMessage(ctx, message); err != nil {
				log.Printf("handle message from %s: %v", message.Source, err)
			}
		}
		_ = stream.Close()
		if ctx.Err() != nil {
			return
		}
		if time.Since(connectedAt) >= time.Minute {
			delay = time.Second
		}
		log.Printf("APRS-IS connection ended; reconnecting in %s", delay)
		if !sleepContext(ctx, delay) {
			return
		}
		delay = nextDelay(delay)
	}
}

// handleMessage acknowledges a directed APRS message, resolves its location,
// finds the closest mapped repeater, and sends a result to the sender.
func handleMessage(ctx context.Context, incoming *packetmodel.MessagePacket) error {
	if incoming.MessageID != "" {
		if err := sendAcknowledgement(ctx, incoming.Source, incoming.MessageID); err != nil {
			log.Printf("acknowledge message from %s: %v", incoming.Source, err)
		}
	}
	request := strings.TrimSpace(incoming.Text)
	if request == "" {
		return sendReply(ctx, incoming.Source, "Send lat,lon or an address")
	}
	point, err := parseCoordinate(request)
	if err != nil {
		point, err = geocodeAddress(ctx, request)
		if err != nil {
			return sendReply(ctx, incoming.Source, "Location not found; send lat,lon or a clearer address")
		}
	}

	nearest, err := findNearestRepeater(ctx, point)
	if err != nil {
		return sendReply(ctx, incoming.Source, "Repeater lookup failed; please try again later")
	}
	if nearest == nil {
		return sendReply(ctx, incoming.Source, "No mapped repeater within 50 km (OpenStreetMap)")
	}

	parts := []string{nearest.call}
	if nearest.frequency != "" {
		if outputMHz, ok := parseFrequencyMHz(nearest.frequency); ok {
			if shiftHz, err := strconv.ParseFloat(strings.TrimSpace(nearest.shift), 64); err == nil {
				// OSM defines shift as the algebraic offset from output to input frequency.
				parts = append(parts, fmt.Sprintf("out %.3f in %.3fMHz", outputMHz, outputMHz+shiftHz/1e6))
			} else {
				parts = append(parts, "out "+nearest.frequency)
			}
		} else {
			parts = append(parts, "out "+nearest.frequency)
		}
	}
	parts = append(parts, fmt.Sprintf("%.1fkm", nearest.distance/1000), "OSM")
	return sendReply(ctx, incoming.Source, truncateMessage(strings.Join(parts, " ")))
}

// sendReply opens a verified APRS-IS sender and delivers one directed message.
func sendReply(ctx context.Context, recipient, text string) error {
	sender, err := aprsis.ConnectSender(ctx, aprsis.SenderConfig{
		Server: aprsISServer, Callsign: botCallsign, Software: software,
		OnComment: func(line string) { log.Printf("APRS-IS sender: %s", line) },
	})
	if err != nil {
		return fmt.Errorf("connect sender: %w", err)
	}
	defer sender.Close()
	message := &packetmodel.MessagePacket{
		Base:      packetmodel.Base{Header: packetmodel.Header{Source: botCallsign, Destination: "APRS"}},
		Addressee: recipient,
		Text:      truncateMessage(text),
	}
	return sender.SendPacket(message)
}

// sendAcknowledgement confirms receipt when the incoming message has an ID.
func sendAcknowledgement(ctx context.Context, recipient, messageID string) error {
	sender, err := aprsis.ConnectSender(ctx, aprsis.SenderConfig{
		Server: aprsISServer, Callsign: botCallsign, Software: software,
	})
	if err != nil {
		return fmt.Errorf("connect sender: %w", err)
	}
	defer sender.Close()
	ack := &packetmodel.MessagePacket{
		Base:      packetmodel.Base{Header: packetmodel.Header{Source: botCallsign, Destination: "APRS"}},
		Addressee: recipient,
		Ack:       messageID,
	}
	return sender.SendPacket(ack)
}

// truncateMessage keeps a reply within the APRS 67-octet message body limit.
func truncateMessage(text string) string {
	// APRS directed-message bodies are limited to 67 octets.
	runes := []rune(text)
	var result strings.Builder
	for _, r := range runes {
		if result.Len()+len(string(r)) > 67 {
			break
		}
		result.WriteRune(r)
	}
	return result.String()
}

// parseCoordinate accepts decimal latitude,longitude, optionally prefixed geo:.
func parseCoordinate(value string) (coordinate, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(strings.ToLower(value), "geo:")
	parts := strings.Split(value, ",")
	if len(parts) != 2 {
		return coordinate{}, errors.New("expected latitude,longitude")
	}
	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return coordinate{}, err
	}
	lon, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return coordinate{}, err
	}
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 ||
		math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return coordinate{}, errors.New("coordinates are out of range")
	}
	return coordinate{Lat: lat, Lon: lon}, nil
}

// nextDelay doubles a reconnect delay without exceeding one minute.
func nextDelay(delay time.Duration) time.Duration {
	delay *= 2
	if delay > time.Minute {
		return time.Minute
	}
	return delay
}

// sleepContext waits for a retry delay or returns early on cancellation.
func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
