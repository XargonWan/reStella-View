package ui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/corefind"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

type tab int

const (
	tabHome tab = iota
	tabSettings
	tabLibrary
)

var tabNames = [...]string{"Home", "Settings", "Library"}

// setupWarnings lists what stops BS-X from being useful: a missing core, BIOS, or no ROM at all matched by hash.
// While there are any, the setup block stays on the Home tab; otherwise it lives in Settings only.
func (g *Game) setupWarnings() []string {
	var w []string
	if corefindPath(g) == "" {
		w = append(w, "emulator core not ready")
	}
	if !fileExists(g.systemDir() + string(osSep()) + "BS-X.bin") {
		w = append(w, "BS-X BIOS not found")
	}
	g.mu.Lock()
	n := g.ix.Count()
	g.mu.Unlock()
	if n == 0 {
		w = append(w, "no known ROM found in your folders")
	}
	return w
}

// drawTabs draws the tab strip and returns the y below it.
func (g *Game) drawTabs(dst *ebiten.Image, x0, w, y, h, size float64) float64 {
	warn := len(g.setupWarnings()) > 0
	bw := (w - 2*8) / 3
	for i, name := range tabNames {
		r := rect{x0 + float64(i)*(bw+8), y, bw, h}
		on := g.tab == tab(i)
		c := colPanel2
		if on {
			c = color.RGBA{0x2a, 0x36, 0x7a, 0xff}
		}
		fillRect(dst, r.x, r.y, r.w, r.h, c)
		line := colLine
		if on {
			line = colGold
		}
		strokeRect(dst, r.x, r.y, r.w, r.h, line)
		label := name
		if warn && tab(i) == tabSettings {
			label += "  !"
		}
		col := color.Color(colFG)
		if !on {
			col = colMuted
		}
		drawText(dst, label, r.x+r.w/2-textWidth(label, size, true)/2, r.y+(h-size)/2-2, size, col, true)
		t := tab(i)
		g.addBtn(r, func() { g.tab = t; g.menuScroll = 0 })
	}
	return y + h + 12
}

// playButton is the one button that starts BS-X (the town with every building, as the original).
func (g *Game) playButton(dst *ebiten.Image, x, y, w, h, size float64) float64 {
	ready := len(g.setupWarnings()) == 0
	c := color.RGBA{0x2c, 0x7a, 0x56, 0xff}
	if !ready {
		c = colPanel2
	}
	fillRect(dst, x, y, w, h, c)
	strokeRect(dst, x, y, w, h, colGold)
	label := "PLAY"
	drawText(dst, label, x+w/2-textWidth(label, size*1.35, true)/2, y+h/2-size*1.0, size*1.35, colFG, true)
	sub := "Start BS-X"
	if !ready {
		sub = "Start BS-X  (see Settings: something is missing)"
	}
	drawText(dst, sub, x+w/2-textWidth(sub, size*0.7, false)/2, y+h/2+size*0.55, size*0.7, colFG, false)
	g.addBtn(rect{x, y, w, h}, g.enterTown)
	return y + h + 14
}

// updateButton is the always-visible Update button: green "Update to vX" when a newer release is known, otherwise
// "Check for updates and update". One click does everything (see updateNow).
func (g *Game) updateButton(dst *ebiten.Image, x, y, w, h, size float64) float64 {
	g.mu.Lock()
	in, busy := g.upd, g.busy
	g.mu.Unlock()
	label, c := "Check for updates and update ("+g.version+")", colPanel2
	switch {
	case busy != "":
		label = "Updating: " + busy + "..."
	case in != nil && in.Newer:
		label, c = "Update to "+in.Tag+" now ("+g.version+" installed)", color.RGBA{0x2c, 0x7a, 0x56, 0xff}
	}
	fillRect(dst, x, y, w, h, c)
	strokeRect(dst, x, y, w, h, colGold)
	drawText(dst, label, x+w/2-textWidth(label, size, true)/2, y+(h-size)/2-2, size, colFG, true)
	g.addBtn(rect{x, y, w, h}, g.updateNow)
	return y + h + 14
}

func corefindPath(g *Game) string { return corefind.Find(g.cfg.CorePath) }

// drawTabBody draws the content of the selected tab below the strip and returns the next y.
func (g *Game) drawTabBody(dst *ebiten.Image, d *station.Data, x0, w, y, btnW float64) float64 {
	switch g.tab {
	case tabSettings:
		y = g.drawSetup(dst, x0, w, y, btnW)
		y = g.drawVariantRow(dst, d, x0, w, y+6, btnW)
		y = g.drawClimateRow(dst, d, x0, w, y, btnW)
		y = g.drawBIOSPatchRow(dst, x0, w, y, btnW)
		y = g.drawTranslationRow(dst, d, x0, w, y, btnW)
		return g.drawRommRow(dst, x0, w, y, btnW)
	case tabLibrary:
		return g.drawLibrary(dst, d, x0, w, y)
	}
	if len(g.setupWarnings()) > 0 {
		drawText(dst, "Fix this to get the full programme:", x0, y, 14, colOrange, false)
		return g.drawSetup(dst, x0, w, y+24, btnW)
	}
	return y
}

