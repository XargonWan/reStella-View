package ui

import (
	"fmt"
	"image/color"
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/bios"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/corefind"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/update"
)

type touchBtn struct {
	r     rect
	id    int
	label string
}

// touchButtons is the on-screen pad, drawn on the bezels (touch devices only).
func touchButtons() []touchBtn {
	if !compact {
		return []touchBtn{
			{rect{110, 660, 80, 70}, libretro.BtnUp, "^"}, {rect{110, 750, 80, 70}, libretro.BtnDown, "v"},
			{rect{30, 705, 80, 70}, libretro.BtnLeft, "<"}, {rect{190, 705, 80, 70}, libretro.BtnRight, ">"},
			{rect{1320, 575, 120, 52}, libretro.BtnL, "L"}, {rect{1460, 575, 120, 52}, libretro.BtnR, "R"},
			{rect{1380, 640, 80, 70}, libretro.BtnX, "X"}, {rect{1380, 740, 80, 70}, libretro.BtnB, "B"},
			{rect{1300, 690, 80, 70}, libretro.BtnY, "Y"}, {rect{1460, 690, 80, 70}, libretro.BtnA, "A"},
			{rect{1330, 822, 110, 38}, libretro.BtnSelect, "Select"}, {rect{1460, 822, 110, 38}, libretro.BtnStart, "Start"},
		}
	}
	// compact: sized from the space left by the viewport (left bezel: d-pad, L, Select; right: face buttons, R, Start)
	s := math.Min(64, math.Min((bezelW-12)/3, (H-topH-botH-40)/6.4))
	if s < 36 {
		s = 36
	}
	sm := s * 0.62
	cy := H - botH - 1.5*s - 10
	lx, rx := bezelW/2, W-bezelW/2
	lr := cy - 1.5*s - sm - 8
	wd := bezelW - 16
	return []touchBtn{
		{rect{lx - s/2, cy - 1.5*s, s, s}, libretro.BtnUp, "^"}, {rect{lx - s/2, cy + 0.5*s, s, s}, libretro.BtnDown, "v"},
		{rect{lx - 1.5*s, cy - 0.5*s, s, s}, libretro.BtnLeft, "<"}, {rect{lx + 0.5*s, cy - 0.5*s, s, s}, libretro.BtnRight, ">"},
		{rect{rx - s/2, cy - 1.5*s, s, s}, libretro.BtnX, "X"}, {rect{rx - s/2, cy + 0.5*s, s, s}, libretro.BtnB, "B"},
		{rect{rx - 1.5*s, cy - 0.5*s, s, s}, libretro.BtnY, "Y"}, {rect{rx + 0.5*s, cy - 0.5*s, s, s}, libretro.BtnA, "A"},
		{rect{8, lr, wd, sm}, libretro.BtnL, "L"}, {rect{W - bezelW + 8, lr, wd, sm}, libretro.BtnR, "R"},
		{rect{8, lr - sm - 6, wd, sm}, libretro.BtnSelect, "Select"}, {rect{W - bezelW + 8, lr - sm - 6, wd, sm}, libretro.BtnStart, "Start"},
	}
}

func (g *Game) uiLang() string {
	if g.cfg.Lang == "it" {
		return "it"
	}
	return "en" // the bezel font has no kana; Japanese is used inside the BS-X town itself
}

func fmtClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s%3600/60, s%60)
}

func (g *Game) Draw(dst *ebiten.Image) {
	defer g.debugShot(dst)
	g.arrange()
	dst.Fill(colBG)
	g.buttons = g.buttons[:0]
	g.curClip = rect{}
	d := g.snapshot()
	switch {
	case g.mode == modeRunning:
		g.drawViewport(dst)
	case g.mode == modeBrowse:
		g.drawBrowser(dst)
	case compact:
		g.drawMenuCompact(dst, d)
	default:
		g.drawMenuCenter(dst, d)
	}
	switch {
	case compact && g.mode == modeRunning:
		g.drawBezelsCompact(dst, d)
	case !compact:
		g.drawLeftBezel(dst, d)
		g.drawRightBezel(dst, d)
	}
	g.drawTop(dst, d)
	g.drawBottom(dst, d)
	if g.touchPadVisible() {
		fs := 20.0
		if compact {
			fs = 16
		}
		for _, tb := range touchButtons() {
			fillRect(dst, tb.r.x, tb.r.y, tb.r.w, tb.r.h, color.RGBA{0x2a, 0x36, 0x7a, 0xff})
			strokeRect(dst, tb.r.x, tb.r.y, tb.r.w, tb.r.h, colLine)
			drawText(dst, tb.label, tb.r.x+tb.r.w/2-textWidth(tb.label, fs, true)/2, tb.r.y+tb.r.h/2-fs*0.6, fs, colFG, true)
		}
	}
}

