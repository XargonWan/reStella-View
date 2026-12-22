package ui

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/XargonWan/reStella-View/client/internal/platform"
)

// textPrompt is a modal single-line text field with an on-screen keyboard (a phone has no other keyboard here; on
// a desktop typing works too). Only one at a time; while it is up nothing behind it reacts.
type textPrompt struct {
	title, hint string
	buf         string
	upper       bool
	onOK        func(string)
	pasted      chan string // clipboard text read in the background (pasteInto), taken by updatePrompt
	pasting     bool
}

// readClipboard is platform.ReadClipboard; a test stands it in.
var readClipboard = platform.ReadClipboard

// promptMax is the longest text a prompt holds.
const promptMax = 200

// insert appends pasted or typed text: printable ASCII only (line breaks and tabs dropped, so a copied link with a
// trailing newline pastes clean), cut at promptMax.
func (p *textPrompt) insert(s string) {
	for _, r := range s {
		if len(p.buf) >= promptMax {
			return
		}
		if r >= 32 && r < 127 {
			p.buf += string(r)
		}
	}
}

// paste reads the clipboard off the UI thread; the text lands in the field on a later frame (or a message if no
// clipboard could be read). One read at a time.
func (g *Game) paste(p *textPrompt) {
	if p.pasting {
		return
	}
	p.pasting = true
	if p.pasted == nil {
		p.pasted = make(chan string, 1)
	}
	go func() {
		s, err := readClipboard()
		if err != nil {
			g.say("Paste: %v", err)
			s = ""
		}
		p.pasted <- s
	}()
}

// takePaste puts a finished clipboard read into the field.
func (p *textPrompt) takePaste() {
	select {
	case s := <-p.pasted:
		p.pasting = false
		p.insert(s)
	default:
	}
}

// pasteChord reports Ctrl+V, Cmd+V or Shift+Insert pressed this frame.
func pasteChord() bool {
	mod := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	return mod && inpututil.IsKeyJustPressed(ebiten.KeyV) ||
		ebiten.IsKeyPressed(ebiten.KeyShift) && inpututil.IsKeyJustPressed(ebiten.KeyInsert)
}

var kbRows = []string{"1234567890", "qwertyuiop", "asdfghjkl-", "zxcvbnm.:/"}

func (g *Game) askText(title, hint, initial string, upper bool, ok func(string)) {
	g.prompt = &textPrompt{title: title, hint: hint, buf: initial, upper: upper, onOK: ok}
}

type kbKey struct {
	r     rect
	label string
	act   func(p *textPrompt)
}

// layout returns the panel and every key, in layout units.
func (p *textPrompt) layout() (rect, rect, []kbKey) {
	w := 760.0
	if W-16 < w {
		w = W - 16
	}
	kh := 44.0
	if compact {
		kh = 38
	}
	h := 112 + 5*(kh+6) + 12
	panel := rect{(W - w) / 2, (H - h) / 2, w, h}
	if panel.y < 4 {
		panel.y = 4
	}
	field := rect{panel.x + 16, panel.y + 52, w - 32, 42}
	kw := (w - 32 - 9*6) / 10
	var keys []kbKey
	y := field.y + field.h + 12
	for _, row := range kbRows {
		for i, ch := range row {
			c := string(ch)
			keys = append(keys, kbKey{rect{panel.x + 16 + float64(i)*(kw+6), y, kw, kh}, c, func(p *textPrompt) {
				if p.upper {
					c = strings.ToUpper(c)
				}
				p.insert(c)
			}})
		}
		y += kh + 6
	}
	bw := (w - 32 - 4*6) / 5
	acts := []struct {
		label string
		fn    func(p *textPrompt)
	}{
		{"Shift", func(p *textPrompt) { p.upper = !p.upper }},
		{"Delete", func(p *textPrompt) {
			if p.buf != "" {
				p.buf = p.buf[:len(p.buf)-1]
			}
		}},
		{"Paste", nil},
		{"Cancel", nil},
		{"OK", nil},
	}
	for i, a := range acts {
		keys = append(keys, kbKey{rect{panel.x + 16 + float64(i)*(bw+6), y, bw, kh}, a.label, a.fn})
	}
	return panel, field, keys
}

func (g *Game) updatePrompt() {
	p := g.prompt
	p.takePaste()
	if pasteChord() {
		g.paste(p)
	} else {
		p.insert(string(ebiten.AppendInputChars(nil)))
	}
	if (inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.KeyPressDuration(ebiten.KeyBackspace) > 30 && inpututil.KeyPressDuration(ebiten.KeyBackspace)%3 == 0) && p.buf != "" {
		p.buf = p.buf[:len(p.buf)-1]
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.prompt = nil
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		g.finishPrompt()
		return
	}
	if x, y, ok := g.pressed(); ok {
		g.promptClick(x, y)
	}
}

// promptClick routes a press at layout point (x, y) to the key under it.
func (g *Game) promptClick(x, y int) {
	p := g.prompt
	_, _, keys := p.layout()
	for _, k := range keys {
		if !k.r.contains(x, y) {
			continue
		}
		switch k.label {
		case "Cancel":
			g.prompt = nil
		case "OK":
			g.finishPrompt()
		case "Paste":
			g.paste(p)
		default:
			k.act(p)
		}
		return
	}
}

func (g *Game) finishPrompt() {
	p := g.prompt
	g.prompt = nil
	if p.onOK != nil {
		p.onOK(strings.TrimSpace(p.buf))
	}
}

func (g *Game) drawPrompt(dst *ebiten.Image) {
	p := g.prompt
	fillRect(dst, 0, 0, W, H, color.RGBA{0, 0, 0, 0xc8})
	panel, field, keys := p.layout()
	fillRect(dst, panel.x, panel.y, panel.w, panel.h, colPanel)
	strokeRect(dst, panel.x, panel.y, panel.w, panel.h, colGold)
	drawText(dst, p.title, panel.x+16, panel.y+10, 19, colGold, true)
	if p.hint != "" {
		drawText(dst, wrapOne(p.hint, panel.w-32, 12), panel.x+16, panel.y+34, 12, colMuted, false)
	}
	fillRect(dst, field.x, field.y, field.w, field.h, color.RGBA{0x0a, 0x0e, 0x28, 0xff})
	strokeRect(dst, field.x, field.y, field.w, field.h, colLine)
	shown := p.buf
	for textWidth(shown+"_", 18, false) > field.w-20 && len(shown) > 1 {
		shown = shown[1:]
	}
	drawText(dst, shown+"_", field.x+10, field.y+10, 18, colFG, false)
	for _, k := range keys {
		c := colPanel2
		if k.label == "OK" {
			c = color.RGBA{0x2c, 0x7a, 0x56, 0xff}
		}
		fillRect(dst, k.r.x, k.r.y, k.r.w, k.r.h, c)
		strokeRect(dst, k.r.x, k.r.y, k.r.w, k.r.h, colLine)
		lbl := k.label
		if p.upper && len(lbl) == 1 {
			lbl = strings.ToUpper(lbl)
		}
		if lbl == "Shift" && p.upper {
			lbl = "SHIFT"
		}
		drawText(dst, lbl, k.r.x+k.r.w/2-textWidth(lbl, 17, true)/2, k.r.y+k.r.h/2-10, 17, colFG, true)
	}
}