var variantLabels = map[string]string{"auto": "Automatic", "world": "World", "jp": "Japan"}

func nextVariantSetting(s string) string {
	switch s {
	case "auto":
		return "world"
	case "world":
		return "jp"
	}
	return "auto"
}

// variantStale reports that what was loaded does not match the setting now (the setting changed and the schedule has
// not been reloaded yet), so the row must not say "following X" about the old load.
func variantStale(setting, variant, reason string) bool {
	if setting == "auto" || setting == "" {
		return reason == "forced"
	}
	return reason != "forced" || variant != setting
}

// drawVariantRow: which schedule variant is followed, and the manual override.
func (g *Game) drawVariantRow(dst *ebiten.Image, d *station.Data, x0, w, y, btnW float64) float64 {
	drawText(dst, "SCHEDULE", x0, y, 16, colGold, true)
	y += 26
	following := "this station publishes a single schedule"
	if d != nil && d.Variant != "" && variantStale(g.cfg.ScheduleVariant, d.Variant, d.VariantReason) {
		following = "updating..."
	} else if d != nil && d.Variant != "" {
		why := map[string]string{"forced": "set by you", "language": "your language is Japanese", "bios": "your BS-X BIOS is Japanese", "default": "the default"}[d.VariantReason]
		name := map[string]string{"world": "World", "jp": "Japan"}[d.Variant]
		following = fmt.Sprintf("following %s (%s)", name, why)
	}
	s := "Schedule: " + variantLabels[g.cfg.ScheduleVariant] + " - " + following
	ls := wrap(s, 15, w-btnW-70, false, 3)
	for i, ln := range ls {
		drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
	}
	drawText(dst, "OK", x0, y, 15, colGreen, true)
	r := rect{x0 + w - btnW, y - 4, btnW, 30}
	fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	act := "Change: " + variantLabels[nextVariantSetting(g.cfg.ScheduleVariant)]
	drawText(dst, act, r.x+r.w/2-textWidth(act, 14, true)/2, r.y+6, 14, colGold, true)
	g.addBtn(r, func() {
		g.cfg.ScheduleVariant = nextVariantSetting(g.cfg.ScheduleVariant)
		_ = g.cfg.Save()
		g.refreshWhenIdle(true) // another variant is other files: they may not be cached
	})
	y += float64(len(ls))*18 + 22
	return y
}

var climateLabels = map[string]string{"auto": "Automatic", "northern": "Northern hemisphere", "southern": "Southern hemisphere", "tropical": "Tropical (no snow)"}

func nextClimateSetting(s string) string {
	return map[string]string{"auto": "northern", "northern": "southern", "southern": "tropical", "tropical": "auto"}[s]
}

// drawClimateRow: which hemisphere the town seasons follow (World only; Japan keeps Japan's seasons). Decided on this
// device from the setting or the OS timezone; nothing is sent.
func (g *Game) drawClimateRow(dst *ebiten.Image, d *station.Data, x0, w, y, btnW float64) float64 {
	drawText(dst, "TOWN SEASONS", x0, y, 16, colGold, true)
	y += 26
	s := "Seasons: " + climateLabels[g.cfg.Climate]
	if d != nil && d.Variant == "jp" {
		s += " - Japan schedule uses Japan's seasons"
	} else if d != nil && d.Climate != "" {
		s += " - using " + climateLabels[d.Climate]
	}
	ls := wrap(s, 15, w-btnW-70, false, 3)
	for i, ln := range ls {
		drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
	}
	drawText(dst, "OK", x0, y, 15, colGreen, true)
	r := rect{x0 + w - btnW, y - 4, btnW, 30}
	fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	act := "Change: " + climateLabels[nextClimateSetting(g.cfg.Climate)]
	drawText(dst, act, r.x+r.w/2-textWidth(act, 14, true)/2, r.y+6, 14, colGold, true)
	g.addBtn(r, func() { g.cycleClimate() })
	y += float64(len(ls))*18 + 22
	return y
}

