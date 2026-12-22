package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

// -extended: the town lists standalone games as Extended Broadcast markers (docs/wiki/Extended-Broadcast.md). The
// probe checks WRAM after every frame like the client, stops the town at the first marker that starts, and with
// -launch N runs the chosen game for N frames (screenshot launch.png), then boots the town again from the SRAM and
// Memory Pack the first session saved (screenshot return.png), as the client does when the player leaves the game.

// afterFrame, when set, runs after every frame of runCore; true stops the session.
var afterFrame func(c *libretro.Core, frame int) bool

// chosen is the content id of the marker that started ("" if none, or rejected as stale).
var chosen string

func extendedHook(b *bsx.Broadcast) func(*libretro.Core, int) bool {
	return func(c *libretro.Core, i int) bool {
		id, ran := town.Selection(b, c.Region(2))
		if !ran {
			return false
		}
		if id == "" {
			rev, token, _ := bsx.ReadMarker(c.Region(2))
			fmt.Printf("frame %d marker STALE: revision %d token %x, broadcasting revision %d: rejected, nothing launched\n", i, rev, token, b.ExportID)
			return true
		}
		fmt.Printf("frame %d marker selected %s (directory revision %d)\n", i, id, b.ExportID)
		chosen = id
		return true
	}
}

func shot(c *libretro.Core, path string) {
	f, _ := c.Frame()
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	copy(img.Pix, f.Pix)
	if fh, err := os.Create(path); err == nil {
		_ = png.Encode(fh, img)
		fh.Close()
	}
}

// launchChosen starts the selected standalone game, then returns to a town rebuilt from the schedule.
func launchChosen(d *station.Data, ix *scan.Index, core, system, lang, out string, frames int) {
	if chosen == "" || frames <= 0 {
		return
	}
	m := d.Catalog[chosen]
	r := resolve.Check(m, ix, system)
	fmt.Printf("launch %s: %s, %d companion(s) missing\n", chosen, r.Status, len(r.AudioMissing))
	if r.Status != resolve.Ready {
		return
	}
	path, err := resolve.Launchable(m, r)
	if err != nil {
		fmt.Println("launchable:", err)
		return
	}
	fmt.Println("launch path", path)
	c, err := libretro.Open(core, system, os.TempDir())
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	saves, _ := os.MkdirTemp("", "probe-game")
	defer os.RemoveAll(saves)
	c.SaveDir = saves
	if err := c.Load(path); err != nil {
		fmt.Println("load:", err)
		c.Close()
		return
	}
	for i := 0; i < frames; i++ {
		c.SetButton(names["START"], i%120 < 6)
		c.Run()
	}
	shot(c, filepath.Join(out, "launch.png"))
	c.Close()
	fmt.Println("game ran", frames, "frames: launch.png")
	// Back to town: a new broadcast from the current schedule, booted from the saved SRAM and Memory Pack.
	townPath, b, err := town.PrepareBroadcastWith(d, ix, system, lang, town.Options{Extended: true})
	if err != nil {
		fmt.Println("prepare:", err)
		return
	}
	fmt.Printf("return to town: directory revision %d\n", b.ExportID)
	saveIn, afterFrame, chosen = filepath.Join(saveOut, "probe.srm"), extendedHook(b), ""
	pack := filepath.Join(saveOut, "probe.bs")
	saveOut = ""
	runCore(core, system, townPath, "", "1500", out, 1500, pack)
	_ = os.Rename(filepath.Join(out, "f01500.png"), filepath.Join(out, "return.png"))
	fmt.Println("town booted again: return.png")
}