func (g *Game) drawViewport(dst *ebiten.Image) {
	fillRect(dst, vpX, vpY, vpW, vpH, color.Black)
	f, seq := g.core.Frame()
	if f.W == 0 {
		return
	}
	if g.frameImg == nil || g.frameW != f.W || g.frameH != f.H {
		g.frameImg = ebiten.NewImage(f.W, f.H)
		g.frameW, g.frameH = f.W, f.H
		g.frameSeq = 0
	}
	if seq != g.frameSeq {
		g.frameImg.WritePixels(f.Pix)
		g.frameSeq = seq
	}
	aspect := float64(g.core.AV.AspectRatio)
	if aspect <= 0 {
		aspect = float64(f.W) / float64(f.H)
	}
	// fit inside the viewport keeping the core's display aspect (SNES pixels are not square)
	dw, dh := vpW, vpW/aspect
	if dh > vpH {
		dh, dw = vpH, vpH*aspect
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(dw/float64(f.W)*uiScale, dh/float64(f.H)*uiScale)
	op.GeoM.Translate((vpX+(vpW-dw)/2)*uiScale, (vpY+(vpH-dh)/2)*uiScale)
	dst.DrawImage(g.frameImg, op)
}

func statusColor(s resolve.Status) color.Color {
	switch s {
	case resolve.Ready:
		return colGreen
	case resolve.MissingROM:
		return colRed
	case resolve.MissingBIOS:
		return colOrange
	case resolve.DownloadRequired:
		return colBlue
	}
	return colMuted
}

func (g *Game) drawTop(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, 0, 0, W, topH, colPanel)
	fillRect(dst, 0, topH-2, W, 2, colLine)
	lh := topH - 8
	if g.logo != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		sc := lh / float64(g.logo.Bounds().Dy())
		op.GeoM.Scale(sc*uiScale, sc*uiScale)
		op.GeoM.Translate(10*uiScale, 4*uiScale)
		dst.DrawImage(g.logo, op)
	}
	now := time.Now()
	if !compact {
		drawText(dst, "ONE STATION. ONE SKY. ONE COMMUNITY.", 560, 18, 18, colMuted, true)
	}
	if g.mode == modeRunning {
		r := g.menuBtn()
		fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
		strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
		label := "Menu (Esc)"
		if compact {
			label = "Menu"
		}
		drawText(dst, label, r.x+r.w/2-textWidth(label, 17, true)/2, r.y+r.h/2-10, 17, colGold, true)
		return
	}
	clockW := 300.0
	if compact {
		clockW = 76
	}
	if g.updateAvailable() && g.mode == modeMenu {
		label := "Update " + g.upd.Tag + " available - " + map[bool]string{true: "Install", false: "Open page"}[updCan()]
		if compact {
			label = "Update " + g.upd.Tag
		}
		wd := textWidth(label, 16, true) + 28
		r := rect{W - clockW - 20 - wd, (topH - 36) / 2, wd, 36}
		fillRect(dst, r.x, r.y, r.w, r.h, color.RGBA{0x2c, 0x7a, 0x56, 0xff})
		strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
		drawText(dst, label, r.x+14, r.y+9, 16, colFG, true)
		g.addBtn(r, g.installUpdate)
	}
	if compact {
		drawText(dst, now.Format("15:04"), W-clockW+6, 4, 18, colFG, true)
		drawText(dst, "UTC "+now.UTC().Format("15:04"), W-clockW+6, 22, 11, colMuted, false)
		return
	}
	drawText(dst, now.Format("Mon 02 Jan  15:04:05"), W-300, 8, 20, colFG, true)
	drawText(dst, "UTC "+now.UTC().Format("15:04"), W-300, 30, 15, colMuted, false)
}

