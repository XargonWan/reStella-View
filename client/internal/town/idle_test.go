package town

import (
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// idleFixture mirrors _idle_fixture in launcher/tests/test_launcher.py (same slots, entries and expected lines).
func idleFixture(n int, first string) *station.Data {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	on := func(slot, title, source string) station.Entry {
		return station.Entry{ID: title, Slot: slot, ContentID: title, Title: title, Source: source, Start: now.Add(-time.Minute), End: now.Add(time.Hour)}
	}
	later := on("stadium", "Later", "")
	later.Start, later.End = now.Add(time.Hour), now.Add(2*time.Hour)
	entries := []station.Entry{on("temple", "Panel de Pon - Event '98", ""), on("temple", "Second at temple", ""),
		on("stadium", "Interlude", "filler"), on("robot", "Own", ""), later, on("stadium", "Excitebike", "")}[:n]
	if first != "" {
		entries[0].Title = first
	}
	return &station.Data{Now: now, SlotIDs: []string{"robot", "temple", "stadium"},
		Station: station.Station{Slots: []station.Slot{
			{ID: "robot", Name: "Robot Tower", BuildingID: 3, Greeting: map[string]string{"en": "Robots"},
				Short: map[string]string{"en": "Robot Tower", "ja": "ロボットビル"},
				Idle:  map[string][]string{"en": {"Robot Tower: no programme now. {on_air}"}, "ja": {"ロボットビル：いまは放送なし。{on_air}"}}},
			{ID: "temple", Name: "Bagpotamia Temple", BuildingID: 21, Greeting: map[string]string{"en": "Temple"},
				Short: map[string]string{"en": "Temple", "ja": "神殿"}},
			{ID: "stadium", Name: "Stadium", BuildingID: 7, Greeting: map[string]string{"en": "Games"}}}},
		Catalog: map[string]station.Manifest{}, Entries: entries}
}

// An empty building first says it has no programme now, then points at what airs elsewhere and in which building.
func TestEmptyBuildingSaysNoProgrammeHereAndWhereToGo(t *testing.T) {
	for _, c := range []struct {
		lang, first string
		n           int
		want        string
	}{
		{"en", "", 6, "Robot Tower: no programme now. Try Panel de Pon - Event '98 at the Temple."},
		{"en", "Tetris", 6, "Robot Tower: no programme now. Try Tetris at the Temple or Excitebike at the Stadium."},
		{"en", "", 0, "Robot Tower: no programme now. Nothing is on air anywhere now."},
		{"ja", "", 1, "ロボットビル：いまは放送なし。Panel de Pon - Event '98は神殿で放送中！"},
		{"ja", "Tetris", 6, "ロボットビル：いまは放送なし。Tetrisは神殿、ExcitebikeはStadiumで放送中！"},
		{"ja", "", 0, "ロボットビル：いまは放送なし。いまはどこも放送していません。"},
	} {
		d := idleFixture(c.n, c.first)
		if got := idleMessage(d, d.Station.Slots[0], c.lang); got != c.want {
			t.Errorf("%s/%d/%q: got %q, want %q", c.lang, c.n, c.first, got, c.want)
		}
		if got := idleMessage(d, d.Station.Slots[1], c.lang); got != "" {
			t.Errorf("a slot without idle lines must keep its greeting, got %q", got)
		}
	}
}

func TestIdlePointerElidesALongTitleButKeepsTheBuilding(t *testing.T) {
	d := idleFixture(1, strings.Repeat("Very ", 20)+"Long")
	got := idleMessage(d, d.Station.Slots[0], "en")
	if !strings.HasSuffix(got, "... at the Temple.") || !bsx.Fits(got, bsx.LineWidth, bsx.BoxLines) {
		t.Fatalf("elided pointer %q", got)
	}
}

// Build puts the idle line, pre-wrapped for the door box, into the empty building's folder.
func TestBuildShowsTheIdleLineInTheEmptyBuilding(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	d := idleFixture(6, "")
	b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range b.Folders {
		if f.ID == 3 {
			found = true
			if !strings.HasPrefix(f.Message, " Robot Tower: no programme now.") || !strings.Contains(strings.ReplaceAll(f.Message, "\n ", " "), "at the Temple.") {
				t.Fatalf("robot tower message %q", f.Message)
			}
		}
	}
	if !found {
		t.Fatal("no Robot Tower folder")
	}
}
