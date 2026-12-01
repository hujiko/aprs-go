# APRS examples

Each directory contains a small, runnable Go program. From the repository root,
run one with `go run ./examples/<name>`. The `create-afsk-stream` example is a
separate module so its sound-device dependency stays out of the library module;
run it with `go -C examples/create-afsk-stream run .`.

## Parse packets

- `parse-position` — read coordinates and a comment from a position report.
- `parse-message` — read a directed message and its message ID.
- `parse-message-ax25` — read a directed message from an AX.25 UI frame.
- `parse-nrzi` — decode and read a directed message from an AX.25 NRZI stream.
- `parse-kiss` — read a directed message from a KISS data frame.
- `parse-status` — read a station status report.
- `parse-telemetry` — read telemetry values and digital bits.
- `parse-third-party` — inspect an encapsulated packet.
- `parse-unknown` — preserve and print a packet with an unrecognized data type.

## Receive live packets

- `receive-stream` — connect with the default read-only login and print decoded packets.
- `receive-filter-stream` — receive selected packet types, source callsigns, and recipients.
- `receive-raw-stream` — keep the original TNC2 line, including when parsing fails.
- `repeater-finder` — run an APRS-IS message bot that looks up the nearest mapped amateur radio repeater.

Run any of these from the repository root with `go run ./examples/<name>`. The
stream examples connect to `rotate.aprs.net:10152`; edit `StreamConfig.Server`
in the example to use another APRS-IS server. The library uses the unverified
`N0CALL`/`-1` login unless a callsign is provided. To use your own APRS-IS
login, set `Callsign` in `StreamConfig`; its passcode is generated
automatically. `Software` is required. The examples use the placeholder
`my-tracker 2.3.1`; replace it with your own one-word application name and
version, separated by a space.

In `PacketFilter`, entries within each field are ORed: a packet can match any
listed type, source, or recipient. `To` matches the packet destination, a
directed-message addressee, or a telemetry-definition addressee. Populated
fields are ANDed: when both `From` and `To` are set, a packet must match both.
If only `From` is set, only the source is restricted; if only `To` is set, only
the destination or one of those addressees is restricted. Omit a field (or
leave its slice empty) to accept any value for that field. Omit `Types` to
accept all packet types.

### Repeater finder bot

`repeater-finder` listens for directed messages addressed to its configured
callsign, then replies with the nearest OpenStreetMap-mapped amateur radio
repeater within 50 km. Send either decimal coordinates (`52.5200,13.4050`, or
`geo:52.5200,13.4050`) or a one-off address search. It returns the repeater
callsign, output and calculated input frequencies when mapped, and distance.
Replies identify the data source as OSM.

Before running it, edit `botCallsign` in `examples/repeater-finder/main.go` to
your verified APRS-IS callsign. The program uses a verified APRS-IS login for
both receiving and sending. Run it from the repository root with
`go run ./examples/repeater-finder`.

Address lookup uses the public Nominatim service and waits at least one second
before each address request. This is only a per-process limit; for a shared or
high-volume bot, use a geocoder with a suitable service agreement or a shared
rate limiter. The OpenStreetMap public services have limited capacity. Repeater
coverage and frequency fields depend on community mapping and may be incomplete
or out of date; verify operating details before transmitting. OpenStreetMap data
is © OpenStreetMap contributors and available under the Open Database License
(ODbL); see [the OSM copyright page](https://www.openstreetmap.org/copyright).

`Types` accepts these APRS data type identifier constants:

| Constant | Wire character | Packet type |
| --- | --- | --- |
| `DTIPosition` | `!` | Position, no timestamp |
| `DTIPositionMessaging` | `=` | Messaging-capable position, no timestamp |
| `DTITimestampedPosition` | `/` | Timestamped position |
| `DTITimestampedPositionMessaging` | `@` | Timestamped, messaging-capable position |
| `DTIMessage` | `:` | Message |
| `DTIObject` | `;` | Object |
| `DTIItem` | `)` | Item |
| `DTIThirdParty` | `}` | Third-party encapsulation |
| `DTIUserDefined` | `{` | User-defined data |
| `DTIStatus` | `>` | Status |
| `DTIStationCapabilities` | `<` | Station capabilities |
| `DTITelemetry` | `T` | Telemetry |
| `DTIPositionlessWeather` | `_` | Positionless weather |
| `DTIPeetBrosWeather` | `#` | Peet Bros weather |
| `DTICompleteWeather` | `*` | Complete weather |
| `DTINMEA` | `$` | NMEA |
| `DTIMicEOld` | `` ` `` | Old Mic-E |
| `DTIMicE` | `'` | Mic-E |
| `DTIQuery` | `?` | Query |
| `DTIDirectionFinding` | `%` | Direction finding |
| `DTIMaidenheadBeacon` | `[` | Maidenhead beacon |
| `DTITest` | `,` | Test |

To receive more than one type, put multiple constants in `Types`, for example
`[]packet.DataTypeID{packet.DTIMessage, packet.DTIPosition}`. `DataTypeID` is open to
custom values, so an unrecognized identifier can also be selected directly.

## Generate packets

- `create-position` — build a position report from typed fields.
- `create-message` — build a directed message with a message ID.
- `create-message-ax25` — format a directed message as TNC2 and AX.25.
- `create-nrzi` — encode a directed message as a bit-stuffed AX.25 NRZI stream.
- `create-afsk-wav` — write a directed message as 1200-baud AFSK audio in a WAV file.
- `create-afsk-stream` — stream a directed message as 1200-baud AFSK audio to the default sound device (`go -C examples/create-afsk-stream run .`).
- `create-kiss` — wrap a directed message as a KISS data frame.
- `create-status` — build a status report.
- `create-object` — build a named object report.
- `create-telemetry` — build a telemetry report.

The AX.25 octet examples use unstuffed frame octets with opening and closing
flags and an FCS. The NRZI examples include AX.25 bit stuffing, and the KISS
examples create or parse KISS data frames.

## Create AFSK audio

Both examples create a directed APRS message, encode it as 1200-baud Bell 202
AFSK, and use a 48000 Hz sample rate. The library's `MarshalAFSK` function
accepts the sample rate as an argument and returns mono, signed 16-bit PCM
samples.

- `create-afsk-wav` writes those samples to `message.wav`. Run it from the
  repository root with `go run ./examples/create-afsk-wav`.
- `create-afsk-stream` sends the samples to the default audio device. Run it
  with `go -C examples/create-afsk-stream run .`. Its separate Go module keeps
  the Oto sound-device dependency out of the main module.

## Send packets to APRS-IS

- `send-status` — send a station status report.
- `send-position` — send a position report.
- `send-message` — send a directed message.

Before running a send example, replace `YOURCALL` in its `main.go` with your
verified APRS-IS callsign. The library generates the passcode automatically.
Replace the example `Software` value with your software name and version.
The examples connect to `rotate.aprs.net:10152` by default. Each example sends
one packet when run.

The examples create and parse TNC2/APRS-IS text, AX.25 frames, NRZI streams,
KISS data frames, and AFSK audio; some also connect to APRS-IS to receive or
send packets.
