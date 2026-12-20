package ui

import (
	"github.com/XargonWan/reStella-View/client/internal/update"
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

// RESTELLA_TAB=settings|library starts on that tab.
func debugTab() tab {
	switch os.Getenv("RESTELLA_TAB") {
	case "settings":
		return tabSettings
	case "library":
		return tabLibrary
	}
	return tabHome
}

// RESTELLA_PROMPT=1 opens the RomM server prompt at start (to look at the on-screen keyboard).
func (g *Game) debugPrompt() {
	if os.Getenv("RESTELLA_PROMPT") != "" {
		g.connectRomm()
	}
}

func (g *Game) debugShot(dst *ebiten.Image) {
	path := os.Getenv("RESTELLA_SCREENSHOT")
	if path == "" {
		return
	}
	g.shotFrames++
	if g.shotFrames < envInt("RESTELLA_SHOT_FRAMES", 120) {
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

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}

// RESTELLA_FAKE_UPDATE=v9.9.9 behaves as if the automatic check found that release (nothing is downloaded unless accepted).
func (g *Game) debugFakeUpdate() {
	if tag := os.Getenv("RESTELLA_FAKE_UPDATE"); tag != "" {
		g.upd = &update.Info{Tag: tag, Newer: true, PageURL: "https://github.com/XargonWan/reStella-View/releases", Notes: "## What's new\n- Home with one Play button\n- Settings and Library tabs\n- Crisp rendering on Android"}
		g.updPopup = true
	}
}
