package town

import (
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// idleMessage is the text a building shows while nothing is on air in it: one of the slot's `idle` lines (rotated
// every 2 hours, like the residents), with {on_air} replaced by up to three titles the other buildings air now, as many as fit the door box
// (the first one shortened when even it does not).
// Empty when the slot has no idle lines, so the greeting stays. Same rule as idle_message in the Python launcher.
func idleMessage(d *station.Data, sl station.Slot, lang string) string {
	lines := sl.Idle[lang]
	if len(lines) == 0 {
		lines = sl.Idle["en"]
		lang = "en"
	}
	if len(lines) == 0 {
		return ""
	}
	line := lines[int(d.Now.Unix()/7200)%len(lines)]
	if !strings.Contains(line, "{on_air}") {
		return line
	}
	var titles []string
	seen := map[string]bool{}
	for _, e := range d.Entries {
		if e.Source == "filler" || d.SlotOf(e) == sl.ID || e.Start.After(d.Now) || !d.Now.Before(e.End) || seen[e.Title] {
			continue
		}
		seen[e.Title] = true
		titles = append(titles, e.Title)
		if len(titles) == 3 {
			break
		}
	}
	sep, none := ", ", "the station interlude"
	if lang == "ja" {
		sep, none = "、", "ステーションの合間の番組"
	}
	// The door box shows 3 lines and never pages: keep as many titles as fit, else shorten the first one.
	fits := func(on string) bool {
		return bsx.Fits(strings.ReplaceAll(line, "{on_air}", on), bsx.LineWidth, bsx.BoxLines)
	}
	on := none
	for k := len(titles); k >= 1; k-- {
		if j := strings.Join(titles[:k], sep); fits(j) || k == 1 {
			on = j
			if !fits(j) {
				if t := bsx.Elide(j, fits); t != "" {
					on = t
				}
			}
			break
		}
	}
	return strings.ReplaceAll(line, "{on_air}", on)
}
