package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Game) drawBrowser(dst *ebiten.Image) {
	b := &g.br
	fillRect(dst, vpX, vpY, vpW, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	drawText(dst, b.title, vpX+30, vpY+18, 24, colGold, true)
	where := b.dir
	if where == "" {
		where = "Choose a drive or storage"
	}
	l := wrap(where, 16, vpW-60, false, 1)
	if len(l) > 0 {
		drawText(dst, l[0], vpX+30, vpY+54, 16, colFG, false)
	}
	if b.dir != "" {
		info := "no ROM/ZIP files directly in this folder"
		if b.romCount > 0 {
			info = itoa(b.romCount) + " ROM/ZIP files in this folder"
		}
		drawText(dst, info, vpX+30, vpY+80, 14, colMuted, false)
	}
	if b.note != "" {
		drawText(dst, b.note, vpX+30, vpY+80, 14, colRed, false)
	}
	// list (clipped by drawing into a sub image)
	area := dst.SubImage(imageRect(vpX+30, int(brListY), vpW-60, int(brListH))).(*ebiten.Image)
	n := b.rows()
	for i := 0; i < n; i++ {
		y := brListY + float64(i)*brRowH - b.scroll
		if y+brRowH < brListY || y > brListY+brListH {
			continue
		}
		bg := colPanel2
		if i == b.sel {
			bg = color.RGBA{0x2c, 0x44, 0x9a, 0xff}
		}
		fillRect(area, vpX+30, y, vpW-60, brRowH-4, bg)
		label := ""
		if b.dir == "" {
			label = b.roots[i].Label + "   " + b.roots[i].Path
		} else {
			label = "[ ] " + b.names[i]
		}
		if len(label) > 0 {
			drawText(area, wrapOne(label, float64(vpW)-100, 17), vpX+42, y+8, 17, colFG, false)
		}
	}
	if n == 0 && b.dir != "" {
		drawText(dst, "No sub-folders here. Use this folder, or go up.", vpX+42, brListY+10, 16, colMuted, false)
	}
	if n == 0 && b.dir == "" {
		drawText(dst, "No storage found.", vpX+42, brListY+10, 16, colMuted, false)
	}
	button := func(r rect, label string, on bool) {
		c := colPanel2
		tc := color.Color(colFG)
		if on {
			c = color.RGBA{0x2c, 0x7a, 0x56, 0xff}
		}
		if !on && label == "Use this folder" {
			tc = colMuted
		}
		fillRect(dst, r.x, r.y, r.w, r.h, c)
		strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
		drawText(dst, label, r.x+r.w/2-textWidth(label, 19, true)/2, r.y+11, 19, tc, true)
	}
	button(brUp, "Up", false)
	button(brUse, "Use this folder", b.dir != "")
	button(brCancel, "Cancel", false)
}
