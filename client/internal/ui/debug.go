package ui

import (
	"image/png"
	"math"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// Debug hooks, off unless their environment variable is set.
//
//	RESTELLA_UI_SCALE=2     pretend the screen has that device scale factor (to check the UI is crisp and taps land)
//	RESTELLA_SCREENSHOT=f   save the canvas to f (PNG) after a few frames and quit; no desktop capture involved
func envScale() float64 {
	if v, err := strconv.ParseFloat(os.Getenv("RESTELLA_UI_SCALE"), 64); err == nil && v >= 1 && v <= 8 && !math.IsNaN(v) {
		return v
	}
	return 0
}

func (g *Game) debugShot(dst *ebiten.Image) {
	path := os.Getenv("RESTELLA_SCREENSHOT")
	if path == "" {
		return
	}
	g.shotFrames++
	if g.shotFrames < 120 {
		return
	}
	b := dst.Bounds()
	img := ebiten.NewImage(b.Dx(), b.Dy())
	img.DrawImage(dst, nil)
	f, err := os.Create(path)
	if err == nil {
		_ = png.Encode(f, img)
		_ = f.Close()
	}
	g.shotDone = true
}
