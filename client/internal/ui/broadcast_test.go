package ui

import (
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

func TestBroadcastKey(t *testing.T) {
	start := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	d := &station.Data{
		Variant: "world",
		Now:     start,
		SlotIDs: []string{"main"},
		Entries: []station.Entry{
			{Slot: "main", ContentID: "first", Start: start, End: end},
			{Slot: "main", ContentID: "second", Start: end, End: end.Add(time.Hour)},
		},
	}
	first := broadcastKey(d)
	d.Now = end.Add(-time.Nanosecond)
	if broadcastKey(d) != first {
		t.Fatal("broadcast changed before its end")
	}
	d.Now = end
	second := broadcastKey(d)
	if second == first {
		t.Fatal("broadcast change missed at schedule boundary")
	}
	d.Variant = "jp"
	if broadcastKey(d) == second {
		t.Fatal("variant change missed")
	}
	d.Variant = "world"
	d.Now = end.Add(time.Hour)
	if broadcastKey(d) == second {
		t.Fatal("expired broadcast still active")
	}
}
