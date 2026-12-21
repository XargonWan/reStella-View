package ui

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/romm"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func (g *Game) rommConnected() bool { return g.cfg.RommURL != "" && g.cfg.RommToken != "" }

func (g *Game) rommClient() (*romm.Client, error) {
	return romm.New(g.cfg.RommURL, g.cfg.RommToken)
}

// connectRomm: ask for the server (or a pasted pairing link), then for the pairing code, exchange it for a client
// token and keep the token. The code is generated in RomM's web UI (Client API Tokens, Pair device).
func (g *Game) connectRomm() {
	g.askText("RomM server", "Address of your RomM, e.g. 192.168.1.5:8080 or romm.example.org. A pasted pairing link works too.", g.cfg.RommURL, false, func(in string) {
		base, code := romm.ParsePairing(in)
		if base == "" {
			base = in
		}
		if _, err := romm.NormalizeBase(base); err != nil {
			g.say("RomM: %v", err)
			return
		}
		if code != "" && strings.Contains(in, "code=") {
			g.pairRomm(base, code)
			return
		}
		g.askText("Pairing code", "In RomM: Client API Tokens, Pair device. The code works once, for 5 minutes.", "", true, func(code string) {
			if _, c := romm.ParsePairing(code); c != "" {
				g.pairRomm(base, c)
			} else {
				g.say("RomM: that is not a pairing code")
			}
		})
	})
}

func (g *Game) pairRomm(base, code string) {
	c, err := romm.New(base, "")
	if err != nil {
		g.say("RomM: %v", err)
		return
	}
	g.mu.Lock()
	g.busy = "pairing with RomM"
	g.mu.Unlock()
	go func() {
		tok, err := c.Pair(code)
		g.mu.Lock()
		g.busy = ""
		if err == nil {
			g.cfg.RommURL, g.cfg.RommToken = c.Base, tok
		}
		g.mu.Unlock()
		if err != nil {
			g.say("RomM: %v", err)
			return
		}
		_ = g.cfg.Save()
		g.say("RomM connected: %s", c.Base)
	}()
}

func (g *Game) disconnectRomm() {
	g.cfg.RommToken = ""
	_ = g.cfg.Save()
	g.say("RomM disconnected (the token was forgotten here; revoke it in RomM to invalidate it)")
}

// wanted is what the schedule needs that is not on disk yet: the missing ROM files (deduplicated by hash) of the
// programmes of the next 12 hours, and whether the BIOS is missing.
func (g *Game) wanted(d *station.Data) (files []wantedFile, biosMissing bool) {
	if d == nil {
		return
	}
	seen := map[string]bool{}
	until := d.Now.Add(12 * time.Hour)
	for _, e := range d.Entries {
		if e.End.Before(d.Now) || e.Start.After(until) {
			continue
		}
		m, ok := d.Catalog[e.ContentID]
		if !ok {
			continue
		}
		r := resolve.Check(m, g.ix, g.systemDir())
		var pack *station.Manifest
		if hasCompanions(m) {
			mc := m
			pack = &mc
		}
		romMissing := false
		for _, ms := range r.Missing {
			if ms.Kind != "rom" || seen[ms.SHA256] {
				continue
			}
			seen[ms.SHA256] = true
			romMissing = true
			files = append(files, wantedFile{title: m.Title, file: station.File{Name: ms.Name, SHA256: ms.SHA256, SHA1: ms.SHA1, CRC32: ms.CRC32}, pack: pack})
		}
		// The ROM is here but its music is missing or damaged: the pack is fetched again (files that are right stay).
		if pack != nil && !romMissing && len(r.Files) > 0 && (len(r.AudioMissing) > 0 || len(r.AudioBad) > 0) && !seen["pack:"+m.ID] {
			seen["pack:"+m.ID] = true
			files = append(files, wantedFile{title: m.Title, pack: pack})
		}
	}
	return files, !fileExists(g.systemDir() + string(osSep()) + "BS-X.bin")
}

type wantedFile struct {
	title string
	file  station.File
	// pack is set for an MSU-1 pack: the ROM and its companions are fetched together into one folder.
	pack *station.Manifest
}

// hasCompanions reports whether a manifest is an MSU-1 pack (its files include .msu data or .pcm audio).
func hasCompanions(m station.Manifest) bool {
	for _, f := range m.Files {
		if f.Role == "data" || f.Role == "audio" {
			return true
		}
	}
	return false
}

// verifyCompanions hashes, in the background, the MSU-1 files that have the right name and size but have not been
// hashed yet (a track is up to half a gigabyte). The Library tab and the launcher read the results from the memo.
func (g *Game) verifyCompanions() {
	if !g.verifying.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer g.verifying.Store(false)
		d := g.snapshot()
		if d == nil {
			return
		}
		bad := 0
		for _, m := range d.Catalog {
			if !hasCompanions(m) {
				continue
			}
			r := resolve.Check(m, g.ix, g.systemDir())
			if resolve.VerifyCompanions(r) > 0 {
				bad += len(resolve.Check(m, g.ix, g.systemDir()).AudioBad)
			} else {
				bad += len(r.AudioBad)
			}
		}
		if bad > 0 {
			g.say("%d MSU-1 file(s) do not match their published hash and will not be used (see Library)", bad)
		}
	}()
}

