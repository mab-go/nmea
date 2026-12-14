package main

import (
	"fmt"
	"strings"

	gonmea "github.com/adrianmo/go-nmea"
	"github.com/mab-go/nmea/sentence"
	"github.com/mab-go/nmea/sentence/gsv"
	"github.com/mab-go/nmea/sentence/rmc"
	"github.com/mab-go/nmea/sentence/vtg"
)

func compareRMC(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*rmc.RMC), theirs.(gonmea.RMC)
	c := &comparison{}
	c.time("FixTime", m.FixTime, t.Time)
	c.text("DataStatus", enumText(int(m.DataStatus), m.DataStatus.String()), t.Validity)
	c.float("Latitude", m.Latitude, t.Latitude, coordinateTolerance)
	c.float("Longitude", m.Longitude, t.Longitude, coordinateTolerance)
	c.float("SpeedKnots", m.SpeedKnots, t.Speed, 0)
	c.float("Course", m.Course, t.Course, 0)
	c.date("Date", m.Date, t.Date)
	c.float("MagneticVariation", m.MagneticVariation, t.Variation, 0)
	c.text("Mode", enumText(int(m.Mode), m.Mode.String()), t.FFAMode)
	c.text("NavStatus", enumText(int(m.NavStatus), m.NavStatus.String()), t.NavStatus)

	return c.diffs
}

func compareVTG(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*vtg.VTG), theirs.(gonmea.VTG)
	c := &comparison{}
	c.float("TrueCourse", m.TrueCourse, t.TrueTrack, 0)
	c.float("MagneticCourse", m.MagneticCourse, t.MagneticTrack, 0)
	c.float("SpeedKnots", m.SpeedKnots, t.GroundSpeedKnots, 0)
	c.float("SpeedKmh", m.SpeedKmh, t.GroundSpeedKPH, 0)
	c.text("Mode", enumText(int(m.Mode), m.Mode.String()), t.FFAMode)

	return c.diffs
}

func compareGSV(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*gsv.GSV), theirs.(gonmea.GSV)
	c := &comparison{}
	c.int("TotalMessages", present(m.TotalMessages), t.TotalMessages)
	c.int("MessageNumber", present(m.MessageNumber), t.MessageNumber)
	c.int("SatellitesInView", present(m.SatellitesInView), t.NumberSVsInView)
	c.int("SignalID", m.SignalID, t.SignalID)

	mySats := make([]string, 0, len(m.Satellites))
	for _, s := range m.Satellites {
		mySats = append(mySats, fmt.Sprintf("%d/%d/%d/%d", s.ID, s.Elevation.V, s.Azimuth.V, s.SNR.V))
	}

	theirSats := make([]string, 0, len(t.Info))

	for _, s := range t.Info {
		if s.SVPRNNumber == 0 && s.Elevation == 0 && s.Azimuth == 0 && s.SNR == 0 {
			continue // an all-empty block, which mab-go/nmea skips
		}

		theirSats = append(theirSats, fmt.Sprintf("%d/%d/%d/%d", s.SVPRNNumber, s.Elevation, s.Azimuth, s.SNR))
	}

	c.text("Satellites", strings.Join(mySats, " "), strings.Join(theirSats, " "))

	return c.diffs
}

// present returns v as a present Optional, for comparing fields that are never absent.
func present(v int) sentence.Optional[int] {
	return sentence.Optional[int]{V: v, Valid: true}
}

func (c *comparison) date(field string, mine sentence.Optional[sentence.NMEADate], theirs gonmea.Date) {
	d := sentence.NMEADate{Day: theirs.DD, Month: theirs.MM, Year: theirs.YY}
	if mine.Valid != theirs.Valid || (mine.Valid && mine.V != d) {
		c.add(field, mine, theirs)
	}
}
