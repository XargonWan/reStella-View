package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/livetown"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

// A running town whose schedule moves on gets the next broadcast generation in its own folder, once, without a reset.
func TestRunningTownGetsTheNextBroadcastLive(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	roms, sys := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	cat := map[string]station.Manifest{}
	for i, id := range []string{"first", "second"} {
		rom := make([]byte, 0x40000)
		rom[11] = byte(i + 1)
		_ = os.WriteFile(filepath.Join(roms, id+".sfc"), rom, 0o644)
		sum := sha256.Sum256(rom)
		m := station.Manifest{ID: id, Title: id, LoadMode: "bsx_rom", Files: []station.File{{Role: "rom", Name: id + ".sfc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		cat[id] = m
	}
	start := time.Now().UTC().Add(-time.Minute) // snapshot() reads the clock
	ent := func(id string, from time.Duration) station.Entry {
		return station.Entry{ID: id, Slot: "a", ContentID: id, Title: id, Start: start.Add(from), End: start.Add(from + time.Hour), Say: "program_start"}
	}
	d := &station.Data{Now: start.Add(time.Minute), SlotIDs: []string{"a"}, Catalog: cat,
		Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}},
			Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "x"}}},
		Entries: []station.Entry{ent("first", 0), ent("second", time.Hour)}}
	ix := scan.NewIndex("")
	ix.Scan([]string{roms})
	g := &Game{data: d, ix: ix}
	g.cfg.SystemDir, g.cfg.Lang = sys, "en"

	// What enterTown does before starting the core.
	path, b, err := town.PrepareBroadcast(d, ix, sys, "en")
	if err != nil {
		t.Fatal(err)
	}
	_ = livetown.Stamp(filepath.Dir(path), b)
	g.offered, g.offeredKey = offeredRows(b), broadcastKey(d)
	g.mode, g.core = modeRunning, &libretro.Core{} // never run: only its presence matters here
	g.playing.town, g.playing.content = true, path
	held := livetown.Current(filepath.Dir(path)).Revision

	wait := func() {
		for i := 0; i < 200; i++ {
			g.mu.Lock()
			busy := g.liveBusy
			g.mu.Unlock()
			if !busy {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("live update never finished")
	}
	g.checkLive()
	wait()
	if got := livetown.Current(filepath.Dir(path)).Revision; got != held {
		t.Fatalf("schedule unchanged but the broadcast moved to revision %d", got)
	}

	next := *d // the next programme is now on air
	next.Entries = []station.Entry{ent("first", -2*time.Hour), ent("second", 0)}
	g.mu.Lock()
	g.data = &next
	g.mu.Unlock()
	g.checkLive()
	wait()
	gen := livetown.Current(filepath.Dir(path))
	if gen.Revision == held {
		t.Fatal("the running town still holds the old broadcast: no live update")
	}
	if len(g.offered) != 1 || g.offered[0].title != "second" || g.offeredKey != broadcastKey(g.snapshot()) {
		t.Fatalf("receiver panel not updated: %+v", g.offered)
	}
	b2, _ := town.Build(g.snapshot(), ix, sys, "en", time.Local)
	if gen.Fingerprint != livetown.Fingerprint(b2) {
		t.Fatal("the folder does not hold the current schedule's broadcast")
	}
}