func (g *Game) drawBottom(dst *ebiten.Image, d *station.Data) {
	y := H - botH
	fillRect(dst, 0, y, W, botH, colPanel)
	fillRect(dst, 0, y, W, 2, colLine)
	g.mu.Lock()
	msg, busy, mt := g.message, g.busy, g.messageT
	g.mu.Unlock()
	right := ""
	switch {
	case busy != "":
		right = busy + "..."
	case msg != "" && time.Since(mt) < 12*time.Second:
		right = msg
	case d != nil && d.Fallback:
		right = "fallback schedule"
	case d != nil && d.Offline:
		right = "offline (cached schedule)"
	case d != nil:
		right = "online"
	}
	if compact {
		right = wrapOne(right, W-16, 13)
		drawText(dst, right, 8, y+4, 13, colGold, false)
		return
	}
	hint := "Up/Down: building    Enter: tune in    T: BS-X town    U: update"
	if g.mode == modeRunning {
		hint = "Arrows  Z/X: B/A  A/S: Y/X  Q/W: L/R  Enter: Start  Backspace: Select  Esc: menu"
	}
	if g.mode == modeBrowse {
		hint = "Up/Down: select    Enter: open    Backspace: up    F: use this folder    Esc: cancel"
		if g.br.fileMode {
			hint = "Up/Down: select    Enter: open / choose file    Backspace: up    Esc: cancel"
		}
		if g.touch {
			hint = "Tap a folder to open it, drag to scroll"
		}
	}
	if g.touch && g.mode == modeMenu {
		hint = "Tap a building to select it, then 'Tune in'"
	}
	drawText(dst, hint, 12, y+9, 16, colMuted, false)
	right = wrapOne(right, 700, 16)
	drawText(dst, right, W-12-textWidth(right, 16, false), y+9, 16, colGold, false)
}

func wrapOne(s string, maxW, size float64) string {
	l := wrap(s, size, maxW, false, 1)
	if len(l) == 0 {
		return ""
	}
	return l[0]
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ---- shared widgets ----

// drawSlotCard draws one building (what is on air, readiness, countdown) and registers its tap action.
func (g *Game) drawSlotCard(dst *ebiten.Image, d *station.Data, i int, id string, r rect) {
	cur := d.Current(id, d.Now)
	bg := colPanel2
	if i == g.sel%len(d.SlotIDs) && g.mode == modeMenu {
		bg = color.RGBA{0x2c, 0x44, 0x9a, 0xff}
	}
	if g.mode == modeRunning && g.playing.slot == id {
		bg = color.RGBA{0x23, 0x5a, 0x45, 0xff}
	}
	fillRect(dst, r.x, r.y, r.w, r.h, bg)
	drawText(dst, d.SlotName(id), r.x+8, r.y+4, 14, colGold, true)
	if cur == nil {
		drawText(dst, "off air", r.x+8, r.y+26, 15, colMuted, false)
	} else {
		for j, ln := range wrap(cur.Title, 15, r.w-16, false, 2) {
			drawText(dst, ln, r.x+8, r.y+24+float64(j)*18, 15, colFG, false)
		}
		if m, ok := d.Catalog[cur.ContentID]; ok {
			res := resolve.Check(m, g.ix, g.systemDir())
			label := res.Status.String()
			if res.Status == resolve.Unsupported {
				label = "Station break" // interludes and placeholders carry no game
			}
			drawText(dst, label, r.x+8, r.y+60, 13, statusColor(res.Status), true)
		}
		left := cur.End.Sub(d.Now)
		drawText(dst, fmtClock(left), r.x+r.w-8-textWidth(fmtClock(left), 13, false), r.y+60, 13, colMuted, false)
		if total := cur.End.Sub(cur.Start).Seconds(); total > 0 {
			fillRect(dst, r.x, r.y+r.h-3, r.w, 3, colLine)
			fillRect(dst, r.x, r.y+r.h-3, r.w*clamp(1-left.Seconds()/total), 3, colGold)
		}
	}
	idx := i
	g.addBtn(r, func() {
		if g.mode == modeMenu {
			if g.sel == idx {
				g.tuneIn(d.SlotIDs[idx])
			}
			g.sel = idx
		}
	})
}

// speechLine returns who speaks and what, for the entry the user is looking at.
func (g *Game) speechLine(d *station.Data) (speaker, line string) {
	slot := d.SlotIDs[g.sel%len(d.SlotIDs)]
	if g.mode == modeRunning && g.playing.slot != "" {
		slot = g.playing.slot
	}
	e := d.Current(slot, d.Now)
	if g.mode == modeRunning && g.playing.slot == "" {
		e = nil
	}
	line, speaker = "Welcome to reStella View!", "Stella"
	if e != nil {
		sp, t := d.Line(e, g.uiLang())
		line = t
		if sp != "" {
			speaker = d.CharacterName(sp)
		}
	} else if g.mode == modeRunning {
		line = d.Render("welcome", nil, g.uiLang())
	}
	return
}

func (g *Game) drawSpeechBox(dst *ebiten.Image, x, y, w, h, scale float64, speaker, line string) {
	fillRect(dst, x, y, w, h, colPanel2)
	strokeRect(dst, x, y, w, h, colLine)
	off := 0.0
	if g.stella != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(scale*uiScale, scale*uiScale)
		op.GeoM.Translate((x+6)*uiScale, (y+8)*uiScale)
		dst.DrawImage(g.stella, op)
		off = float64(g.stella.Bounds().Dx())*scale + 14
	}
	drawText(dst, speaker, x+off, y+10, 17, colGold, true)
	drawText(dst, "on air", x+off, y+32, 13, colMuted, false)
	top := y + 10 + math.Max(float64(g.stellaH())*scale, 44) + 6
	n := int((y + h - top - 4) / 19)
	for i, ln := range wrap(line, 15, w-20, false, n) {
		drawText(dst, ln, x+10, top+float64(i)*19, 15, colFG, false)
	}
}

