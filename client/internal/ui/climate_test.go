package ui

import (
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/hajimehoshi/ebiten/v2"
)

// The TOWN SEASONS button is drawn by drawClimateRow; a click routed to it must change and save the setting.
func TestClimateButtonCyclesSetting(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	g := &Game{cfg: config.Config{Climate: "auto"}, busy: "test"} // busy: the reload it asks for stays queued
	dst := ebiten.NewImage(800, 400)
	g.drawClimateRow(dst, &station.Data{Variant: "world", Climate: "southern"}, 0, 800, 0, 200)
	if len(g.buttons) != 1 {
		t.Fatalf("buttons = %d, want 1", len(g.buttons))
	}
	b := g.buttons[0]
	x, y := int(b.r.x)+2, int(b.r.y)+2
	for _, want := range []string{"northern", "southern", "tropical", "auto"} {
		hit := false
		for _, bb := range g.buttons {
			if bb.r.contains(x, y) {
				bb.action()
				hit = true
				break
			}
		}
		if !hit || g.cfg.Climate != want {
			t.Fatalf("after click climate = %q (hit %v), want %q", g.cfg.Climate, hit, want)
		}
	}
	if c := config.Load(); c.Climate != "auto" {
		t.Fatalf("saved climate = %q, want auto", c.Climate)
	}
}
