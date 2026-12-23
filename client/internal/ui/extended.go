package ui

import (
	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

// Extended Broadcast (docs/wiki/Extended-Broadcast.md): a standalone game on air is listed inside its building as a
// marker program; when the player receives and starts it, the marker writes a signature into WRAM. The client then
// closes the BS-X (SRAM and Memory Pack are saved by Close), launches the game with its companion files, and goes back
// to a town rebuilt from the current schedule when the player leaves the game.

// memorySystemRAM is RETRO_MEMORY_SYSTEM_RAM (the 128 KiB WRAM).
const memorySystemRAM = 2

// bridgeCapable says whether a loaded BS-X core can carry the bridge: the Memory Pack is kept (the RetroXR fork's
// "bsx" subsystem, markers are received into it) and WRAM is exposed, where the marker leaves its signature.
func bridgeCapable(c interface {
	HasPack() bool
	Region(uint32) []byte
}) bool {
	return c.HasPack() && len(c.Region(memorySystemRAM)) >= bsx.MarkerWRAM+16
}

// townOptions is what this client asks the town to offer.
func (g *Game) townOptions() town.Options {
	variant := ""
	if d := g.snapshot(); d != nil {
		variant = d.Variant
	}
	return town.Options{Extended: !g.bridgeOff, NoBIOSPatches: g.cfg.NoBIOSPatches,
		BIOSTranslation: station.TranslationOn(g.cfg.BIOSTranslation, variant), CacheDir: config.Sub("cache"),
		Note: func(s string) { g.say("%s", s) }}
}

// checkSelection runs after every frame of the town: a marker that has started is acted on once.
func (g *Game) checkSelection() {
	if g.core == nil || !g.playing.town {
		return
	}
	g.mu.Lock()
	b := g.townB
	g.mu.Unlock()
	id, ran := town.Selection(b, g.core.Region(memorySystemRAM))
	if !ran {
		return
	}
	g.stopCore()
	if id == "" {
		g.say("That programme belongs to an older broadcast: back to town")
		g.enterTown()
		return
	}
	g.launchExtended(id)
}

// launchExtended starts the standalone content id chosen in town, or goes back to town saying why it cannot.
func (g *Game) launchExtended(id string) {
	d := g.snapshot()
	if d == nil {
		g.say("No schedule yet")
		return
	}
	m, ok := d.Catalog[id]
	if !ok || m.LoadMode != "rom" {
		g.say("Unknown programme: back to town")
		g.enterTown()
		return
	}
	var e *station.Entry
	slot := ""
	for _, s := range d.SlotIDs {
		if cur := d.Current(s, d.Now); cur != nil && cur.ContentID == id {
			e, slot = cur, s
			break
		}
	}
	title := m.Title
	if e != nil {
		title = e.Title
	}
	r := resolve.Check(m, g.ix, g.systemDir())
	if r.Status != resolve.Ready || len(r.Files) == 0 {
		g.say("%s is not ready (%s): back to town", title, r.Status)
		g.enterTown()
		return
	}
	path, err := resolve.Launchable(m, r)
	if err != nil {
		g.say("Cannot prepare %s (%v): back to town", title, err)
		g.enterTown()
		return
	}
	g.startCore(path, title, slot, e)
	if g.core == nil {
		g.enterTown()
		return
	}
	g.playing.returnTown = true
	if n := len(r.AudioMissing); n > 0 {
		g.say("Playing %s without its MSU-1 music: %d file(s) missing next to the ROM", title, n)
	}
}

// leaveGame stops what runs; a game started from the town goes back to the town.
func (g *Game) leaveGame() {
	back := g.playing.returnTown
	g.stopCore()
	if back {
		g.enterTown()
	}
}