// drawBIOSPatchRow: the in-memory BIOS text fixes (package biospatch), on by default. They change only the copy the
// client boots, never the user's file, and apply only to a BIOS whose hash a patch targets.
func (g *Game) drawBIOSPatchRow(dst *ebiten.Image, x0, w, y, btnW float64) float64 {
	drawText(dst, "BIOS TEXT FIXES", x0, y, 16, colGold, true)
	y += 26
	s := "On: Japanese lines left in known English BIOS dumps are shown in English (your file is not changed)"
	state, col := "ON", colGreen
	if g.cfg.NoBIOSPatches {
		s, state, col = "Off: the BIOS runs exactly as dumped", "OFF", colOrange
	}
	ls := wrap(s, 15, w-btnW-70, false, 3)
	for i, ln := range ls {
		drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
	}
	drawText(dst, state, x0, y, 15, col, true)
	r := rect{x0 + w - btnW, y - 4, btnW, 30}
	fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	act := "Turn off"
	if g.cfg.NoBIOSPatches {
		act = "Turn on"
	}
	drawText(dst, act, r.x+r.w/2-textWidth(act, 14, true)/2, r.y+6, 14, colGold, true)
	g.addBtn(r, g.toggleBIOSPatches)
	return y + float64(len(ls))*18 + 22
}

// drawTranslationRow: "English BIOS (fan translation)". Auto = on for the World schedule, off for Japan. It only acts on
// a Japanese BIOS whose hash has a known fan translation; the patch is fetched from its author's site and credited.
func (g *Game) drawTranslationRow(dst *ebiten.Image, d *station.Data, x0, w, y, btnW float64) float64 {
	drawText(dst, "ENGLISH BIOS (FAN TRANSLATION)", x0, y, 16, colGold, true)
	y += 26
	variant := ""
	if d != nil {
		variant = d.Variant
	}
	on := station.TranslationOn(g.cfg.BIOSTranslation, variant)
	setting := g.cfg.BIOSTranslation
	if setting == "" {
		setting = "auto"
	}
	s := "Off: a Japanese BS-X BIOS runs in Japanese"
	state, col := "OFF", colOrange
	if on {
		s, state, col = "On: a Japanese BS-X BIOS boots in English (LuigiBlood's fan translation + Anti-DRM, downloaded from the BS-X Project; your file is not changed)", "ON", colGreen
	}
	if setting == "auto" {
		s += " [auto: on for World, off for Japan]"
	}
	ls := wrap(s, 15, w-btnW-70, false, 4)
	for i, ln := range ls {
		drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
	}
	drawText(dst, state, x0, y, 15, col, true)
	r := rect{x0 + w - btnW, y - 4, btnW, 30}
	fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	act := "Set: " + nextTranslationSetting(setting)
	drawText(dst, act, r.x+r.w/2-textWidth(act, 14, true)/2, r.y+6, 14, colGold, true)
	g.addBtn(r, g.cycleTranslation)
	return y + float64(len(ls))*18 + 22
}

func nextTranslationSetting(s string) string {
	switch s {
	case "on":
		return "off"
	case "off":
		return "auto"
	}
	return "on"
}

// cycleTranslation saves auto -> on -> off; the variant may follow it (auto rule), so the data is reloaded.
func (g *Game) cycleTranslation() {
	cur := g.cfg.BIOSTranslation
	if cur == "" {
		cur = "auto"
	}
	g.cfg.BIOSTranslation = nextTranslationSetting(cur)
	_ = g.cfg.Save()
	g.say("English BIOS: %s (enter the town again to apply)", g.cfg.BIOSTranslation)
	g.refreshWhenIdle(true)
}

// toggleBIOSPatches saves the setting; it takes effect the next time the town is entered (or reset).
func (g *Game) toggleBIOSPatches() {
	g.cfg.NoBIOSPatches = !g.cfg.NoBIOSPatches
	_ = g.cfg.Save()
	if g.cfg.NoBIOSPatches {
		g.say("BIOS text fixes off: enter the town again to use the BIOS as dumped")
	} else {
		g.say("BIOS text fixes on: enter the town again to see them")
	}
}

// cycleClimate saves the next climate setting and reloads (from the cache: the files do not change, only the season).
func (g *Game) cycleClimate() {
	g.cfg.Climate = nextClimateSetting(g.cfg.Climate)
	_ = g.cfg.Save()
	g.refreshWhenIdle(false)
}

type libRow struct {
	status, title, detail string
	credit                string // where the English comes from (translations only)
	col                   color.Color
}

