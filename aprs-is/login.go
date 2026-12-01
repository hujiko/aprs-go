package aprsis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

type loginConfig struct {
	server   string
	callsign string
	passcode string
	software string
}

const maxPendingLoginBytes = 64 * 1024

func normalizeLoginConfig(server, callsign, software string, readOnly bool) (loginConfig, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		server = defaultAPRSISServer
	}
	callsign = strings.TrimSpace(callsign)
	passcode := ""
	if callsign == "" {
		if !readOnly {
			return loginConfig{}, errors.New("aprs: sending requires a callsign")
		}
		callsign, passcode = "N0CALL", "-1"
	} else {
		passcode = aprsISPasscode(callsign)
	}
	normalizedSoftware, err := normalizeSoftware(software)
	if err != nil {
		return loginConfig{}, err
	}
	if strings.ContainsAny(callsign+passcode+normalizedSoftware, "\r\n") {
		return loginConfig{}, errors.New("aprs: login fields must not contain line breaks")
	}
	return loginConfig{server: server, callsign: callsign, passcode: passcode, software: normalizedSoftware}, nil
}

func dialAPRSIS(ctx context.Context, server string) (net.Conn, error) {
	return dialAPRSISWithDialer(ctx, server, &net.Dialer{Timeout: 15 * time.Second})
}

func dialAPRSISWithDialer(ctx context.Context, server string, dialer contextDialer) (net.Conn, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	conn, err := dialer.DialContext(ctx, "tcp", server)
	if err != nil {
		return nil, fmt.Errorf("aprs: connect to %s: %w", server, err)
	}
	return conn, nil
}

func writeAPRSISLogin(conn net.Conn, callsign, passcode, software string) error {
	if _, err := fmt.Fprintf(conn, "user %s pass %s vers %s\r\n", callsign, passcode, software); err != nil {
		return fmt.Errorf("aprs: send APRS-IS login: %w", err)
	}
	return nil
}

func watchConnectionContext(ctx context.Context, conn net.Conn) (context.Context, context.CancelFunc, chan struct{}) {
	if ctx == nil {
		ctx = context.Background()
	}
	connCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		select {
		case <-connCtx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()
	return connCtx, cancel, done
}

func closeConnection(done chan struct{}, cancel context.CancelFunc, conn net.Conn) error {
	if done != nil {
		close(done)
	}
	if cancel != nil {
		cancel()
	}
	if conn != nil {
		return conn.Close()
	}
	return nil
}

// awaitLoginResponse shares APRS-IS response parsing between readers and
// senders. Packets received before the login response are returned to readers.
func awaitLoginResponse(conn net.Conn, scanner *bufio.Scanner, timeout time.Duration, callsign string, requireVerified bool, onComment func(string)) ([]string, error) {
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return nil, fmt.Errorf("aprs: set login response deadline: %w", err)
	}
	defer conn.SetReadDeadline(time.Time{})
	if scanner == nil {
		scanner = bufio.NewScanner(conn)
		scanner.Buffer(make([]byte, 4096), 1024*1024)
	}

	pending := make([]string, 0)
	pendingBytes := 0
	for scanner.Scan() {
		raw := scanner.Text()
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "#") {
			lineBytes := len(raw) + 2 // Include the CRLF line ending in the budget.
			if lineBytes > maxPendingLoginBytes-pendingBytes {
				return pending, fmt.Errorf("aprs: pre-login packet buffer exceeds %d bytes", maxPendingLoginBytes)
			}
			pending = append(pending, raw)
			pendingBytes += lineBytes
			continue
		}
		if onComment != nil {
			onComment(line)
		}
		if isLoginRejectionComment(line) {
			return pending, fmt.Errorf("aprs: APRS-IS rejected login: %s", strings.TrimSpace(strings.TrimPrefix(line, "#")))
		}
		if !strings.HasPrefix(strings.ToLower(line), "# logresp ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			return pending, fmt.Errorf("aprs: malformed APRS-IS login response: %s", line)
		}
		status := strings.TrimRight(strings.ToLower(fields[3]), ",")
		if requireVerified {
			if !strings.EqualFold(fields[2], callsign) || status != "verified" {
				return pending, fmt.Errorf("aprs: APRS-IS login must be verified to send packets: %s", strings.TrimSpace(strings.TrimPrefix(line, "#")))
			}
			return pending, nil
		}
		if status != "verified" && status != "unverified" {
			return pending, fmt.Errorf("aprs: APRS-IS rejected login: %s", strings.TrimSpace(strings.TrimPrefix(line, "#")))
		}
		return pending, nil
	}
	if err := scanner.Err(); err != nil {
		return pending, fmt.Errorf("aprs: wait for APRS-IS login response: %w", err)
	}
	return pending, errors.New("aprs: APRS-IS closed connection before sending a login response")
}
