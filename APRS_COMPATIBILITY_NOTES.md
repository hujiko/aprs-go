# APRS Compatibility Notes

## Position timestamps sent as `HHMMSSz`

Some APRS station software appears to send a position timestamp as `HHMMSSz`,
using `z` where the APRS HMS form requires `h`. For example:

```text
IR9AY>APRS,TCPIP*,qAC,T2KA:@185501z3741.40N/01301.70Er/A=001968 R3 IR9AY Ripetitore Multiprotocollo DMR CC1 & C4FM (145.675 -600) Sez.E.R.A. Agrigento
```

The likely intended timestamp is 18:55:01 UTC. Under the standard `z` format,
the same digits mean day 18 at 55:01 UTC, which has an invalid hour. APRS uses
`HHMMSSh` for hours, minutes, and seconds.

`tnc2.ParseStrict` rejects this nonstandard timestamp. `tnc2.ParseDetailed`
tries the timestamp as `HHMMSS` only when its standard `DDHHMMz` interpretation
is invalid and the clock values are in range. It returns the decoded position
with `DecodePartial` status and a warning. The recovered timestamp is stored as
HMS, so `tnc2.Marshal` writes the standard `h` suffix instead of preserving
the original `z` suffix. Valid `DDHHMMz` timestamps are interpreted normally.

## Object packets with the invalid timestamp `000000z`

Some object packets for fixed club, repeater, or APRS-IS server entries use
`000000z` as their timestamp. In the APRS `DDHHMMz` format, the first two
digits are the day of the month, so day `00` is invalid. The `z` suffix does
not make this an HMS timestamp.

APRS 1.2 defines `111111z` as the special timestamp for a permanent object.
`000000z` has no corresponding permanent-object meaning. See [APRS 1.2:
Permanent Objects](https://raw.githubusercontent.com/wb2osz/aprsspec/main/APRS12c.pdf#page=117)
and the [APRS reference: Object Format](https://www.aprs.org/doc/APRS101.PDF#page=68).

The remaining fields may form an otherwise normal object position, but the
timestamp is invalid. The parser preserves the complete information field as
an opaque `StatusPacket` fallback, so it can be re-encoded byte-for-byte; it
does not decode the packet as an object or reinterpret `000000z` as either a
valid time or the permanent-object marker. Since `ParseStrict` accepts this
fallback, the audit command no longer records it as a strict rejection.

## Free-form text with an unrecognized DTI

Some stations send plain identification or beacon text as the APRS information
field without a recognized APRS packet format. For example, this packet from
`strict-rejected.txt` begins its information field with `K`:

```text
K4KTR-3>APTT4,WIDE1-1,WIDE2-1,qAR,N1DTA-12:K4KTR DIGI RPTR
```

The first information-field character is the DTI. Here `K` is not a DTI this
parser recognizes, and the remaining text does not identify a standard packet
type. Similar entries in the capture start with `P` or `U` and contain text
such as `PARM.` or `UNIT.` outside the APRS message format that the parser
supports.

There is no safe standard DTI to substitute. If the sender intended a status
packet, the conventional DTI would be `>`; if it intended a message, it would
use `:` and an addressee. The parser cannot infer that intent from the text,
and replacing `K` with `>` would change the packet.

APRS 1.2 allows applications to treat otherwise unrecognized packets as status
reports. `tnc2.ParseDetailed` and `tnc2.ParseStrict` return unknown and
malformed information fields as opaque `StatusPacket`s with `OpaqueFallback`
set (`DecodeOpaque`). The `Status` field contains the entire original
information field, including its DTI and any non-printable bytes, so it can be
marshaled back byte-for-byte without rewriting it as a `>` status packet.
Malformed TNC2 headers and embedded line breaks still return errors.
