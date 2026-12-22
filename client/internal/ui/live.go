package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/livetown"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

// offeredRows lists what a broadcast offers, for the BS-X RECEIVER panel.
func offeredRows(b *bsx.Broadcast) []offeredRow {
	var rows []offeredRow
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			rows = append(rows, offeredRow{building: fo.Name, title: f.Name, until: fmt.Sprintf("%02d:%02d", f.EndH, f.EndM), atHome: f.AtHome})
		}
	}
	return rows
}

// liveDue says whether the running town's broadcast is behind the schedule and no update for this schedule is under
// way or has already failed (a failure is not retried every frame; Reset stays the way out).
func (g *Game) liveDue(d *station.Data) (string, bool) {
	if g.mode != modeRunning || !g.playing.town || g.core == nil || d == nil {
		return "", false
	}
	key := broadcastKey(d)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.liveBusy || key == g.offeredKey || key == g.liveTried {
		return "", false
	}
	g.liveBusy, g.liveTried = true, key
	return key, true
}

// liveUpdate replaces the broadcast of the running town with the current schedule's (see package livetown for the
// BIOS evidence): the BS-X shows the new programmes the next time the player walks out into town and back home.
func (g *Game) liveUpdate(d *station.Data, key, content string) error {
	g.townMu.Lock()
	defer g.townMu.Unlock()
	defer func() { g.mu.Lock(); g.liveBusy = false; g.mu.Unlock() }()
	bios, err := os.ReadFile(filepath.Join(g.systemDir(), "BS-X.bin"))
	if err != nil {
		return err
	}
	b, err := town.BuildWith(d, g.ix, g.systemDir(), g.cfg.Lang, time.Local, g.townOptions())
	if err != nil {
		return err
	}
	_, changed, err := livetown.Swap(b, filepath.Dir(content), town.BootBIOS(bios, g.townOptions()), filepath.Join(config.Sub("cache"), "town-revision"))
	if err != nil {
		return err
	}
	g.mu.Lock()
	g.offeredKey = key
	if changed {
		g.offered, g.offeredAt = offeredRows(b), time.Now()
		g.townB = b // markers of the previous generation are stale from now on
	}
	g.mu.Unlock()
	if changed {
		g.say("New programmes on air: step out into town and back home to see them")
	}
	return nil
}

// checkLive starts a live update when the schedule moved on while the town runs.
func (g *Game) checkLive() {
	d := g.snapshot()
	key, ok := g.liveDue(d)
	if !ok {
		return
	}
	content := g.playing.content
	go func() {
		if err := g.liveUpdate(d, key, content); err != nil {
			g.say("Broadcast not updated (%v). Reset to refresh", err)
		}
	}()
}
