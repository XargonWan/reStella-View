package station

import (
	"strconv"
	"strings"
)

// Render fills a dialogue template ({title}, {event_title}, {part}, {parts}); falls back to English.
func (d *Data) Render(key string, e *Entry, lang string) string {
	tpl := d.Station.Dialogue[key]
	text := tpl[lang]
	if text == "" {
		text = tpl["en"]
	}
	if e != nil {
		ev := e.EventTitle
		if ev == "" {
			ev = e.Title
		}
		r := map[string]string{"{title}": e.Title, "{event_title}": ev}
		if e.Series != nil {
			r["{part}"], r["{parts}"] = strconv.Itoa(e.Series.Part), strconv.Itoa(e.Series.Parts)
		}
		for k, v := range r { // plain replacement: titles may contain braces
			text = strings.ReplaceAll(text, k, v)
		}
	}
	return text
}

// Line returns who speaks and what, for one entry. A manifest-level custom line wins over the template.
func (d *Data) Line(e *Entry, lang string) (speaker, text string) {
	if m, ok := d.Catalog[e.ContentID]; ok && m.Dialogue != nil {
		t := m.Dialogue.Text[lang]
		if t == "" {
			t = m.Dialogue.Text["en"]
		}
		sp := m.Dialogue.Character
		if sp == "" {
			sp = e.Host
		}
		return sp, t
	}
	say := e.Say
	if say == "" {
		say = "program_start"
	}
	return e.Host, d.Render(say, e, lang)
}