func (g *Game) stellaH() int {
	if g.stella == nil {
		return 0
	}
	return g.stella.Bounds().Dy()
}

func (g *Game) drawUpNextRows(dst *ebiten.Image, d *station.Data, x, y, w float64, n int, step float64) {
	if d == nil {
		return
	}
	for _, e := range d.Upcoming(d.Now, n, "") {
		drawText(dst, e.Start.Local().Format("15:04"), x+10, y, 14, colGold, true)
		drawText(dst, d.SlotName(d.SlotOf(e)), x+62, y, 12, colMuted, false)
		if l := wrap(e.Title, 14, w-74, false, 1); len(l) > 0 {
			drawText(dst, l[0], x+62, y+16, 14, colFG, false)
		}
		y += step
	}
}

// drawSoundLink: planned feature, locked to OFF for now.
func (g *Game) drawSoundLink(dst *ebiten.Image, x, y, w float64, small bool) {
	h := 84.0
	if small {
		h = 40
	}
	fillRect(dst, x, y, w, h, colPanel2)
	strokeRect(dst, x, y, w, h, colLine)
	ty := y + 8
	if small {
		ty = y + (h-16)/2 - 1
	}
	drawText(dst, "SOUNDLINK", x+10, ty, 14, colGold, true)
	pw := 56.0
	if !small {
		pw = 74
	}
	fillRect(dst, x+w-pw-8, y+8, pw, 24, color.RGBA{0x3a, 0x3f, 0x5c, 0xff})
	drawText(dst, "OFF", x+w-pw-8+pw/2-textWidth("OFF", 14, true)/2, y+11, 14, colMuted, true)
	if !small {
		drawText(dst, "Radio-linked audio is coming soon.", x+10, y+44, 13, colMuted, false)
		drawText(dst, "Locked off for now.", x+10, y+62, 13, colMuted, false)
	}
}

// ---- desktop bezels ----

func (g *Game) drawLeftBezel(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, 0, topH, bezelW, H-topH-botH, colPanel)
	fillRect(dst, bezelW-2, topH, 2, H-topH-botH, colLine)
	drawText(dst, "ON AIR", 14, topH+8, 17, colGold, true)
	if d == nil {
		drawText(dst, "Loading schedule...", 14, topH+40, 16, colMuted, false)
		return
	}
	y := topH + 34
	for i, id := range d.SlotIDs {
		g.drawSlotCard(dst, d, i, id, rect{6, y, bezelW - 14, 80})
		y += 84
	}
	if g.touchPadVisible() {
		return // the on-screen pad lives here
	}
	if h := H - botH - (y + 4) - 6; h >= 120 {
		sp, line := g.speechLine(d)
		g.drawSpeechBox(dst, 6, y+4, bezelW-14, h, 0.6, sp, line)
	}
}

