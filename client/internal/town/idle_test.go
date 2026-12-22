package town

import (
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// An empty building shows its idle line (with what the other buildings air now) instead of the greeting; a building
// with something to receive keeps the greeting.
func TestEmptyBuildingShowsIdleLineWithWhatIsOnAirElsewhere(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	d := &station.Data{Now: now, SlotIDs: []string{"news", "games"},
		Station: station.Station{Slots: []station.Slot{
			{ID: "news", Name: "News Wall", BuildingID: 1, Greeting: map[string]string{"en": "Magazines"},
				Idle: map[string][]string{"en": {"NEWS STAND - On air now: {on_air}."}, "ja": {"放送中：{on_air}。"}}},
			{ID: "games", Name: "Game Museum", BuildingID: 12, Greeting: map[string]string{"en": "Games"}}}},
		Catalog: map[string]station.Manifest{},
		Entries: []station.Entry{
			{ID: "1", Slot: "games", ContentID: "x", Title: "Wild Guns", Start: now.Add(-time.Minute), End: now.Add(time.Hour)},
			{ID: "2", Slot: "games", ContentID: "f", Title: "Interlude", Source: "filler", Start: now.Add(-time.Minute), End: now.Add(time.Hour)},
			{ID: "3", Slot: "games", ContentID: "y", Title: "Later", Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}}}
	b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Folders[0].Message; got != " NEWS STAND - On air now: Wild\n Guns." {
		t.Fatalf("news wall message %q", got)
	}
	if got := b.Folders[1].Message; got != " Games" {
		t.Fatalf("a slot without idle lines keeps its greeting, got %q", got)
	}
	if got := idleMessage(d, d.Station.Slots[0], "ja"); !strings.Contains(got, "Wild Guns") || !strings.HasPrefix(got, "放送中") {
		t.Fatalf("ja idle %q", got)
	}
}
