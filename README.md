# aprs-go

`aprs-go` is a Go library for parsing and creating APRS packets in TNC2/APRS-IS
text form, AX.25 UI frame octets and bitstreams, NRZI streams, KISS frames, and
1200-baud AFSK audio samples.

Install the library in a Go module:

```sh
go get github.com/hujiko/aprs-go
```


## Parse TNC2 packets

```go
package main

import (
	"fmt"

	"github.com/hujiko/aprs-go/tnc2"
	"github.com/hujiko/aprs-go/packet"
)

func main() {
	p, err := tnc2.ParseStrict("DB2SQL-7>APAT81,WIDE1-1,WIDE2-1,qAR,EA6VQ-15:!3934.02N/00237.54E&044/000/A=000072https\\://www\\.M5DUK.com")
	if err != nil {
		panic(err)
	}

	position := p.(*packet.PositionPacket)
	fmt.Println(position.Latitude, position.Longitude, position.Altitude)
	line, err := tnc2.Marshal(position)
	if err != nil {
		panic(err)
	}
	fmt.Println(line)
}
```

## Create packets

Call `tnc2.Marshal` to validate and encode a packet as a complete TNC2 line.
Validation covers the structured fields supported by each built-in encoder;
conflicting or out-of-range values that would otherwise be omitted, overridden,
or clamped return an error. Numeric values are rounded to the resolution defined
by APRS. Documented precedence rules, such as `ToneKind: "off"` taking priority
over tone values, remain in effect. `GenericPacket`, `BeaconPacket`,
`RawWeatherPacket`, `DirectionFindingPacket`, and `TestPacket` payloads are
opaque and receive framing checks only. Custom packet encoders must also
implement `tnc2.InformationFieldValidator`. Structured weather encoding rejects
`SnowfallLast24Hrs` because its `s` field cannot be distinguished from wind speed
by the current weather decoder.

Create a position report:

```go
position := &packet.PositionPacket{
	Base: packet.Base{
		Header: packet.Header{
			Source: "DB2SQL-7", Destination: "APAT81",
			Path:       []string{"WIDE1-1", "WIDE2-1", "EA6VQ-15"},
			QConstruct: "qAR",
		},
	},
	Latitude: 39.5667, Longitude: 2.6259,
	SymbolTable: "/", SymbolID: "&",
	Course: 44, Altitude: 72,
	Comment: `https\://www\.M5DUK.com`,
}
line, err := tnc2.Marshal(position)
if err != nil { panic(err) }
fmt.Println(line)
```

`Base.Path` excludes the q-construct itself; its associated station
remains the final path entry. `QConstruct` stores the q-construct, and formatting
places it immediately before that final entry. q-constructs are named markers,
not numeric flag combinations.

Create a directed message. `Addressee` is padded to the APRS nine-character
field, and `MessageID` is appended in the APRS `{id` form:

```go
message := &packet.MessagePacket{
	Base: packet.Base{Header: packet.Header{
		Source: "N0CALL", Destination: "APRS",
	},
	},
	Addressee: "DB2SQL-7",
	Text:      "Hello from Go",
	MessageID: "42",
}
line, err := tnc2.Marshal(message)
if err != nil { panic(err) }
fmt.Println(line)
// N0CALL>APRS::DB2SQL-7 :Hello from Go{42
```

Create a status report:

```go
status := &packet.StatusPacket{
	Base: packet.Base{Header: packet.Header{Source: "N0CALL", Destination: "APRS"}},
	Status:        "Testing aprs-go",
}
line, err := tnc2.Marshal(status)
if err != nil { panic(err) }
fmt.Println(line)
// N0CALL>APRS:>Testing aprs-go
```

Create an object report:

```go
package main

import (
	"fmt"
	"time"

	"github.com/hujiko/aprs-go/packet"
	"github.com/hujiko/aprs-go/tnc2"
)

func timePtr(value time.Time) *time.Time { return &value }

func main() {
	object := &packet.ObjectPacket{
		Base:      packet.Base{Header: packet.Header{Source: "N0CALL", Destination: "APRS"}},
		Timestamp: timePtr(time.Date(2026, time.December, 1, 12, 30, 0, 0, time.UTC)),
		Name:      "FieldTent",
		Alive:     true,
		TimestampType: "z",
		Position: packet.PositionPacket{
			Latitude: 52.52, Longitude: 13.405,
			SymbolTable: "/", SymbolID: "-",
		},
	}
	line, err := tnc2.Marshal(object)
	if err != nil {
		panic(err)
	}
	fmt.Println(line)
}
```

`Parse` returns a `Packet` and an error. It returns an error for malformed,
unknown, or partially decoded packets. Unsupported optional suffix data in
otherwise valid weather and Mic-E packets is discarded.

Use `ParseDetailed` when you need to inspect unknown or partially decoded
packets. Its `Status` and `Warnings` describe the decoder result. Unknown DTIs
are available as a `*packet.GenericPacket`, with their DTI and payload in
`DataTypeID` and `UnparsedInfo`. Opaque data addressed to a beacon destination
is returned as a `*packet.BeaconPacket` with `DecodePartial` status.
`ParseStrict` has the same behavior as `Parse` and rejects unknown or partial
results.

Type-assert the returned value to a `*packet.PositionPacket`,
`*packet.MessagePacket`, `*packet.ObjectPacket`, `*packet.StatusPacket`, or
another concrete type as appropriate.

The `ax25` package parses a byte-level AX.25 APRS UI frame with opening and closing
`0x7e` flags and a valid FCS. It returns the same packet types as `tnc2.ParseStrict`.
`ax25.MarshalAX25` encodes a packet in that format. TNC2 output remains available
through `tnc2.Marshal`.

The `tnc2` package owns APRS text parsing and encoding. It exposes `ParseDetailed`,
`ParseStrict`, `ParseFields`, and `Marshal`.
`MarshalFields` returns a strictly validated packet header and information-field
bytes for binary codecs such as AX.25.

`ax25.MarshalAX25Bits` also encodes a packet as transmission-order bits, including
the opening and closing flags and AX.25 bit stuffing. Each bit is represented
by a `bool` (`false` is 0, `true` is 1). AX.25 fields are emitted least-
significant bit first, except for the FCS, which is most-significant bit first.
`ax25.ParseAX25Bits` removes bit stuffing and parses the same bitstream format.
The `afsk` package provides `MarshalNRZI` for the corresponding NRZI level stream, starting at a low
level and toggling for each zero bit. `afsk.ParseNRZI` accepts either signal
polarity, decodes the levels, and parses the AX.25 packet.

The `kiss` package wraps the packet as a KISS data frame on port 0 with
`MarshalFrame`; `MarshalFrameOnPort` allows selecting ports 0 through 15. KISS frames carry
the AX.25 fields without HDLC flags or FCS, since the TNC adds them. KISS
special bytes are escaped automatically. `ParseFrame` removes framing and
escaping and returns both the packet and the KISS port.

`afsk.MarshalAFSK` creates mono, signed 16-bit PCM samples for 1200-baud Bell 202
AFSK. The sample rate is selected by the caller and must be at least 8000 Hz.
NRZI high levels use the 1200 Hz mark tone and low levels use the 2200 Hz space
tone. The samples contain the AX.25 opening and closing flags, but no leading
or trailing silence.

```go
import (
	"log"

	"github.com/hujiko/aprs-go/ax25"
	"github.com/hujiko/aprs-go/tnc2"
)

var frame []byte // AX.25 frame octets from an AX.25-capable interface

packet, err := ax25.ParseAX25(frame)
if err != nil {
    log.Fatal(err)
}

tnc2Line, err := tnc2.Marshal(packet)
if err != nil {
    log.Fatal(err)
}
outFrame, err := ax25.MarshalAX25(packet)
if err != nil {
    log.Fatal(err)
}
```

AX.25 source, destination, and digipeater callsigns must fit the AX.25 address
fields. APRS-IS q-construct and `TCPIP`/`TCPXX` routing entries are omitted
when creating an AX.25 frame. The byte-level API expects unstuffed frame octets.
The bitstream and NRZI APIs handle HDLC bit stuffing and NRZI encoding. KISS
framing and 1200-baud AFSK audio generation are also supported. The library
does not control a radio or key its transmitter.

## Read packet lines from stdin

The `cmd/aprs-parse` command reads packet text from stdin and prints one decoded JSON
object per packet. To try it with saved packet lines:

```sh
go run ./cmd/aprs-parse < packets.txt
```

Use `-errors-only` to print only raw packet lines that fail parsing:

```sh
go run ./cmd/aprs-parse -errors-only < packets.txt
```

## Stream packets from APRS-IS

The `cmd/aprs-receive` command connects to APRS-IS with the default unverified
read-only login and prints one decoded JSON object per packet:

```sh
go run ./cmd/aprs-receive
```

The default login is `N0CALL` with passcode `-1`. Set `APRS_CALLSIGN` or pass
`-callsign` to use your callsign; the library generates its APRS-IS passcode.
The server defaults to `rotate.aprs.net:10152`; override it with
`APRS_IS_SERVER` or `-server`. APRS-IS status lines and parse errors go to
stderr. Ctrl-C closes the connection. Add `-errors-only` to print only raw
packet lines that fail parsing.

## Send packets to APRS-IS

The `cmd/aprs-send` command constructs a `StatusPacket` and sends it to
APRS-IS using a verified login:

```sh
APRS_CALLSIGN=N0CALL \
  go run ./cmd/aprs-send -status "Testing aprs-go"
```

Set `APRS_CALLSIGN` to your verified callsign. The library generates the
APRS-IS passcode from it. The command identifies itself as
`github.com/hujiko/aprs-go 1.0`.
The server defaults to `rotate.aprs.net:10152`; override it with
`APRS_IS_SERVER` or `-server`. The status text defaults to `Testing aprs-go`.
In your own application, set `Software` to your own one-word application name
and version, such as `my-tracker 2.3.1`; do not identify your application as
`aprs-go`.

The library provides `ConnectSender` for applications that create packets
directly. Sending requires a verified login and a `Software` value containing
your one-word software name and version:

```go
import (
	"context"

	"github.com/hujiko/aprs-go/aprs-is"
	"github.com/hujiko/aprs-go/packet"
)

sender, err := aprsis.ConnectSender(ctx, aprsis.SenderConfig{
	Callsign: "N0CALL",
	// Set this to your own one-word application name and version.
	Software: "my-tracker 2.3.1",
})
if err != nil {
	return err
}
defer sender.Close()

status := &packet.StatusPacket{
	Base: packet.Base{Header: packet.Header{Source: "N0CALL", Destination: "APRS"}},
	Status:        "Testing aprs-go",
}
if err := sender.SendPacket(status); err != nil {
	return err
}
```

`SendPacket` accepts `packet.Packet`, so applications can
construct typed packet structs directly and send them without parsing packet
text.

## Connect to an APRS-IS stream

The library can also connect to an APRS-IS server and return decoded packets
one at a time. With no callsign set, it uses the standard unverified read-only
login. Set `Callsign` to use your APRS-IS login; its passcode is generated
automatically. `Software` is required and must contain a one-word name and
version separated by a space. Replace the example value with your application
name and version. `Connect` waits for the server's login response and returns
an error if the server rejects the login.

```go
import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/hujiko/aprs-go/aprs-is"
	"github.com/hujiko/aprs-go/packet"
)

func readFeed() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := aprsis.Connect(ctx, aprsis.StreamConfig{
		// Server defaults to rotate.aprs.net:10152.
		// Replace this with your software name and version.
		Software: "my-tracker 2.3.1",
		Filter: aprsis.PacketFilter{
			Types: []packet.DataTypeID{packet.DTIPosition, packet.DTIMessage},
			From:  []string{"DB2SQL-7", "M0ZPU-7"},
			To:    []string{"N0CALL"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		packet, err := stream.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		line, err := tnc2.Marshal(packet)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(line)
	}
}
```

Filter values within one field are alternatives, while `Types`, `From`, and
`To` are combined. `Types` uses APRS data type identifiers (for example `:`
for messages and `!` for positions). `From` matches packet source callsigns.
`To` matches the packet destination, directed-message addressees, and telemetry
definition addressees. Callsign matching ignores case. Leave fields empty to
accept any value for that field.

Pass the caller's context to `Connect` and cancel it to stop a blocked `Next`;
`Close` can also be called directly to stop the stream.

Parsing and formatting are based on the TNC2 packet form described in the
[APRS Protocol Reference](https://www.aprs.org/doc/APRS101.PDF) and the
[APRS 1.2 addendum proposals](https://www.aprs.org/aprs12.html).
