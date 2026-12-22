package town

import (
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// onAirText holds the {on_air} pointer sentences: one title, two titles (each with the building airing it), nothing
// on air anywhere. Same strings as ON_AIR in the Python launcher; `restella validate` checks idle lines with them.
var onAirText = map[string][3]string{
	"en": {"Try {t1} at the {b1}.", "Try {t1} at the {b1} or {t2} at the {b2}.", "Nothing is on air anywhere now."},
	"ja": {"{t1}は{b1}で放送中！", "{t1}は{b1}、{t2}は{b2}で放送中！", "いまはどこも放送していません。"},
}

// shortName is the name the {on_air} pointer gives a building: its `short` name in lang, else its full name.
func shortName(sl station.Slot, lang string) string {
	if s := sl.Short[lang]; s != "" {
		return s
	}
	return sl.Name
}

func onAir(lang string, titles, places []string) string {
	if len(titles) == 0 {
		return onAirText[lang][2]
	}
	r := []string{"{t1}", titles[0], "{b1}", places[0]}
	if len(titles) > 1 {
		r = append(r, "{t2}", titles[1], "{b2}", places[1])
	}
	return strings.NewReplacer(r...).Replace(onAirText[lang][len(titles)-1])
}

// idleMessage is the text a building shows while nothing is on air in it: one of the slot's `idle` lines (rotated
// every 2 hours, like the residents; each first says this building has no programme now), with {on_air} replaced by
// a pointer naming up to two titles other buildings air now and where ("Try Panel de Pon at the Temple."), or saying
// nothing airs anywhere. Two titles when they fit the door box, else one, shortened with an ellipsis if needed.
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
	if _, ok := onAirText[lang]; !ok {
		lang = "en"
	}
	line := lines[int(d.Now.Unix()/7200)%len(lines)]
	if !strings.Contains(line, "{on_air}") {
		return line
	}
	slots := map[string]station.Slot{}
	for _, s := range d.Station.Slots {
		slots[s.ID] = s
	}
	// At most one title per building, in schedule order.
	var titles, places []string
	seen := map[string]bool{}
	for _, e := range d.Entries {
		id := d.SlotOf(e)
		other, known := slots[id]
		if e.Source == "filler" || id == sl.ID || !known || e.Start.After(d.Now) || !d.Now.Before(e.End) || seen[e.Title] || seen["@"+id] {
			continue
		}
		seen[e.Title], seen["@"+id] = true, true
		titles = append(titles, e.Title)
		places = append(places, shortName(other, lang))
		if len(titles) == 2 {
			break
		}
	}
	// The door box shows 3 lines and never pages.
	fits := func(on string) bool {
		return bsx.Fits(strings.ReplaceAll(line, "{on_air}", on), bsx.LineWidth, bsx.BoxLines)
	}
	if len(titles) == 2 && !fits(onAir(lang, titles, places)) {
		titles, places = titles[:1], places[:1]
	}
	on := onAir(lang, titles, places)
	if len(titles) == 1 && !fits(on) {
		if t := bsx.Elide(titles[0], func(t string) bool { return fits(onAir(lang, []string{t}, places)) }); t != "" {
			on = onAir(lang, []string{t}, places)
		}
	}
	return strings.ReplaceAll(line, "{on_air}", on)
}
