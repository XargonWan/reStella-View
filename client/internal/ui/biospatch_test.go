package ui

import (
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/hajimehoshi/ebiten/v2"
)

// The BIOS TEXT FIXES button is drawn by drawBIOSPatchRow; a click routed to it must flip and save the setting, and
// the town options must follow it.
func TestBIOSPatchButtonTogglesSetting(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	g := &Game{}
	if g.townOptions().NoBIOSPatches {
		t.Fatal("BIOS text fixes must be on by default")
	}
	g.drawBIOSPatchRow(ebiten.NewImage(800, 400), 0, 800, 0, 200)
	if len(g.buttons) != 1 {
		t.Fatalf("buttons = %d, want 1", len(g.buttons))
	}
	b := g.buttons[0]
	x, y := int(b.r.x)+2, int(b.r.y)+2
	for _, wantOff := range []bool{true, false, true} {
		hit := false
		for _, bb := range g.buttons {
			if bb.r.contains(x, y) {
				bb.action()
				hit = true
				break
			}
		}
		if !hit || g.cfg.NoBIOSPatches != wantOff || g.townOptions().NoBIOSPatches != wantOff {
			t.Fatalf("after click off=%v (hit %v), want %v", g.cfg.NoBIOSPatches, hit, wantOff)
		}
	}
	if c := config.Load(); !c.NoBIOSPatches {
		t.Fatal("setting not saved")
	}
}
