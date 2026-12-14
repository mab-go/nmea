# Changelog

## v1.0.0

The first stable release, and the last planned one: the module is feature-complete and frozen.
For NMEA sentences other than the six below, use
[github.com/adrianmo/go-nmea](https://github.com/adrianmo/go-nmea).

### Added

- `nmea.Parse` parses a sentence of any supported type and returns its typed value
  (`*gga.GGA`, `*rmc.RMC`, …); a valid sentence of another type returns an error wrapping the new
  `sentence.ErrUnsupportedType`.
- Sentence packages `sentence/gsv` (satellites in view) and `sentence/rmc` (recommended minimum
  data), alongside GGA, GLL, GSA and VTG.
- Every sentence package accepts any talker ID (`$GPGGA`, `$GNGGA`, `$GLGSV`, …) and records it in
  a `Talker` field.
- `sentence.Optional[T]` for fields a receiver may leave empty, so an absent value is distinct from
  a real zero; it marshals to JSON `null` when absent.
- `sentence.NMEADate` (with `Time`, which combines it with an `NMEATime` into a `time.Time`), and the
  shared enums `sentence.DataStatus` and `sentence.Mode`.
- Fields added in NMEA 2.3 and 4.10 (mode indicators, navigational status, GSA system ID, GSV
  signal ID) are read when present; older and newer sentence forms both parse.
- Range checks on every value with a natural range (latitude, minutes, course, DOP, satellite
  counts and IDs, elevation, azimuth, SNR, DGPS station, …).
- Errors follow a documented contract: every error is exactly one of malformed
  (`ErrMalformedSentence`), checksum (`ErrChecksumMismatch`), unsupported (`ErrUnsupportedType`),
  wrong type (`*ParsingError` wrapping `ErrUnexpectedType`) or field (`*ParsingError`, with the
  cause in `Err` when there is one).
- Receiver quirks seen in real logs are accepted where their meaning is unambiguous, and
  documented on the affected fields: RMC magnetic variation sent as `999.9`, as a direction
  without a value, or as a single element before the mode; GGA without its last element; GSA with
  24 PRN slots or a decimal number as element [18]; GSV satellite blocks without an ID (skipped);
  and coordinates with exactly 60 minutes.
- Encapsulation sentences (`!AIVDM` and the like) are framed correctly: `nmea.Parse` reports them
  as unsupported rather than malformed.
- Tested against 31 real receiver logs from the GPSD project and cross-checked field by field with
  go-nmea (see `testdata/corpus` and `tools/crosscheck`); every parser is fuzzed.

### Changed (breaking)

- Packages are named by sentence formatter: `sentence/gpgga`, `sentence/gpgll`, `sentence/gpgsa`
  and `sentence/gpvtg` are now `sentence/gga`, `sentence/gll`, `sentence/gsa` and `sentence/vtg`,
  and their types `GGA`, `GLL`, `GSA` and `VTG`. VTG's `TrueTrack` and `MagTrack` are renamed
  `TrueCourse` and `MagneticCourse`.
- `NMEASentence.GetSentenceType()` is replaced by `TalkerID()` and `SentenceType()`.
- Latitude and longitude are signed decimal degrees in a `sentence.Optional[float64]` (south and
  west negative), not raw `ddmm.mmmm` values with separate `NorthSouth` and `EastWest` enums, which
  are removed.
- Numeric fields are `sentence.Optional[float64]` or `sentence.Optional[int]` (or plain `int` where
  the standard never leaves them empty) instead of `float32`, `int8`, `int16` and the like, and empty
  fields are absent rather than zero. Unit fields such as `AltitudeUOM` are validated and removed.
- GSA's `PRNs` is a `[]int` of the satellites used, not a `[12]int8` with zero for empty slots;
  GSA gains `SystemID`. GGA's `FixTime` and DGPS fields, and GLL's `FixTime`, are `Optional` (check
  `Valid` before use).
- `DataStatus` and `Mode`, with their constants, moved from `sentence/gpgll` to the `sentence`
  package (`sentence.DataStatus`, `sentence.Mode`), where GLL, RMC and VTG share them. VTG's own
  `gpvtg.Mode` is replaced by `sentence.Mode`, whose constants are named `<Value>Mode`:
  `gpvtg.Autonomous` is `sentence.AutonomousMode`, `NotValid` is `InvalidMode`, `Simulator` is
  `SimulatorMode`, and so on.
- `ParsingError.Segment` is an `int`, `ParsingError` is returned as a pointer (`*ParsingError`) and
  wraps its cause. Its `Error` method has a pointer receiver, so only `*ParsingError` (not a
  `ParsingError` value) implements `error`.
- Sentences are validated strictly: anything after the checksum other than line terminator
  characters, a missing address field, non-printable or reserved characters, `NaN`/`Inf`/exponents
  in numbers, coordinates without enough digits of degrees (e.g. decimal degrees), times of fewer
  than five digits, out-of-range values and unknown enum letters are errors. Addresses, enum
  letters and units are matched case-insensitively.
- Enums have three methods, `String`, `MarshalText` and `UnmarshalText`, in which the zero value
  (an empty field) is `""`, so a parsed sentence round-trips through JSON. The GSA fix modes are
  renamed `NoFixMode`, `Fix2DMode` and `Fix3DMode` (from `NoFix`, `Fix2D` and `Fix3D`), in line with
  every other enum constant.
- The minimum Go version is 1.22 (it was 1.26), and the module has no dependencies.

### Removed

- `sentence.SegmentParser` and the per-package `SegmentParser` types (the parser is now internal),
  and the `sentence/testhelp` package.
- The functions that enumer generated for each enum: `<Type>String` (use `UnmarshalText`),
  `<Type>Values`, `<Type>Strings` and `IsA<Type>`.
