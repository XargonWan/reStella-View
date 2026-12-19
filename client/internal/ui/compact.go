package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// drawMenuCompact is the phone layout: one scrolling column (tune in, buildings, Stella, up next, setup, SoundLink).
func (g *Game) drawMenuCompact(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, 0, vpY, W, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	cw := W - 24
	if cw > 780 {
		cw = 780
	}
	x0 := (W - cw) / 2
	g.curClip = rect{0, vpY, W, vpH}
	y := vpY + 10 - g.menuScroll
	sys := g.systemDir()
	if d != nil {
		slot := d.SlotIDs[g.sel%len(d.SlotIDs)]
		label := "Nothing on air in " + d.SlotName(slot)
		ready := false
		if e := d.Current(slot, d.Now); e != nil {
			label = "Tune in: " + d.SlotName(slot) + " - " + e.Title
			if m, ok := d.Catalog[e.ContentID]; ok {
				ready = resolve.Check(m, g.ix, sys).Status == resolve.Ready
			}
		}
		l := wrap(label, 18, cw-20, true, 2)
		bh := 24 + float64(len(l))*24
		c := colPanel2
		if ready {
			c = color.RGBA{0x2c, 0x7a, 0x56, 0xff}
		}
		fillRect(dst, x0, y, cw, bh, c)
		strokeRect(dst, x0, y, cw, bh, colGold)
		for i, ln := range l {
			drawText(dst, ln, x0+cw/2-textWidth(ln, 18, true)/2, y+12+float64(i)*24, 18, colFG, true)
		}
		g.addBtn(rect{x0, y, cw, bh}, func() { g.tuneIn(d.SlotIDs[g.sel%len(d.SlotIDs)]) })
		y += bh + 10
	}
	fillRect(dst, x0, y, cw, 44, colPanel2)
	strokeRect(dst, x0, y, cw, 44, colLine)
	t := "Enter the BS-X town (original menu)"
	drawText(dst, t, x0+cw/2-textWidth(t, 17, true)/2, y+12, 17, colFG, true)
	g.addBtn(rect{x0, y, cw, 44}, g.enterTown)
	y += 58
	if d != nil {
		drawText(dst, "ON AIR", x0, y, 16, colGold, true)
		y += 26
		cols := 1
		if cw > 560 {
			cols = 2
		}
		cwid := (cw - float64(cols-1)*8) / float64(cols)
		for i, id := range d.SlotIDs {
			cx := x0 + float64(i%cols)*(cwid+8)
			g.drawSlotCard(dst, d, i, id, rect{cx, y, cwid, 80})
			if i%cols == cols-1 || i == len(d.SlotIDs)-1 {
				y += 86
			}
		}
		y += 4
		sp, line := g.speechLine(d)
		g.drawSpeechBox(dst, x0, y, cw, 112, 0.5, sp, line)
		y += 126
		drawText(dst, "UP NEXT", x0, y, 16, colGold, true)
		y += 26
		g.drawUpNextRows(dst, d, x0, y, cw, 8, 38)
		y += 8*38 + 10
	}
	y = g.drawSetup(dst, x0, cw, y, 150)
	g.drawSoundLink(dst, x0, y+4, cw, false)
	y += 100
	drawText(dst, "Independent from Nintendo. No ROMs or BIOS are provided.", x0, y, 13, colMuted, false)
	y += 30
	g.menuMax = y + g.menuScroll - vpY
	g.curClip = rect{}
}
