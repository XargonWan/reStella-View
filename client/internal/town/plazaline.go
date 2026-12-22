package town

import (
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// JST is the zone the Japan schedule shows its organiser times in.
var JST = time.FixedZone("JST", 9*3600)

// NextClock formats a {next} time for the door box: "Dec 15 14:40" (en), "12/15 14:40" (ja). Mirror of the
// launcher's next_clock; textbox.LONGEST_NEXT is its longest form.
func NextClock(t time.Time, tz *time.Location, language string) string {
	if language == "ja" {
		return t.In(tz).Format("1/2 15:04")
	}
	return t.In(tz).Format("Jan 2 15:04")
}

// PlazaLine is the Event Plaza folder message of an airing plaza (station/plazas/airings.yml), or "": the organiser
// line with the next episode while a plaza with a message is on air, the construction line in the 2 days before a
// run's first airing, the after-run line for one day after its last. Times are in tz (JST for the Japan schedule).
// A line that does not fit the 32x3 door box is dropped, so the standard greeting stays. Mirror of plaza_line.
func PlazaLine(d *station.Data, language string, tz *time.Location) string {
	now := d.Now
	pick := func(m map[string]string, next time.Time) string {
		s := m[language]
		if s == "" {
			s = m["en"]
		}
		if s == "" || (strings.Contains(s, "{next}") && next.IsZero()) {
			return ""
		}
		s = strings.ReplaceAll(s, "{next}", NextClock(next, tz, language))
		if !bsx.Fits(s, bsx.LineWidth, bsx.BoxLines) {
			return ""
		}
		return s
	}
	if p := d.PlazaOnAir(now); p != nil {
		return pick(p.Message, p.Next)
	}
	for _, p := range d.Plazas {
		if p.RunStart.IsZero() {
			continue
		}
		if now.Before(p.RunStart) && !now.Before(p.RunStart.Add(-station.ConstructionLead)) {
			if s := pick(p.Construction, p.RunStart); s != "" {
				return s
			}
		}
		if !now.Before(p.RunEnd) && now.Before(p.RunEnd.Add(station.AfterRun)) {
			if s := pick(p.After, time.Time{}); s != "" {
				return s
			}
		}
	}
	return ""
}
