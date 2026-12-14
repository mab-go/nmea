package sentence

// Fixtures shared by the checksum and parser tests. The sentences are real receiver output from
// http://www.gpsinformation.org/dale/nmea.htm#stream; the "bogus" and malformed ones are those
// sentences with their checksum or framing deliberately broken.

type fixture struct {
	title              string
	sentence           string
	actualChecksum     string // the checksum calculated over the sentence body
	advertisedChecksum string // the (wrong) checksum the sentence declares, if different
	errMsg             string // the expected error message, for malformed fixtures
}

// goodFixtures are valid sentences.
var goodFixtures = []fixture{
	{
		title:          "GPGGA from Garmin G12 (v 4.57)",
		sentence:       "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,,*75",
		actualChecksum: "75",
	},
	{
		title:          "GPGGA from Garmin eTrex Summit",
		sentence:       "$GPGGA,002454,3553.5295,N,13938.6570,E,1,05,2.2,18.3,M,39.0,M,,*7F",
		actualChecksum: "7F",
	},
	{
		title:          "GPGGA from Magellan 315 (Simulation Mode)",
		sentence:       "$GPGGA,104715.20,5100.2111,N,00500.0006,E,1,04,2.0,-0047,M,,,,*39",
		actualChecksum: "39",
	},
	{
		title:          "GPGGA from NavMan 3400 (SiRF Chipset)",
		sentence:       "$GPGGA,230611.016,3907.3813,N,12102.4635,W,0,04,5.7,507.9,M,,,,0000*11",
		actualChecksum: "11",
	},
	{
		title:          "GPGGA from Raytheon RN300",
		sentence:       "$GPGGA,171537,3350.975,N,11823.991,W,2,07,1.1,-25.8,M,,M,1.8,,D*17",
		actualChecksum: "17",
	},
	{
		title:          "GPRMC from Garmin G12 (v 4.57)",
		sentence:       "$GPRMC,183729,A,3907.356,N,12102.482,W,000.0,360.0,080301,015.5,E*6F",
		actualChecksum: "6F",
	},
	{
		title:          "GPRMC from Garmin eTrex Summit",
		sentence:       "$GPRMC,002454,A,3553.5295,N,13938.6570,E,0.0,43.1,180700,7.1,W,A*3F",
		actualChecksum: "3F",
	},
	{
		title:          "GPRMC from Magellan 315 (Simulation Mode)",
		sentence:       "$GPRMC,104715.20,A,5100.2111,N,00500.0006,E,21.7,003.0,140801,01.,W*70",
		actualChecksum: "70",
	},
	{
		title:          "GPRMC from NavMan 3400 (SiRF Chipset)",
		sentence:       "$GPRMC,230611.016,V,3907.3813,N,12102.4635,W,0.14,136.40,041002,,*04",
		actualChecksum: "04",
	},
	{
		title:          "GPRMC from Raytheon RN300",
		sentence:       "$GPRMC,171537,A,3350.975,N,11823.991,W,0.0,096.5,060401,013.0,E,D*07",
		actualChecksum: "07",
	},
}

// badChecksumFixtures are well-framed sentences whose declared checksum is wrong.
var badChecksumFixtures = []fixture{
	{
		title:              "GPGGA with bogus checksum [1/5]",
		sentence:           "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,,*A1",
		actualChecksum:     "75",
		advertisedChecksum: "A1",
	},
	{
		title:              "GPGGA with bogus checksum [2/5]",
		sentence:           "$GPGGA,002454,3553.5295,N,13938.6570,E,1,05,2.2,18.3,M,39.0,M,,*B2",
		actualChecksum:     "7F",
		advertisedChecksum: "B2",
	},
	{
		title:              "GPGGA with bogus checksum [3/5]",
		sentence:           "$GPGGA,104715.20,5100.2111,N,00500.0006,E,1,04,2.0,-0047,M,,,,*C3",
		actualChecksum:     "39",
		advertisedChecksum: "C3",
	},
	{
		title:              "GPGGA with bogus checksum [4/5]",
		sentence:           "$GPGGA,171537,3350.975,N,11823.991,W,2,07,1.1,-25.8,M,,M,1.8,,D*D4",
		actualChecksum:     "17",
		advertisedChecksum: "D4",
	},
	{
		title:              "GPGGA with bogus checksum [5/5]",
		sentence:           "$GPGGA,230611.016,3907.3813,N,12102.4635,W,0,04,5.7,507.9,M,,,,0000*E5",
		actualChecksum:     "11",
		advertisedChecksum: "E5",
	},
	{
		title:              "GPRMC with bogus checksum [1/5]",
		sentence:           "$GPRMC,183729,A,3907.356,N,12102.482,W,000.0,360.0,080301,015.5,E*A1",
		actualChecksum:     "6F",
		advertisedChecksum: "A1",
	},
	{
		title:              "GPRMC with bogus checksum [2/5]",
		sentence:           "$GPRMC,002454,A,3553.5295,N,13938.6570,E,0.0,43.1,180700,7.1,W,A*B2",
		actualChecksum:     "3F",
		advertisedChecksum: "B2",
	},
	{
		title:              "GPRMC with bogus checksum [3/5]",
		sentence:           "$GPRMC,104715.20,A,5100.2111,N,00500.0006,E,21.7,003.0,140801,01.,W*C3",
		actualChecksum:     "70",
		advertisedChecksum: "C3",
	},
	{
		title:              "GPRMC with bogus checksum [4/5]",
		sentence:           "$GPRMC,171537,A,3350.975,N,11823.991,W,0.0,096.5,060401,013.0,E,D*D4",
		actualChecksum:     "07",
		advertisedChecksum: "D4",
	},
	{
		title:              "GPRMC with bogus checksum [5/5]",
		sentence:           "$GPRMC,230611.016,V,3907.3813,N,12102.4635,W,0.14,136.40,041002,,*E5",
		actualChecksum:     "04",
		advertisedChecksum: "E5",
	},
}

// malformedFixtures are sentences that are not framed as "$<body>*hh".
var malformedFixtures = []fixture{
	{
		title:    "GPGGA without checksum indicator",
		sentence: "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,,",
		errMsg:   "malformed sentence: sentence does not contain a checksum",
	},
	{
		title:    "GPGLL with 0-digit checksum",
		sentence: "$GPGLL,3907.360,N,12102.481,W,183730,A*",
		errMsg:   "malformed sentence: there must be exactly 2 characters after \"*\" but there were 0",
	},
	{
		title:    "GPGSA without $",
		sentence: "GPGSA,A,3,02,,,07,,09,24,26,,,,,1.6,1.6,1.0*3D",
		errMsg:   "malformed sentence: character [0] must be \"$\" or \"!\" but was \"G\"",
	},
	{
		title:    "GPRMC with 1-digit checksum",
		sentence: "$GPRMC,183731,A,3907.482,N,12102.436,W,000.0,360.0,080301,015.5,E*6",
		errMsg:   "malformed sentence: there must be exactly 2 characters after \"*\" but there were 1",
	},
}
