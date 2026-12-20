package ui

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The startup update popup. It is raised once per launch by the automatic update check (never by a manual one, and
// never when the user switched update checks off), shown over the menu only (not while a game runs), and while it is
// up it is modal: nothing behind it reacts.

// updatePopupActive reports whether the popup must be shown now.
func (g *Game) updatePopupActive() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.updPopup && g.upd != nil && g.upd.Newer && g.mode == modeMenu && g.busy == "" && g.prompt == nil
}

func (g *Game) dismissUpdatePopup() {
	g.mu.Lock()
	g.updPopup = false
	g.mu.Unlock()
}

func (g *Game) acceptUpdatePopup() {
	g.dismissUpdatePopup()
	g.installUpdate()
}

// popupRects: the panel and its two buttons, in layout units.
func popupRects() (panel, yes, later rect) {
	w := 640.0
	if W-40 < w {
		w = W - 40
	}
	h := 300.0
	if H-40 < h {
		h = H - 40
	}
	panel = rect{(W - w) / 2, (H - h) / 2, w, h}
	bw := (w - 60) / 2
	yes = rect{panel.x + 20, panel.y + h - 62, bw, 44}
	later = rect{panel.x + 40 + bw, panel.y + h - 62, bw, 44}
	return
}

// updateUpdatePopup handles input while the popup is up.
func (g *Game) updateUpdatePopup() {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		g.acceptUpdatePopup()
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.dismissUpdatePopup()
		return
	}
	var x, y int
	var ok bool
	if compact {
		x, y, ok = g.dragScroll(&g.menuPtr, 0, H, new(float64))
	} else {
		x, y, ok = g.pressed()
	}
	if !ok {
		return
	}
	_, yes, later := popupRects()
	switch {
	case yes.contains(x, y):
		g.acceptUpdatePopup()
	case later.contains(x, y):
		g.dismissUpdatePopup()
	}
}

func (g *Game) drawUpdatePopup(dst *ebiten.Image) {
	g.mu.Lock()
	up := g.upd
	g.mu.Unlock()
	if up == nil {
		return
	}
	fillRect(dst, 0, 0, W, H, color.RGBA{0, 0, 0, 0xb4})
	p, yes, later := popupRects()
	fillRect(dst, p.x, p.y, p.w, p.h, colPanel)
	strokeRect(dst, p.x, p.y, p.w, p.h, colGold)
	drawText(dst, "Update available", p.x+20, p.y+18, 24, colGold, true)
	drawText(dst, "reStella View "+up.Tag+" is out (you have "+g.version+").", p.x+20, p.y+56, 16, colFG, false)
	y := p.y + 88
	if notes := firstLines(up.Notes, 4); notes != "" {
		for _, ln := range wrap(notes, 14, p.w-40, false, 5) {
			drawText(dst, ln, p.x+20, y, 14, colMuted, false)
			y += 18
		}
	}
	label := "Install " + up.Tag
	if !updCan() {
		label = "Open release page"
	}
	fillRect(dst, yes.x, yes.y, yes.w, yes.h, color.RGBA{0x2c, 0x7a, 0x56, 0xff})
	strokeRect(dst, yes.x, yes.y, yes.w, yes.h, colGold)
	drawText(dst, label, yes.x+yes.w/2-textWidth(label, 17, true)/2, yes.y+12, 17, colFG, true)
	fillRect(dst, later.x, later.y, later.w, later.h, colPanel2)
	strokeRect(dst, later.x, later.y, later.w, later.h, colLine)
	drawText(dst, "Later", later.x+later.w/2-textWidth("Later", 17, true)/2, later.y+12, 17, colFG, true)
}

// firstLines keeps the first n non-empty lines of release notes, markdown marks removed.
func firstLines(s string, n int) string {
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(ln), "#*-> "))
		if ln == "" {
			continue
		}
		out = append(out, ln)
		if len(out) == n {
			break
		}
	}
	return strings.Join(out, "  ")
}
