package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Game) drawBrowser(dst *ebiten.Image) {
	b := &g.br
	fillRect(dst, vpX, vpY, vpW, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	tsz, ty1, ty2, ty3 := 24.0, 18.0, 54.0, 80.0
	if compact {
		tsz, ty1, ty2, ty3 = 19, 6, 34, 54
	}
	drawText(dst, b.title, vpX+30, vpY+ty1, tsz, colGold, true)
	where := b.dir
	if where == "" {
		where = "Choose a drive or storage"
	}
	l := wrap(where, 16, vpW-60, false, 1)
	if len(l) > 0 {
		drawText(dst, l[0], vpX+30, vpY+ty2, 16, colFG, false)
	}
	if b.dir != "" && !b.fileMode {
		info := "no ROM/ZIP files directly in this folder"
		if b.romCount > 0 {
			info = itoa(b.romCount) + " ROM/ZIP files in this folder"
		}
		drawText(dst, info, vpX+30, vpY+ty3, 14, colMuted, false)
	}
	if b.note != "" {
		drawText(dst, b.note, vpX+30, vpY+ty3, 14, colRed, false)
	}
	// list (clipped by drawing into a sub image)
	area := dst.SubImage(imageRect(int(vpX)+16, int(brListY), int(vpW)-32, int(brListH))).(*ebiten.Image)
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
		fillRect(area, vpX+16, y, vpW-32, brRowH-4, bg)
		label := ""
		switch {
		case b.dir == "":
			label = b.roots[i].Label + "   " + b.roots[i].Path
		case i < len(b.names):
			label = "[ ] " + b.names[i]
		default:
			label = "    " + b.files[i-len(b.names)]
		}
		if len(label) > 0 {
			drawText(area, wrapOne(label, vpW-70, 17), vpX+28, y+8, 17, colFG, false)
		}
	}
	if n == 0 && b.dir != "" {
		drawText(dst, "Nothing to show here. Go up, or pick another place.", vpX+28, brListY+10, 16, colMuted, false)
	}
	if n == 0 && b.dir == "" {
		drawText(dst, "No storage found.", vpX+28, brListY+10, 16, colMuted, false)
	}
	button := func(r rect, label string, on bool) {
		c := colPanel2
		tc := color.Color(colFG)
		if on {
			c = color.RGBA{0x2c, 0x7a, 0x56, 0xff}
		}
		if !on && (label == "Use this folder" || b.fileMode && label != "Up" && label != "Cancel") {
			tc = colMuted
		}
		fillRect(dst, r.x, r.y, r.w, r.h, c)
		strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
		drawText(dst, label, r.x+r.w/2-textWidth(label, 17, true)/2, r.y+brBtnH/2-10, 17, tc, true)
	}
	button(brUp, "Up", false)
	if b.fileMode {
		button(brUse, "Tap the file to select it", false)
	} else {
		button(brUse, "Use this folder", b.dir != "")
	}
	button(brCancel, "Cancel", false)
}
