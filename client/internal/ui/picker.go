package ui

import (
	"errors"
	"os"

	"github.com/XargonWan/reStella-View/client/internal/platform"
)

// pickFolder asks for a folder with the operating system's own chooser. On a system that has none (no zenity or
// kdialog on Linux, say) the built-in browser is used instead, so the button always does something.
func (g *Game) pickFolder(title, start string, onPick func(string)) {
	req := platform.Request{Kind: platform.PickFolder, Title: title, Start: existingDir(start)}
	if platform.Pick(req, g.pickResult(onPick)) {
		return
	}
	g.openBrowser(title, start, onPick)
}

// pickFile asks for one file (any name) with the given extensions; same fallback.
func (g *Game) pickFile(title, start string, exts []string, onPick func(string)) {
	req := platform.Request{Kind: platform.PickFile, Title: title, Start: existingDir(start), Exts: exts}
	if platform.Pick(req, g.pickResult(onPick)) {
		return
	}
	g.openFileBrowser(title, start, exts, onPick)
}

// pickResult runs on the chooser's goroutine: a closed dialog is silent, any other failure is shown.
func (g *Game) pickResult(onPick func(string)) func(string, error) {
	return func(p string, err error) {
		switch {
		case err == nil:
			onPick(p)
		case errors.Is(err, platform.ErrCancelled):
		default:
			g.say("The file chooser failed: %v", err)
		}
	}
}

func existingDir(p string) string {
	if st, err := os.Stat(p); p != "" && err == nil && st.IsDir() {
		return p
	}
	return ""
}
