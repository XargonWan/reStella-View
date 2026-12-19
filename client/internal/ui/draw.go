package ui

import (
	"fmt"
	"image/color"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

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
	return []touchBtn{
		{rect{110, 660, 80, 70}, libretro.BtnUp, "^"}, {rect{110, 750, 80, 70}, libretro.BtnDown, "v"},
		{rect{30, 705, 80, 70}, libretro.BtnLeft, "<"}, {rect{190, 705, 80, 70}, libretro.BtnRight, ">"},
		{rect{1320, 575, 120, 52}, libretro.BtnL, "L"}, {rect{1460, 575, 120, 52}, libretro.BtnR, "R"},
		{rect{1380, 640, 80, 70}, libretro.BtnX, "X"}, {rect{1380, 740, 80, 70}, libretro.BtnB, "B"},
		{rect{1300, 690, 80, 70}, libretro.BtnY, "Y"}, {rect{1460, 690, 80, 70}, libretro.BtnA, "A"},
		{rect{1330, 822, 110, 38}, libretro.BtnSelect, "Select"}, {rect{1460, 822, 110, 38}, libretro.BtnStart, "Start"},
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
	dst.Fill(colBG)
	g.buttons = g.buttons[:0]
	d := g.snapshot()
	switch g.mode {
	case modeRunning:
		g.drawViewport(dst)
	case modeBrowse:
		g.drawBrowser(dst)
	default:
		g.drawMenuCenter(dst, d)
	}
	g.drawLeftBezel(dst, d)
	g.drawRightBezel(dst, d)
	g.drawTop(dst, d)
	g.drawBottom(dst, d)
	if g.touchPadVisible() {
		for _, tb := range touchButtons() {
			fillRect(dst, tb.r.x, tb.r.y, tb.r.w, tb.r.h, color.RGBA{0x2a, 0x36, 0x7a, 0xff})
			strokeRect(dst, tb.r.x, tb.r.y, tb.r.w, tb.r.h, colLine)
			drawText(dst, tb.label, tb.r.x+tb.r.w/2-textWidth(tb.label, 20, true)/2, tb.r.y+tb.r.h/2-12, 20, colFG, true)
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
	dw, dh := float64(vpW), float64(vpW)/aspect
	if dh > vpH {
		dh, dw = float64(vpH), float64(vpH)*aspect
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(dw/float64(f.W), dh/float64(f.H))
	op.GeoM.Translate(vpX+(vpW-dw)/2, vpY+(vpH-dh)/2)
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
	if g.logo != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		sc := 48.0 / float64(g.logo.Bounds().Dy())
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(12, 4)
		dst.DrawImage(g.logo, op)
	}
	now := time.Now()
	drawText(dst, "ONE STATION. ONE SKY. ONE COMMUNITY.", 560, 18, 18, colMuted, true)
	if g.mode == modeRunning {
		fillRect(dst, W-190, 8, 180, 40, colPanel2)
		strokeRect(dst, W-190, 8, 180, 40, colGold)
		drawText(dst, "Menu (Esc)", W-190+90-textWidth("Menu (Esc)", 18, true)/2, 18, 18, colGold, true)
	} else {
		if g.updateAvailable() && g.mode == modeMenu {
			label := "Update " + g.upd.Tag + " available - " + map[bool]string{true: "Install", false: "Open page"}[updCan()]
			wd := textWidth(label, 16, true) + 28
			r := rect{W - 320 - wd, 10, wd, 36}
			fillRect(dst, r.x, r.y, r.w, r.h, color.RGBA{0x2c, 0x7a, 0x56, 0xff})
			strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
			drawText(dst, label, r.x+14, r.y+9, 16, colFG, true)
			g.buttons = append(g.buttons, button{r, g.installUpdate})
		}
		drawText(dst, now.Format("Mon 02 Jan  15:04:05"), W-300, 8, 20, colFG, true)
		drawText(dst, "UTC "+now.UTC().Format("15:04"), W-300, 30, 15, colMuted, false)
	}
}

func (g *Game) drawBottom(dst *ebiten.Image, d *station.Data) {
	y := float64(H - botH)
	fillRect(dst, 0, y, W, botH, colPanel)
	fillRect(dst, 0, y, W, 2, colLine)
	hint := "Up/Down: building    Enter: tune in    T: BS-X town    U: update"
	if g.mode == modeRunning {
		hint = "Arrows  Z/X: B/A  A/S: Y/X  Q/W: L/R  Enter: Start  Backspace: Select  Esc: menu"
	}
	if g.mode == modeBrowse {
		hint = "Up/Down: select    Enter: open    Backspace: up    F: use this folder    Esc: cancel"
		if g.touch {
			hint = "Tap a folder to open it, drag to scroll"
		}
	}
	if g.touch && g.mode == modeMenu {
		hint = "Tap a building to select it, then 'Tune in'"
	}
	drawText(dst, hint, 12, y+9, 16, colMuted, false)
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

// ---- left bezel: what is on air in every building + Stella's line ----

func (g *Game) drawLeftBezel(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, 0, topH, bezelW, H-topH-botH, colPanel)
	fillRect(dst, bezelW-2, topH, 2, H-topH-botH, colLine)
	drawText(dst, "ON AIR", 14, topH+8, 17, colGold, true)
	if d == nil {
		drawText(dst, "Loading schedule...", 14, topH+40, 16, colMuted, false)
		return
	}
	y := float64(topH + 34)
	for i, id := range d.SlotIDs {
		r := rect{6, y, bezelW - 14, 80}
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
			title := cur.Title
			for j, ln := range wrap(title, 15, r.w-16, false, 2) {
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
			total := cur.End.Sub(cur.Start).Seconds()
			if total > 0 {
				p := 1 - left.Seconds()/total
				fillRect(dst, r.x, r.y+r.h-3, r.w, 3, colLine)
				fillRect(dst, r.x, r.y+r.h-3, r.w*clamp(p), 3, colGold)
			}
		}
		idx := i
		g.buttons = append(g.buttons, button{r: r, action: func() {
			if g.mode == modeMenu {
				if g.sel == idx {
					g.tuneIn(d.SlotIDs[idx])
				}
				g.sel = idx
			}
		}})
		y += 84
	}
	g.drawSpeech(dst, d, y+4)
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

// drawSpeech shows the host character and the dialogue line of the entry the user is looking at.
func (g *Game) drawSpeech(dst *ebiten.Image, d *station.Data, y float64) {
	if g.touchPadVisible() {
		return // the on-screen pad lives here
	}
	slot := d.SlotIDs[g.sel%len(d.SlotIDs)]
	if g.mode == modeRunning && g.playing.slot != "" {
		slot = g.playing.slot
	}
	e := d.Current(slot, d.Now)
	if g.mode == modeRunning && g.playing.slot == "" {
		e = nil
	}
	line := "Welcome to reStella View!"
	speaker := "Stella"
	if e != nil {
		sp, t := d.Line(e, g.uiLang())
		line = t
		if sp != "" {
			speaker = d.CharacterName(sp)
		}
	} else if g.mode == modeRunning {
		line = d.Render("welcome", nil, g.uiLang())
	}
	h := float64(H-botH) - y - 6
	if h < 120 {
		return
	}
	fillRect(dst, 6, y, bezelW-14, h, colPanel2)
	strokeRect(dst, 6, y, bezelW-14, h, colLine)
	if g.stella != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(0.6, 0.6)
		op.GeoM.Translate(12, y+8)
		dst.DrawImage(g.stella, op)
	}
	drawText(dst, speaker, 96, y+14, 17, colGold, true)
	drawText(dst, "on air", 96, y+36, 13, colMuted, false)
	for i, ln := range wrap(line, 15, bezelW-34, false, int((h-90)/19)) {
		drawText(dst, ln, 16, y+88+float64(i)*19, 15, colFG, false)
	}
}

// ---- right bezel: upcoming programmes and the SoundLink panel ----

func (g *Game) drawRightBezel(dst *ebiten.Image, d *station.Data) {
	x0 := float64(W - bezelW)
	fillRect(dst, x0, topH, bezelW, H-topH-botH, colPanel)
	fillRect(dst, x0, topH, 2, H-topH-botH, colLine)
	drawText(dst, "UP NEXT", x0+14, topH+8, 17, colGold, true)
	if d != nil {
		y := float64(topH + 34)
		for _, e := range d.Upcoming(d.Now, maxUpcoming, "") {
			drawText(dst, e.Start.Local().Format("15:04"), x0+10, y, 14, colGold, true)
			drawText(dst, d.SlotName(d.SlotOf(e)), x0+62, y, 12, colMuted, false)
			l := wrap(e.Title, 14, bezelW-74, false, 1)
			if len(l) > 0 {
				drawText(dst, l[0], x0+62, y+16, 14, colFG, false)
			}
			y += 40
		}
	}
	// SoundLink: planned feature, locked to OFF for now
	py := 478.0
	fillRect(dst, x0+6, py, bezelW-14, 84, colPanel2)
	strokeRect(dst, x0+6, py, bezelW-14, 84, colLine)
	drawText(dst, "SOUNDLINK", x0+16, py+8, 16, colGold, true)
	fillRect(dst, x0+bezelW-96, py+8, 74, 26, color.RGBA{0x3a, 0x3f, 0x5c, 0xff})
	drawText(dst, "OFF", x0+bezelW-96+37-textWidth("OFF", 15, true)/2, py+12, 15, colMuted, true)
	drawText(dst, "Radio-linked audio is coming soon.", x0+16, py+44, 13, colMuted, false)
	drawText(dst, "Locked off for now.", x0+16, py+62, 13, colMuted, false)
	if g.mode == modeMenu {
		drawText(dst, "Independent from Nintendo.", x0+14, float64(H-botH)-60, 13, colMuted, false)
		drawText(dst, "No ROMs or BIOS are provided.", x0+14, float64(H-botH)-42, 13, colMuted, false)
	}
}

// ---- center, menu mode ----

func (g *Game) drawMenuCenter(dst *ebiten.Image, d *station.Data) {
	fillRect(dst, vpX, vpY, vpW, vpH, color.RGBA{0x0e, 0x14, 0x3a, 0xff})
	cx := float64(vpX + vpW/2)
	if g.logo != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		sc := 440.0 / float64(g.logo.Bounds().Dx())
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(cx-220, float64(vpY)+14)
		dst.DrawImage(g.logo, op)
	}
	y := float64(vpY) + 172
	corePath := corefind.Find(g.cfg.CorePath)
	sys := g.systemDir()
	biosOK := fileExists(sys + string(osSep()) + "BS-X.bin")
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
		g.buttons = append(g.buttons, button{rect{cx - 450, y, 900, bh}, func() { g.tuneIn(d.SlotIDs[g.sel%len(d.SlotIDs)]) }})
		y += bh + 16
	}
	fillRect(dst, cx-450, y, 900, 54, colPanel2)
	strokeRect(dst, cx-450, y, 900, 54, colLine)
	drawText(dst, "Enter the BS-X town (all buildings, original menu)", cx-textWidth("Enter the BS-X town (all buildings, original menu)", 20, true)/2, y+15, 20, colFG, true)
	g.buttons = append(g.buttons, button{rect{cx - 450, y, 900, 54}, g.enterTown})
	y += 80

	// setup status
	drawText(dst, "SETUP", cx-450, y, 16, colGold, true)
	y += 26
	row := func(ok bool, s string, act string, fn func()) {
		c := colGreen
		mark := "OK"
		if !ok {
			c, mark = colOrange, "!!"
		}
		drawText(dst, mark, cx-450, y, 15, c, true)
		for i, ln := range wrap(s, 15, 690, false, 2) {
			drawText(dst, ln, cx-410, y+float64(i)*18, 15, colFG, false)
		}
		if act != "" && fn != nil {
			r := rect{cx + 270, y - 4, 180, 30}
			fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
			strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
			drawText(dst, act, r.x+r.w/2-textWidth(act, 15, true)/2, r.y+5, 15, colGold, true)
			g.buttons = append(g.buttons, button{r, fn})
		}
		y += 40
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
	row(biosOK, "BS-X BIOS (your own BS-X.bin) in: "+sys, "Choose folder", func() {
		g.openBrowser("Folder containing BS-X.bin", sys, func(p string) {
			g.cfg.SystemDir = p
			_ = g.cfg.Save()
			g.say("BIOS folder set")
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
		drawText(dst, wrapOne(dir, 760, 14), cx-390, y, 14, colMuted, false)
		if !isDefaultRomDir(dir) {
			d := dir
			r := rect{cx + 270, y - 4, 180, 26}
			fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
			strokeRect(dst, r.x, r.y, r.w, r.h, colLine)
			drawText(dst, "Remove", r.x+r.w/2-textWidth("Remove", 14, false)/2, r.y+4, 14, colMuted, false)
			g.buttons = append(g.buttons, button{r, func() {
				g.cfg.RemoveRomDir(d)
				_ = g.cfg.Save()
				g.refresh(false)
			}})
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
	drawText(dst, "Data folder: "+config.DataDir(), cx-410, y-8, 13, colMuted, false)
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
