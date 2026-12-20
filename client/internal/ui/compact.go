package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

// drawMenuCompact is the phone layout: one scrolling column (tabs, play, buildings, Stella, up next, setup, SoundLink).
func (g *Game) drawMenuCompact(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, 0, vpY, W, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	cw := W - 24
	if cw > 780 {
		cw = 780
	}
	x0 := (W - cw) / 2
	g.curClip = rect{0, vpY, W, vpH}
	y := vpY + 10 - g.menuScroll
	y = g.drawTabs(dst, x0, cw, y, 36, 16)
	if g.tab == tabHome {
		y = g.playButton(dst, x0, y, cw, 84, 20)
		y = g.updateButton(dst, x0, y, cw, 38, 15)
	}
	if d != nil && g.tab == tabHome {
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
	y = g.drawTabBody(dst, d, x0, cw, y, 150)
	if g.tab == tabHome {
		g.drawSoundLink(dst, x0, y+4, cw, false)
		y += 100
		y += g.drawReceiver(dst, x0, y+4, cw, 12) + 4
	}
	drawText(dst, "Independent from Nintendo. No ROMs or BIOS are provided.", x0, y, 13, colMuted, false)
	y += 30
	g.menuMax = y + g.menuScroll - vpY
	g.curClip = rect{}
}
