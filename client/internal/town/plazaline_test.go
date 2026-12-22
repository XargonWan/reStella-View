package town

import (
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func ts(s string) time.Time { t, _ := time.Parse(time.RFC3339, s); return t }

// plazaLineFixture is mirrored by test_plaza_line_phases in launcher/tests/test_launcher.py (same windows, same lines).
func plazaLineFixture() *station.Data {
	lines := func(en, ja string) map[string]string { return map[string]string{"en": en, "ja": ja} }
	p := station.Plaza{ID: "tent", Start: ts("2026-12-15T12:00:00Z"), End: ts("2026-12-15T12:20:00Z"),
		Next: ts("2026-12-15T18:00:00Z"), RunStart: ts("2026-12-15T12:00:00Z"), RunEnd: ts("2026-12-16T00:20:00Z"),
		XML:          []byte("<x/>"),
		Message:      lines("Organiser: next episode {next}.", "かかりいん：つぎは{next}！"),
		Construction: lines("Organiser: tent going up, opens {next}.", "かかりいん：テントは{next}から！"),
		After:        lines("Organiser: thanks, heroes!", "かかりいん：ありがとう！")}
	last := p
	last.Start, last.End, last.Next, last.Message = ts("2026-12-16T00:00:00Z"), ts("2026-12-16T00:20:00Z"), time.Time{}, nil
	return &station.Data{Plazas: []station.Plaza{p, last}}
}

func TestPlazaLinePhases(t *testing.T) {
	d := plazaLineFixture()
	for _, tc := range []struct{ at, lang, tz, want string }{
		{"2026-12-15T12:05:00Z", "en", "UTC", "Organiser: next episode Dec 15 18:00."},
		{"2026-12-15T12:05:00Z", "ja", "JST", "かかりいん：つぎは12/16 03:00！"},
		{"2026-12-15T14:00:00Z", "en", "UTC", ""}, // between episodes: standard greeting
		{"2026-12-13T11:59:00Z", "en", "UTC", ""}, // more than 2 days before the run
		{"2026-12-13T12:00:00Z", "en", "UTC", "Organiser: tent going up, opens Dec 15 12:00."},
		{"2026-12-15T11:59:00Z", "ja", "JST", "かかりいん：テントは12/15 21:00から！"},
		{"2026-12-16T00:10:00Z", "en", "UTC", ""}, // last airing: no next episode
		{"2026-12-16T00:20:00Z", "en", "UTC", "Organiser: thanks, heroes!"},
		{"2026-12-17T00:19:00Z", "ja", "JST", "かかりいん：ありがとう！"},
		{"2026-12-17T00:20:00Z", "en", "UTC", ""},
	} {
		d.Now = ts(tc.at)
		tz := time.UTC
		if tc.tz == "JST" {
			tz = JST
		}
		if got := PlazaLine(d, tc.lang, tz); got != tc.want {
			t.Errorf("%s %s: got %q, want %q", tc.at, tc.lang, got, tc.want)
		}
	}
}

func TestEventPlazaFolderShowsTheOrganiserLine(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	d := plazaLineFixture()
	d.SlotIDs = []string{"main", "event_plaza"}
	d.Catalog = map[string]station.Manifest{}
	d.Station = station.Station{Slots: []station.Slot{{ID: "main", Name: "Main", BuildingID: 2},
		{ID: "event_plaza", Name: "Event Plaza", BuildingID: 15, Greeting: map[string]string{"en": "Event Plaza greeting"}}}}
	for _, tc := range []struct{ at, want string }{
		{"2026-12-15T12:05:00Z", "Organiser: next episode Dec 15 18:00."},
		{"2026-12-14T12:00:00Z", "Organiser: tent going up, opens Dec 15 12:00."},
		{"2026-12-16T10:00:00Z", "Organiser: thanks, heroes!"},
		{"2026-12-20T10:00:00Z", ""}, // nothing on air: no Event Plaza folder at all
	} {
		d.Now = ts(tc.at)
		b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, f := range b.Folders {
			if f.Type == 0 && f.ID == 15 {
				got = strings.Join(strings.Fields(f.Message), " ")
			}
		}
		if got != tc.want {
			t.Errorf("at %s: folder message %q, want %q", tc.at, got, tc.want)
		}
	}
}
