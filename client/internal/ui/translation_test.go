package ui

import (
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/hajimehoshi/ebiten/v2"
)

// The ENGLISH BIOS button cycles auto -> on -> off -> auto through a routed click, saves it, and the town options
// follow (auto = on for World, off for Japan).
func TestTranslationButtonCyclesSetting(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	g := &Game{data: &station.Data{Variant: "world"}}
	if !g.townOptions().BIOSTranslation {
		t.Fatal("auto must be on for World")
	}
	g.data.Variant = "jp"
	if g.townOptions().BIOSTranslation {
		t.Fatal("auto must be off for Japan")
	}
	g.drawTranslationRow(ebiten.NewImage(800, 400), g.data, 0, 800, 0, 200)
	if len(g.buttons) != 1 {
		t.Fatalf("buttons = %d, want 1", len(g.buttons))
	}
	x, y := int(g.buttons[0].r.x)+2, int(g.buttons[0].r.y)+2
	for _, want := range []struct {
		setting string
		on      bool
	}{{"on", true}, {"off", false}, {"auto", false}} {
		hit := false
		for _, bb := range g.buttons {
			if bb.r.contains(x, y) {
				bb.action()
				hit = true
				break
			}
		}
		if !hit || g.cfg.BIOSTranslation != want.setting || g.townOptions().BIOSTranslation != want.on {
			t.Fatalf("after click %q/%v, want %+v", g.cfg.BIOSTranslation, g.townOptions().BIOSTranslation, want)
		}
		if c := config.Load(); c.BIOSTranslation != want.setting {
			t.Fatal("setting not saved")
		}
	}
}
