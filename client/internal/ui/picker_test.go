package ui

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/platform"
)

func TestPickResultOnlyReportsRealFailures(t *testing.T) {
	g := &Game{}
	var picked []string
	f := g.pickResult(func(p string) { picked = append(picked, p) })
	f("/roms", nil)
	f("", platform.ErrCancelled)
	if len(picked) != 1 || picked[0] != "/roms" || g.message != "" {
		t.Fatalf("a cancel says nothing: %v %q", picked, g.message)
	}
	f("", errors.New("boom"))
	if len(picked) != 1 || g.message == "" {
		t.Fatalf("a failure is shown: %q", g.message)
	}
}

func TestExistingDir(t *testing.T) {
	d := t.TempDir()
	file := filepath.Join(d, "f")
	_ = os.WriteFile(file, nil, 0o644)
	if existingDir(d) != d || existingDir(file) != "" || existingDir("") != "" || existingDir(filepath.Join(d, "no")) != "" {
		t.Fatal("only a folder that exists is a start folder")
	}
}

func TestWithoutAChooserTheBuiltInBrowserOpens(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Windows and macOS always have a chooser; this is the Linux fallback")
	}
	t.Setenv("PATH", t.TempDir()) // no zenity, no kdialog
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	g := &Game{}
	g.pickFolder("Choose a ROM folder", "", func(string) {})
	if g.mode != modeBrowse {
		t.Fatal("no native chooser: the built-in browser must open")
	}
	g.mode = modeMenu
	g.pickFile("Select your BS-X BIOS file", "", []string{".bin"}, func(string) {})
	if g.mode != modeBrowse || !g.br.fileMode {
		t.Fatal("same for a file")
	}
}

func TestWithAChooserTheMenuStaysAndTheAnswerArrives(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in chooser is a Unix shell script")
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "zenity"), []byte("#!/bin/sh\necho /chosen/by/os\n"), 0o755)
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CURRENT_DESKTOP", "")
	g := &Game{}
	got := make(chan string, 1)
	g.pickFolder("Choose a ROM folder", "", func(p string) { got <- p })
	if g.mode == modeBrowse {
		t.Fatal("the built-in browser must not open when the system chooser did")
	}
	select {
	case p := <-got:
		if p != "/chosen/by/os" {
			t.Fatal(p)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no answer")
	}
}
