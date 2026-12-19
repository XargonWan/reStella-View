package ui

import (
	"math"
	"runtime"
)

// Geometry. Desktop uses a fixed 1600x900 logical canvas. Compact mode (Android and small windows) uses the real
// size in density-independent pixels so text keeps a readable physical size; the bezels then take whatever space
// the 4:3 viewport leaves at the sides.
var (
	W, H                  = 1600.0, 900.0
	topH, botH, bezelW    = 56.0, 36.0, 300.0
	vpX, vpY, vpW, vpH    = 300.0, 56.0, 1000.0, 808.0
	compact               bool
	brListY, brListH      float64
	brBtnY, brBtnH, brHdr float64
	brUp, brUse, brCancel rect
)

const (
	rowH        = 118
	maxUpcoming = 9
)

// Layout implements ebiten.Game. Sizes are in device-independent pixels.
func (g *Game) Layout(ow, oh int) (int, int) {
	compact = runtime.GOOS == "android" || ow < 1100 || oh < 620
	if !compact {
		W, H = 1600, 900
		return 1600, 900
	}
	W, H = float64(ow), float64(oh)
	return ow, oh
}

// arrange computes the regions for the current mode; called at the start of Update and Draw.
func (g *Game) arrange() {
	if !compact {
		topH, botH, bezelW = 56, 36, 300
		vpX, vpY, vpW, vpH = bezelW, topH, W-2*bezelW, H-topH-botH
		brHdr, brBtnH = 118, 46
		brListY = vpY + brHdr
		brBtnY = vpY + vpH - 66
		brListH = vpH - brHdr - 84
		brUp = rect{vpX + 30, brBtnY, 200, brBtnH}
		brUse = rect{vpX + 250, brBtnY, 360, brBtnH}
		brCancel = rect{vpX + vpW - 230, brBtnY, 200, brBtnH}
		return
	}
	topH, botH = 40, 22
	if g.mode == modeRunning {
		vpY, vpH = topH, H-topH-botH
		vpW = math.Min(vpH*4/3, W-300)
		vpX = (W - vpW) / 2
		bezelW = vpX
	} else {
		bezelW = 0
		vpX, vpY, vpW, vpH = 0, topH, W, H-topH-botH
	}
	brHdr, brBtnH = 78, 40
	brListY = vpY + brHdr
	brBtnY = vpY + vpH - brBtnH - 6
	brListH = brBtnY - brListY - 6
	bw := (vpW - 48) / 4
	brUp = rect{vpX + 16, brBtnY, bw, brBtnH}
	brUse = rect{vpX + 24 + bw, brBtnY, 2*bw - 8, brBtnH}
	brCancel = rect{vpX + vpW - 16 - bw, brBtnY, bw, brBtnH}
}

func (g *Game) menuBtn() rect {
	if compact {
		return rect{W - 98, 6, 90, 28}
	}
	return rect{W - 190, 8, 180, 40}
}