// fetchFromRomm downloads what is missing, one file at a time, in the background. Each file is opened and the ROM
// inside is hashed: it is kept only when that content hash is the published one.
func (g *Game) fetchFromRomm() {
	d := g.snapshot()
	files, needBios := g.wanted(d)
	if len(files) == 0 && !needBios {
		g.say("Nothing is missing")
		return
	}
	c, err := g.rommClient()
	if err != nil {
		g.say("RomM: %v", err)
		return
	}
	g.mu.Lock()
	if g.busy != "" {
		g.mu.Unlock()
		return
	}
	g.busy = "RomM"
	g.mu.Unlock()
	known, prefer := d.Station.Bios, "en"
	if d.Variant == "jp" {
		prefer = "ja"
	}
	go func() {
		var ok, notFound, rejected int
		dest := filepath.Join(config.Sub("roms"), "romm")
		var firstErr string
		if needBios {
			g.setBusy("RomM: BIOS")
			if b, err := c.FetchBios(known, prefer, config.Sub("system")); err == nil {
				g.cfg.SystemDir = config.Sub("system")
				_ = g.cfg.Save()
				ok++
				g.say("BIOS installed from RomM: %s", b.Name)
			} else {
				notFound++
				firstErr = err.Error()
			}
		}
		noMusic := 0
		for i, w := range files {
			g.setBusy(fmt.Sprintf("RomM: %d/%d %s", i+1, len(files), w.title))
			var err error
			if w.pack != nil {
				var pr romm.PackResult
				pr, err = c.FetchPack(*w.pack, dest)
				noMusic += len(pr.Missing)
			} else {
				_, err = c.FetchROM(w.file, w.title, dest)
			}
			if err != nil {
				if strings.Contains(err.Error(), "expected dump") {
					rejected++
				} else {
					notFound++
				}
				if firstErr == "" {
					firstErr = err.Error()
				}
				continue
			}
			ok++
		}
		g.ix.Scan(g.cfg.EffectiveRomDirs())
		g.setBusy("")
		g.verifyCompanions()
		msg := fmt.Sprintf("RomM: %d fetched and verified", ok)
		if noMusic > 0 {
			msg += fmt.Sprintf(", %d MSU-1 file(s) not on RomM or not matching", noMusic)
		}
		if notFound+rejected > 0 {
			msg += fmt.Sprintf(", %d not available, %d with a different dump", notFound, rejected)
			if ok == 0 && firstErr != "" {
				msg += " (" + firstErr + ")"
			}
		}
		g.say("%s", msg)
	}()
}

func (g *Game) setBusy(s string) {
	g.mu.Lock()
	g.busy = s
	g.mu.Unlock()
}

// drawRommRow is the RomM line of Settings: connect (pairing code) or disconnect.
func (g *Game) drawRommRow(dst *ebiten.Image, x0, w, y, btnW float64) float64 {
	drawText(dst, "ROMM", x0, y, 16, colGold, true)
	y += 26
	label, act, fn, ok := "RomM: not connected. Fetch your own missing ROMs and BIOS from your server (pair with a code from RomM's web UI).", "Connect", g.connectRomm, false
	if g.rommConnected() {
		label, act, fn, ok = "RomM connected: "+g.cfg.RommURL+". Missing files are fetched on request and checked by the content hash of the ROM inside.", "Disconnect", g.disconnectRomm, true
	}
	mark, c := "OK", colGreen
	if !ok {
		mark, c = "--", colMuted
	}
	drawText(dst, mark, x0, y, 15, c, true)
	ls := wrap(label, 15, w-btnW-70, false, 4)
	for i, ln := range ls {
		drawText(dst, ln, x0+40, y+float64(i)*18, 15, colFG, false)
	}
	r := rect{x0 + w - btnW, y - 4, btnW, 30}
	fillRect(dst, r.x, r.y, r.w, r.h, colPanel2)
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	drawText(dst, act, r.x+r.w/2-textWidth(act, 15, true)/2, r.y+5, 15, colGold, true)
	g.addBtn(r, fn)
	return y + float64(len(ls))*18 + 22
}

// drawRommFetch is the button at the top of the Library list.
func (g *Game) drawRommFetch(dst *ebiten.Image, d *station.Data, x0, w, y float64) float64 {
	files, needBios := g.wanted(d)
	n := len(files)
	if needBios {
		n++
	}
	switch {
	case !g.rommConnected():
		drawText(dst, "Connect RomM in Settings to fetch what is missing from your own server.", x0, y, 13, colMuted, false)
		return y + 26
	case n == 0:
		return y
	}
	r := rect{x0, y, w, 38}
	fillRect(dst, r.x, r.y, r.w, r.h, color.RGBA{0x2c, 0x7a, 0x56, 0xff})
	strokeRect(dst, r.x, r.y, r.w, r.h, colGold)
	label := fmt.Sprintf("Get %d missing file(s) from RomM (checked by content hash)", n)
	drawText(dst, wrapOne(label, w-20, 15), r.x+w/2-textWidth(wrapOne(label, w-20, 15), 15, true)/2, r.y+10, 15, colFG, true)
	g.addBtn(r, g.fetchFromRomm)
	return y + 48
}