func (g *Game) drawRightBezel(dst *ebiten.Image, d *station.Data) {
	x0 := W - bezelW
	fillRect(dst, x0, topH, bezelW, H-topH-botH, colPanel)
	fillRect(dst, x0, topH, 2, H-topH-botH, colLine)
	drawText(dst, "UP NEXT", x0+14, topH+8, 17, colGold, true)
	g.drawUpNextRows(dst, d, x0, topH+34, bezelW, maxUpcoming, 40)
	g.drawSoundLink(dst, x0+6, 478, bezelW-14, false)
	if g.mode == modeMenu {
		drawText(dst, "Independent from Nintendo.", x0+14, H-botH-60, 13, colMuted, false)
		drawText(dst, "No ROMs or BIOS are provided.", x0+14, H-botH-42, 13, colMuted, false)
	}
}

// ---- compact bezels (phone landscape while a game runs) ----

func (g *Game) drawBezelsCompact(dst *ebiten.Image, d *station.Data) {
	for _, x := range []float64{0, W - bezelW} {
		fillRect(dst, x, topH, bezelW, H-topH-botH, colPanel)
	}
	fillRect(dst, bezelW-2, topH, 2, H-topH-botH, colLine)
	fillRect(dst, W-bezelW, topH, 2, H-topH-botH, colLine)
	pad := g.touchPadVisible()
	if d != nil {
		title := g.playing.title
		for i, ln := range wrap(title, 14, bezelW-16, true, 3) {
			drawText(dst, ln, 8, topH+6+float64(i)*17, 14, colGold, true)
		}
		if !pad {
			y := topH + 66.0
			n := int((H - botH - y - 8) / 62)
			for i, id := range d.SlotIDs {
				if i >= n {
					break
				}
				g.drawSlotCard(dst, d, i, id, rect{6, y + float64(i)*62, bezelW - 12, 58})
			}
		}
	}
	if pad {
		g.drawSoundLink(dst, W-bezelW+6, topH+4, bezelW-12, true)
		return
	}
	g.drawUpNextRows(dst, d, W-bezelW, topH+6, bezelW, int((H-topH-botH-60)/34), 34)
	g.drawSoundLink(dst, W-bezelW+6, H-botH-44, bezelW-12, true)
}

// ---- center, menu mode ----

func (g *Game) drawMenuCenter(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, vpX, vpY, vpW, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	cx := float64(vpX + vpW/2)
	if g.logo != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		sc := 440.0 / float64(g.logo.Bounds().Dx())
		op.GeoM.Scale(sc*uiScale, sc*uiScale)
		op.GeoM.Translate((cx-220)*uiScale, (float64(vpY)+14)*uiScale)
		dst.DrawImage(g.logo, op)
	}
	y := float64(vpY) + 172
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
		l := wrap(label, 22, 880, true, 2)
		bh := 36.0 + float64(len(l))*28
		c := colPanel2
		if ready {
			c = color.RGBA{0x2c, 0x7a, 0x56, 0xff}
		}
		fillRect(dst, cx-450, y, 900, bh, c)
		strokeRect(dst, cx-450, y, 900, bh, colGold)
		for i, ln := range l {
			drawText(dst, ln, cx-textWidth(ln, 22, true)/2, y+16+float64(i)*28, 22, colFG, true)
		}
		g.addBtn(rect{cx - 450, y, 900, bh}, func() { g.tuneIn(d.SlotIDs[g.sel%len(d.SlotIDs)]) })
		y += bh + 16
	}
	fillRect(dst, cx-450, y, 900, 54, colPanel2)
	strokeRect(dst, cx-450, y, 900, 54, colLine)
	drawText(dst, "Enter the BS-X town (all buildings, original menu)", cx-textWidth("Enter the BS-X town (all buildings, original menu)", 20, true)/2, y+15, 20, colFG, true)
	g.addBtn(rect{cx - 450, y, 900, 54}, g.enterTown)
	y += 80

	g.drawSetup(dst, cx-450, 900, y, 180)
}

