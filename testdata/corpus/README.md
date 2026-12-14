# NMEA test corpus

Real receiver output, used by `corpus_test.go` (every line must parse, or be listed in
`expected-failures.txt` with the category of its error) and by `tools/crosscheck` (field-by-field
comparison with github.com/adrianmo/go-nmea).

## Source

Every file in `gpsd/` is copied from the regression-test logs of the GPSD project, unchanged except
that the submitters' email addresses are removed from the `# Submitter:` comment lines (their names
are kept, and no line is added or removed, so line numbers match the originals):

- Repository: https://gitlab.com/gpsd/gpsd, directory `test/daemon/`
- Commit: `233d9a6ad83279cdb00ae8eb765689e5e0f27289` (2026-12-13)
- License: BSD-2-Clause (below). Each log's own header names its receiver and, where present,
  states "This file is Copyright … by the GPSD project" or `SPDX-License-Identifier: BSD-2-clause`.
  No log carries any other notice; those notices are kept intact.

## Files

| File | Receiver | Chipset | Captured | NMEA | Talkers | No-fix lines |
|---|---|---|---|---|---|---|
| `garmin17n.log` | Garmin 17N | | 2005-03-12 | 2.3 | GP | |
| `garmin38.log` | Garmin 38 | | 2005-03-18 | 2.0 or earlier | GP | |
| `gp-320fw-2019-04-07-coldboot.log` | GPS-320FW (RF Solutions) | SE4100L + PL-6313 | 2010-10-16 | 2.x | GP | yes; also many corrupted lines |
| `GPSmap-76S.log` | Garmin GPSmap 76S (simulator mode) | | 2011-10-24 | 2.3 | GP | yes |
| `magellan315.log` | Magellan 315 | | 2005-03-12 | 2.0 or earlier | GP | |
| `navika-100-fix.log` | Navika-100 | NavIC | 2016-04-21 | 4.10 | GP | |
| `nl2008u.log` | NaviLock NL-8002U | u-blox 8 | 2015-10-10 | 4.10 | GL GN GP | |
| `oncore.log` | Motorola Oncore GT+ | | 2005-04-12 | 2.0 or earlier | GP | |
| `quectel-lc29h.log` | Quectel LC29H (EA), dual-band RTK | | 2026-11-30 | 4.10+ | GA GB GL GN GP GQ | yes |
| `quectelLC79D-1.log` | Quectel LC79D | | 2020-11-30 | 4.10+ | GA GL GN GP | |
| `skytraq-PX1172RH_DS.log` | SkyTraq PX1172RH_DS | | 2020-03-28 | 4.10+ | GA GB GL GN GP | |
| `skytraq.log` | SkyTraq S2525F8-BD-RTK (cold start) | | 2016-03-28 | 2.3 | BD GP | yes |
| `st-teseo-liv3f.log` | ST Teseo LIV3F | | 2026-03-16 | 2.3 | GL GN GP | |
| `tn200-all.log` | Rayming TripNav TN-200 | SiRF II | 2005-06-08 | 2.0 or earlier | GP | yes |
| `ublox-lea-5q.log` | u-blox LEA-5Q | | 2011-02-02 | 2.3 | GP | yes |
| `ublox-neo-m9n-nmea.log` | u-blox NEO-M9N | | 2020-07-11 | 4.10+ | GA GB GL GN GP | |
| `ublox-zed-f9p-nmea.log` | u-blox ZED-F9P (firmware HPG 1.11) | | 2019-04-12 | 4.10+ | GA GB GL GN GP | |
| `ublox-zed-f9r.log` | u-blox ZED-F9R (firmware HPS 1.30; also UBX and RTCM3 binary) | | 2025-04-11 | 4.11 (hexadecimal signal IDs) | GA GB GL GN GP | |
| `unicore-um621.log` | Unicore UM621 (loses and regains its fix) | | 2024-06-09 | 4.10+ | GA GB GL GN GP | yes |

"NMEA" is the newest version whose fields the log uses (e.g. a GSA system ID means 4.10 or
later). Every file has GGA, GSA and GSV sentences; all but `ublox-zed-f9r.log` have RMC; all but
`ublox-zed-f9r.log` and `unicore-um621.log` have GLL; and all but `garmin38.log`,
`magellan315.log`, `oncore.log`, `quectel-lc29h.log` and `unicore-um621.log` have VTG.

## Adding a log

Copy it unchanged (apart from removing personal email addresses) into a subdirectory named for its
source, add it to the table above (with its
license), and run `go test -run TestCorpus .` and `make crosscheck`. A line that fails must either
be fixed in the library or be listed in `expected-failures.txt` with the category of its error and
a reason; a difference from go-nmea must be fixed or explained in
`tools/crosscheck/KNOWN_DIFFERENCES.md`.

## GPSD license

The `COPYING` file of the GPSD project, verbatim:

```
                          COPYRIGHTS

Compilation copyright is held by the GPSD project.  All rights reserved.

GPSD project copyrights are assigned to the project lead, currently
Eric S. Raymond. Other portions of the GPSD code are Copyright
1997, 1998, 1999, 2000, 2001, 2002 by Remco Treffkorn, and others
Copyright 2005 by Eric S. Raymond.  For other copyrights, see
individual files.

                           LICENSE
              (SPDX short identifier: BSD-2-Clause)

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright
   notice, this list of conditions and the following disclaimer in the
   documentation and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
``AS IS'' AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER
OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL,
EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO,
PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```
