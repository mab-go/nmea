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

### KD3: RMC magnetic variation above 180 degrees

mab-go/nmea reads an RMC magnetic variation above 180 degrees as absent: no variation exceeds 180,
and some receivers send such a value to mean "not available". go-nmea returns the value. In the
corpus, the Caterpillar MS352 sends `999.9000,E` in every RMC sentence.

### KD4: GSA with more than 12 PRN slots

mab-go/nmea reads a GSA sentence of more than 19 elements as having more than 12 PRN slots,
followed by the three DOPs (and no system ID). go-nmea reads 12 slots and then takes the DOPs from
elements [15] to [17], which are further slots: it reports DOPs of 0 (empty slots) or satellite
IDs, and drops the PRNs after the 12th. In the corpus, the NAVIOR-24 CH-4701 sends 24 slots in
every GSA sentence (gpsd documents this receiver).

### KD5: RMC with a single magnetic variation element

Some receivers send one magnetic variation element (empty, or a number without a direction)
followed by the mode, so that a 12-element RMC sentence ends in a mode letter rather than a
direction. mab-go/nmea reads element [11] as the mode when it is a mode letter other than "E" or
"W", and leaves the magnetic variation absent. go-nmea rejects the sentence ("invalid direction").
In the corpus, the Saab R4 (`,,A`) and the Motorola T805 (`,0,A` and `,0,N`) send this form.

### KD6: GGA without element [14]

mab-go/nmea reads the DGPS station ID (element [14]) only if it is present. go-nmea rejects a GGA
sentence of 14 elements ("invalid dgps id: index out of range"). In the corpus, the Saab R4 sends
this form.

### KD7: GSA element [18] with a decimal number

The SiRF TriG sends a decimal number (e.g. `3.3`) as GSA element [18], where NMEA 4.10 puts the
system ID. mab-go/nmea checks it as a decimal and leaves the system ID absent; go-nmea rejects the
sentence ("invalid system ID"). In the corpus, the AtlasVI/PrimaII (SiRF TriG) sends it in its
GPGSA and BDGSA sentences.

### KD8: GSV satellite block without an ID

mab-go/nmea skips a satellite block whose ID is empty (after checking its other elements), because
its values cannot be attributed to a satellite. go-nmea keeps it as a satellite with ID 0. In the
corpus, the Quectel EG25-G sends one such block (`,,56,279,`).

## Differences that the corpus does not contain

mab-go/nmea validates more than go-nmea does. These differences were checked by hand against
go-nmea v1.11.0, but no rule exempts them: if a corpus line ever shows one, the run fails so that
the line can be reviewed (and a rule added if the difference is deliberate).

| Input | go-nmea | mab-go/nmea |
|---|---|---|
| Negative DOP, satellite count or DGPS age | accepts | rejects (field error) |
| `NaN`, `Inf`, exponents (`1e1`) in numbers | accepts | rejects |
| Latitude or longitude with more than 60 minutes (`4860.500`) | accepts | rejects (exactly 60 is accepted) |
| Latitude with fewer than 4, or longitude fewer than 5, integer digits (`48.1173`) | accepts, as minutes | rejects |
| Unit letter other than the expected one (GGA altitude `F`) | accepts | rejects |
| GSA satellite ID `0` | accepts | rejects (IDs start at 1) |
| GSA system ID or GSV signal ID of more than one digit (`10`) | reads it as hexadecimal (16) | rejects: NMEA defines a single hexadecimal digit |
| RMC or VTG course above 360, GSV elevation above 90 or azimuth above 359 | accepts | rejects |
| RMC or VTG mode letter, or VTG unit letter, that NMEA does not define | accepts | rejects |
| RMC magnetic variation without its direction, in a sentence of 13 or more elements | accepts | rejects |
| RMC date that does not exist (`320598`), or is not six digits (`2208-1`, from a GPS week-rollover bug) | accepts | rejects |
| Negative RMC or VTG speed | accepts | rejects |
| GSV sentence with more than 4 satellite blocks | accepts | rejects |
| GSV message number greater than the number of messages | accepts | rejects |
| GLL mode letter that NMEA does not define | accepts | rejects |
| Lower-case sentence (`$gpgga,…`) | rejects | accepts |
| GLL without the time and status fields (NMEA 1.5) | rejects | accepts |

Both libraries reject an out-of-range latitude or longitude, such as the placeholder position
`36000.0000,N,72000.0000,E` that the Rayming TN-200 (SiRF II) sends before it has a fix.
