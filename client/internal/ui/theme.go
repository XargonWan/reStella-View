package ui

import (
	"bytes"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

var (
	colBG     = color.RGBA{0x0b, 0x10, 0x30, 0xff}
	colPanel  = color.RGBA{0x15, 0x1b, 0x4a, 0xff}
	colPanel2 = color.RGBA{0x1c, 0x25, 0x5c, 0xff}
	colLine   = color.RGBA{0x33, 0x40, 0x71, 0xff}
	colFG     = color.RGBA{0xf5, 0xf6, 0xff, 0xff}
	colMuted  = color.RGBA{0xae, 0xb8, 0xdb, 0xff}
	colGold   = color.RGBA{0xff, 0xdf, 0x53, 0xff}
	colGreen  = color.RGBA{0x6b, 0xe5, 0x9a, 0xff}
	colRed    = color.RGBA{0xff, 0x8a, 0x8a, 0xff}
	colOrange = color.RGBA{0xff, 0xb8, 0x6b, 0xff}
	colBlue   = color.RGBA{0x8a, 0xb4, 0xff, 0xff}
)

var (
	srcReg, srcBold *text.GoTextFaceSource
)

func init() {
	srcReg, _ = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	srcBold, _ = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
}

func face(size float64, bold bool) *text.GoTextFace {
	s := srcReg
	if bold {
		s = srcBold
	}
	return &text.GoTextFace{Source: s, Size: size}
}

// uiScale is physical pixels per layout unit. The UI is laid out in density-independent units (W x H); the canvas
// is that size times uiScale, so text and lines are rasterised at the real screen resolution instead of being
// drawn small and magnified by the system (which looks blurry on a phone). Every primitive below applies it.
var uiScale = 1.0

func drawText(dst *ebiten.Image, s string, x, y, size float64, c color.Color, bold bool) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x*uiScale, y*uiScale)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, face(size*uiScale, bold), op)
}

// textWidth is in layout units, whatever the scale.
func textWidth(s string, size float64, bold bool) float64 {
	w, _ := text.Measure(s, face(size*uiScale, bold), 0)
	return w / uiScale
}

// wrap splits s into lines no wider than maxW.
func wrap(s string, size, maxW float64, bold bool, maxLines int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		try := w
		if cur != "" {
			try = cur + " " + w
		}
		if textWidth(try, size, bold) <= maxW {
			cur = try
			continue
		}
		if cur != "" {
			lines = append(lines, cur)
		}
		cur = w
		for textWidth(cur, size, bold) > maxW && len(cur) > 1 { // very long word
			cut := len(cur)
			for cut > 1 && textWidth(cur[:cut], size, bold) > maxW {
				cut--
			}
			lines = append(lines, cur[:cut])
			cur = cur[cut:]
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		l := lines[maxLines-1]
		for textWidth(l+"...", size, bold) > maxW && len(l) > 1 {
			l = l[:len(l)-1]
		}
		lines[maxLines-1] = l + "..."
	}
	return lines
}

func fillRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x*uiScale), float32(y*uiScale), float32(w*uiScale), float32(h*uiScale), c, false)
}

func strokeRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.StrokeRect(dst, float32(x*uiScale), float32(y*uiScale), float32(w*uiScale), float32(h*uiScale), float32(2*uiScale), c, false)
}

type rect struct{ x, y, w, h float64 }

func (r rect) contains(px, py int) bool {
	return float64(px) >= r.x && float64(px) < r.x+r.w && float64(py) >= r.y && float64(py) < r.y+r.h
}
