package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/romm"
)

// pasteKey clicks the on-screen Paste key and waits for the clipboard text to land.
func pasteKey(t *testing.T, g *Game) {
	t.Helper()
	_, _, keys := g.prompt.layout()
	for _, k := range keys {
		if k.label == "Paste" {
			g.promptClick(int(k.r.x+k.r.w/2), int(k.r.y+k.r.h/2))
			deadline := time.Now().Add(3 * time.Second)
			for g.prompt.pasting && time.Now().Before(deadline) {
				g.prompt.takePaste()
				time.Sleep(5 * time.Millisecond)
			}
			return
		}
	}
	t.Fatal("no Paste key")
}

func TestPasteKeyInsertsCleanClipboardText(t *testing.T) {
	old := readClipboard
	defer func() { readClipboard = old }()
	link := "https://romm.example.org/pair?code=MXWT-SDZE"
	readClipboard = func() (string, error) { return link + "\r\n", nil }
	g := &Game{}
	var got string
	g.askText("RomM server", "", "", false, func(s string) { got = s })
	pasteKey(t, g)
	if g.prompt.buf != link {
		t.Fatalf("pasted %q", g.prompt.buf)
	}
	g.finishPrompt()
	if base, code := romm.ParsePairing(got); base == "" || code != "MXWT-SDZE" {
		t.Fatalf("a pasted pairing link must still parse: %q %q", base, code)
	}

	readClipboard = func() (string, error) { return "\tab\x00c\u00e9" + strings.Repeat("x", 300), nil }
	g.askText("t", "", "12", false, nil)
	pasteKey(t, g)
	if b := g.prompt.buf; len(b) != promptMax || !strings.HasPrefix(b, "12abc") {
		t.Fatalf("printable only, cut at %d: %q (%d)", promptMax, b, len(b))
	}

	readClipboard = func() (string, error) { return "", errors.New("no tool") }
	g.askText("t", "", "keep", false, nil)
	pasteKey(t, g)
	if g.prompt.buf != "keep" || !strings.Contains(g.message, "no tool") {
		t.Fatalf("a failed read leaves the text and says why: %q %q", g.prompt.buf, g.message)
	}
}