// libraryRows is what the schedule asks for in the next hours, with what the player has. A ROM is VERIFIED when a
// local file has the hash the station publishes; otherwise MISSING and described (title, region, revision, hashes).
func (g *Game) libraryRows(d *station.Data) (rows []libRow, verified, total int) {
	if d == nil {
		return
	}
	seen := map[string]bool{}
	until := d.Now.Add(12 * time.Hour)
	for _, e := range d.Entries {
		if e.End.Before(d.Now) || e.Start.After(until) || seen[e.ContentID] {
			continue
		}
		seen[e.ContentID] = true
		m, ok := d.Catalog[e.ContentID]
		if !ok {
			continue
		}
		r := resolve.Check(m, g.ix, g.systemDir())
		if r.Status == resolve.Unsupported {
			continue
		}
		total++
		row := libRow{title: m.Title}
		var romMissing *resolve.Missing
		for i := range r.Missing {
			if r.Missing[i].Kind == "rom" {
				romMissing = &r.Missing[i]
				break
			}
		}
		switch {
		case romMissing != nil && romMissing.NeedsUpdate:
			row.status, row.col = "UPDATE", colOrange
			row.detail = "Your Japanese dump is here, but this English patch is newer than this client: press Update"
		case romMissing != nil:
			row.status, row.col = "MISSING", colOrange
			row.detail = fmt.Sprintf("%s  rev %s  SHA-256 %s  CRC32 %s", romMissing.Region, romMissing.Revision, short(romMissing.SHA256, 16), romMissing.CRC32)
		case len(r.AudioBad) > 0:
			row.status, row.col = "FOUND", colOrange
			row.detail = fmt.Sprintf("%d MSU-1 file(s) do not match the published hash and are not used (it plays without them): %s", len(r.AudioBad), strings.Join(r.AudioBad, ", "))
		case r.AudioUnverified > 0:
			row.status, row.col = "FOUND", colOrange
			row.detail = fmt.Sprintf("ROM verified; checking the hashes of %d MSU-1 file(s)...", r.AudioUnverified)
		default:
			row.status, row.col = "VERIFIED", colGreen
			verified++
			if n := len(r.AudioMissing); n > 0 {
				row.detail = fmt.Sprintf("MSU-1 music incomplete: %d file(s) missing next to the ROM (it plays without them)", n)
			}
		}
		row.credit = m.EnglishCredit()
		rows = append(rows, row)
	}
	return
}

func short(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func (g *Game) drawLibrary(dst *ebiten.Image, d *station.Data, x0, w, y float64) float64 {
	y = g.drawRommFetch(dst, d, x0, w, y)
	drawText(dst, "BS-X BIOS", x0, y, 16, colGold, true)
	y += 26
	bios := g.systemDir() + string(osSep()) + "BS-X.bin"
	switch {
	case d != nil && d.Bios != nil:
		lang := map[string]string{"ja": "Japanese", "en": "English"}[d.Bios.Language]
		extra := ""
		if d.Bios.DRMFree {
			extra = ", DRM-free"
		}
		drawText(dst, "VERIFIED", x0, y, 15, colGreen, true)
		drawText(dst, fmt.Sprintf("%s (%s%s): the hash is a known dump", d.Bios.Name, lang, extra), x0+110, y, 15, colFG, false)
	case fileExists(bios):
		drawText(dst, "FOUND", x0, y, 15, colOrange, true)
		drawText(dst, "BS-X.bin is there but its hash is not in the station's table (language unknown)", x0+110, y, 15, colFG, false)
	default:
		drawText(dst, "MISSING", x0, y, 15, colOrange, true)
		drawText(dst, "no BS-X BIOS in "+g.systemDir(), x0+110, y, 15, colFG, false)
	}
	y += 40
	rows, ok, total := g.libraryRows(d)
	drawText(dst, fmt.Sprintf("ROMS FOR THE NEXT 12 HOURS: %d of %d verified", ok, total), x0, y, 16, colGold, true)
	y += 28
	limit := 12
	if compact {
		limit = len(rows)
	}
	for i, r := range rows {
		if i == limit {
			drawText(dst, fmt.Sprintf("... and %d more", len(rows)-limit), x0, y, 14, colMuted, false)
			y += 22
			break
		}
		drawText(dst, r.status, x0, y, 14, r.col, true)
		drawText(dst, wrapOne(r.title, w-130, 14), x0+100, y, 14, colFG, false)
		y += 20
		if r.detail != "" {
			drawText(dst, wrapOne(r.detail, w-130, 12), x0+100, y, 12, colMuted, false)
			y += 18
		}
		if r.credit != "" {
			drawText(dst, wrapOne(r.credit, w-130, 12), x0+100, y, 12, colMuted, false)
			y += 18
		}
		y += 4
	}
	if len(rows) == 0 {
		drawText(dst, "Nothing to check yet.", x0, y, 14, colMuted, false)
		y += 22
	}
	drawText(dst, "A ROM counts as verified only when a file with the station's published hash exists.", x0, y+4, 12, colMuted, false)
	return y + 24
}
