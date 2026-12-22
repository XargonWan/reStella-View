package ui

import (
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// A change of the schedule setting made while the app is busy (updating, checking files, fetching from RomM) used to be
// dropped: the setting was saved, the schedule was not reloaded, and the row went on saying "following Japan".
func TestAChangeMadeWhileBusyIsAppliedWhenTheAppIsIdle(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	g := &Game{ix: scan.NewIndex("")}
	g.cfg.BaseURL = "http://127.0.0.1:1" // nothing there: the reload fails at once, which is all this test needs
	g.busy = "updating"
	if g.refresh(false) {
		t.Fatal("a refresh cannot start while busy")
	}
	started := make(chan struct{})
	g.afterRefresh = func() { close(started) }
	g.refreshWhenIdle(false)
	time.Sleep(60 * time.Millisecond)
	select {
	case <-started:
		t.Fatal("it must wait for the busy work to finish")
	default:
	}
	g.mu.Lock()
	g.busy = ""
	g.mu.Unlock()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("the refresh never ran after the app went idle")
	}
}

func TestTheScheduleRowDoesNotClaimWhatItHasNotLoaded(t *testing.T) {
	for _, c := range []struct {
		setting, variant, reason string
		stale                    bool
	}{
		{"auto", "world", "default", false},
		{"auto", "jp", "bios", false},
		{"auto", "jp", "language", false},
		{"auto", "jp", "forced", true}, // set to automatic, still showing the old forced Japan
		{"world", "world", "forced", false},
		{"jp", "jp", "forced", false},
		{"jp", "world", "default", true}, // forced to Japan, still showing World
		{"world", "jp", "forced", true},
	} {
		if got := variantStale(c.setting, c.variant, c.reason); got != c.stale {
			t.Errorf("%+v: stale=%v", c, got)
		}
	}
}

func TestAnOfflineLoadIsRetriedSoonAndAnOnlineOneIsNot(t *testing.T) {
	now := time.Date(2026, 12, 20, 21, 0, 0, 0, time.UTC)
	g := &Game{mode: modeMenu, lastRefresh: now.Add(-30 * time.Second)}
	if g.needsRefresh(now) {
		t.Fatal("no data yet and a recent load: wait")
	}
	g.data = &station.Data{Offline: true}
	if !g.needsRefresh(now) {
		t.Fatal("offline for 30 s: try the network again")
	}
	g.data.Offline = false
	if g.needsRefresh(now) {
		t.Fatal("online: the 5 minutes apply")
	}
	if !g.needsRefresh(now.Add(5*time.Minute + time.Second)) {
		t.Fatal("and after 5 minutes it refreshes")
	}
	g.data.Offline = true
	g.mode = modeRunning // a standalone game (playing.town false) must not freeze the retry
	if !g.needsRefresh(now) {
		t.Fatal("offline while a standalone game runs: retry too")
	}
	g.busy = "updating"
	if g.needsRefresh(now) {
		t.Fatal("never while busy")
	}
}