// drawSetup draws the SETUP block (core, BIOS, ROM folders, updates) in a column [x0, x0+w) and returns the next y.
func (g *Game) drawSetup(dst *ebiten.Image, x0, w, y, btnW float64) float64 {
	corePath := corefind.Find(g.cfg.CorePath)
	sys := g.systemDir()
	biosOK := fileExists(sys + string(osSep()) + "BS-X.bin")
	textW := w - btnW - 30
	drawText(dst, "SETUP", x0, y, 16, colGold, true)
	y += 26
	row := func(ok bool, s string, act string, fn func()) {
		c := colGreen
		mark := "OK"
		if !ok {
			c, mark = colOrange, "!!"
		}
		drawText(dst, mark, x0, y, 15, c, true)
		ls := wrap(s, 15, textW, false, 3)
		for i, ln := range ls {
			drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
		}
		if act != "" && fn != nil {
			r := rect{x0 + w - btnW, y - 4, btnW, 30}
			fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
			strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
			drawText(dst, act, r.x+r.w/2-textWidth(act, 15, true)/2, r.y+5, 15, colGold, true)
			g.addBtn(r, fn)
		}
		y += math.Max(40, float64(len(ls))*18+14)
	}
	if corePath != "" {
		s := "Snes9x core: " + corePath
		if g.coreSHA != "" {
			s += "  (installed, SHA-256 " + g.coreSHA[:16] + "...)"
		}
		row(true, s, "", nil)
	} else if corefind.DownloadURL() != "" {
		row(false, "Snes9x core not found. It is not bundled (own license): install it from libretro's official buildbot.", "Install core", g.installCore)
	} else {
		row(false, "Snes9x core not found: set core_path in config.json to a core you already have.", "", nil)
	}
	biosLabel := "BS-X BIOS (your own dump, any file name): " + sys
	if !biosOK {
		biosLabel = "BS-X BIOS not found. Pick your own dump (1 MiB, any name; internal memory or SD card)."
	}
	row(biosOK, biosLabel, "Choose file", func() {
		start := sys
		if !biosOK {
			start = "" // empty system folder: start from the storage list (internal memory / SD card)
		}
		g.openFileBrowser("Select your BS-X BIOS file", start, []string{".bin", ".sfc", ".smc", ".rom"}, func(p string) {
			dest := config.Sub("system")
			out, err := bios.Install(p, dest)
			if err != nil {
				g.say("Not a BS-X BIOS: %v", err)
				return
			}
			g.cfg.SystemDir = dest
			_ = g.cfg.Save()
			g.say("BS-X BIOS installed: %s", out)
		})
	})
	g.mu.Lock()
	n := g.ix.Count()
	g.mu.Unlock()
	row(n > 0, fmt.Sprintf("ROM folders: %d known files found by hash (names do not matter, ZIP is fine, nothing is uploaded)", n), "Add folder", func() {
		g.openBrowser("Choose a ROM folder", "", func(p string) {
			if g.cfg.AddRomDir(p) {
				_ = g.cfg.Save()
				g.refresh(false)
				g.say("Scanning %s", p)
			}
		})
	})
	y -= 14
	for _, dir := range g.cfg.EffectiveRomDirs() {
		drawText(dst, wrapOne(dir, w-btnW-70, 14), x0+60, y, 14, colMuted, false)
		if !isDefaultRomDir(dir) {
			d := dir
			r := rect{x0 + w - btnW, y - 4, btnW, 26}
			fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
			strokeRect(dst, r.x, r.y, r.w, r.h, colLine)
			drawText(dst, "Remove", r.x+r.w/2-textWidth("Remove", 14, false)/2, r.y+4, 14, colMuted, false)
			g.addBtn(r, func() {
				g.cfg.RemoveRomDir(d)
				_ = g.cfg.Save()
				g.refresh(false)
			})
		}
		y += 30
	}
	y += 10
	g.mu.Lock()
	up := g.upd
	g.mu.Unlock()
	switch {
	case up != nil && up.Newer:
		act := "Open release page"
		if updCan() {
			act = "Install " + up.Tag
		}
		row(false, "reStella View "+g.version+": update "+up.Tag+" is available", act, g.installUpdate)
	case !update.Parseable(g.version):
		row(true, "reStella View "+g.version+" (development build, updates are not checked automatically)", "Check for updates", g.startCheck)
	default:
		row(true, "reStella View "+g.version+": up to date", "Check for updates", g.startCheck)
	}
	drawText(dst, wrapOne("Data folder: "+config.DataDir(), w-40, 13), x0+40, y-8, 13, colMuted, false)
	return y + 12
}

func isDefaultRomDir(p string) bool { return p == config.Sub("roms") }

// touchPadVisible: the on-screen pad is shown while a game runs on a touch device (always on Android)
// and no gamepad is connected; it disappears as soon as a controller is detected.
func (g *Game) touchPadVisible() bool {
	if g.mode != modeRunning || !(g.touch || runtime.GOOS == "android") {
		return false
	}
	return len(ebiten.AppendGamepadIDs(nil)) == 0
}
