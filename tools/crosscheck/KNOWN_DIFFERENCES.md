# Known differences from go-nmea

`crosscheck` compares `github.com/mab-go/nmea` with
[`github.com/adrianmo/go-nmea`](https://github.com/adrianmo/go-nmea) v1.11.0 over every line of
`testdata/corpus`. A difference fails the run unless a rule below explains it. Each rule has an ID
that `explain.go` returns for exactly the differences the rule describes.

## How results are compared

These are mappings between the two APIs, not differences:

- **Absent values.** go-nmea has no notion of an absent value, so a mab-go/nmea `Optional` that is
  absent (`Valid == false`) matches go-nmea's zero value (`0`, `""`, or a `Time` with
  `Valid == false`). A present value never matches a missing one.
- **Coordinates** match within 1e-7 degrees (about 1 cm): the libraries convert `ddmm.mmmm` to
  degrees with different floating-point arithmetic. Every other number must match exactly.
- **Enums** are compared by their NMEA text (`"A"`, `"3"`, …); a mab-go/nmea zero value (an empty
  field) matches `""`.
- **GSA satellite IDs** are compared as numbers: go-nmea keeps the text (`"03"`), mab-go/nmea an
  `int` (`3`).
- **DGPS fields** of GGA are compared as numbers: go-nmea keeps the text.
- **GSV satellites** are compared as ID/elevation/azimuth/SNR numbers, in order. go-nmea keeps a
  block whose four fields are all empty (as zeros), while mab-go/nmea skips it, so go-nmea's
  all-zero blocks are left out of the comparison.

## Rules

### KD1: GGA fix qualities 7 and 8

go-nmea rejects a GGA sentence whose fix quality is 7 (manual input mode) or 8 (simulator mode),
which NMEA 2.3 added; it accepts only 0 to 6. mab-go/nmea accepts them as `ManualInputFixQuality`
and `SimulationFixQuality`. In the corpus, the Garmin GPSmap 76S sends fix quality 8 throughout
its simulator-mode capture.

### KD2: GSV satellite fields that do not form whole blocks

go-nmea accepts a GSV sentence whose satellite fields are not a whole number of 4-field blocks (plus
an optional signal ID), reading what it can. mab-go/nmea rejects it with a field error at the first
segment of the partial block, because the fields cannot be assigned to satellites reliably. In the
corpus, the GPS-320FW cold-boot log has one such line (`$GPGSV,3,3,12,2,40,16,00,090,*72`), which
its header notes as a malformed sentence with a good checksum.

## Differences that the corpus does not contain

mab-go/nmea validates more than go-nmea does. These differences were checked by hand against
go-nmea v1.11.0, but no rule exempts them: if a corpus line ever shows one, the run fails so that
the line can be reviewed (and a rule added if the difference is deliberate).

| Input | go-nmea | mab-go/nmea |
|---|---|---|
| Negative DOP, satellite count or DGPS age | accepts | rejects (field error) |
| `NaN`, `Inf`, exponents (`1e1`) in numbers | accepts | rejects |
| Latitude or longitude with 60 or more minutes (`4860.000`) | accepts | rejects |
| Unit letter other than the expected one (GGA altitude `F`) | accepts | rejects |
| GSA satellite ID `0` | accepts | rejects (IDs start at 1) |
| GSA system ID or GSV signal ID of more than one digit (`10`) | reads it as hexadecimal (16) | rejects: NMEA defines a single hexadecimal digit |
| RMC or VTG course above 360, GSV elevation above 90 or azimuth above 359 | accepts | rejects |
| RMC or VTG mode letter, or VTG unit letter, that NMEA does not define | accepts | rejects |
| RMC magnetic variation without its direction (or the reverse) | accepts | rejects, as for coordinates |
| RMC date that does not exist (`320598`) | accepts | rejects |
| Negative RMC or VTG speed | accepts | rejects |
| GSV satellite block with values but no satellite ID | accepts | rejects |
| GSV sentence with more than 4 satellite blocks | accepts | rejects |
| GSV message number greater than the number of messages | accepts | rejects |
| GLL mode letter that NMEA does not define | accepts | rejects |
| Lower-case sentence (`$gpgga,…`) | rejects | accepts |
| GLL without the time and status fields (NMEA 1.5) | rejects | accepts |

Both libraries reject an out-of-range latitude or longitude, such as the placeholder position
`36000.0000,N,72000.0000,E` that the Rayming TN-200 (SiRF II) sends before it has a fix.
