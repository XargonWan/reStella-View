package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/platform"
)

func TestBrowserNavigationAndRomCount(t *testing.T) {
	base := t.TempDir()
	_ = os.MkdirAll(filepath.Join(base, "B sub"), 0o755)
	_ = os.MkdirAll(filepath.Join(base, "a sub"), 0o755)
	_ = os.MkdirAll(filepath.Join(base, ".hidden"), 0o755)
	_ = os.WriteFile(filepath.Join(base, "x.sfc"), []byte{1}, 0o644)
	_ = os.WriteFile(filepath.Join(base, "y.ZIP"), []byte{1}, 0o644)
	_ = os.WriteFile(filepath.Join(base, "notes.txt"), []byte{1}, 0o644)
	b := &browser{roots: []root{{"Test", base}}}
	b.open(0) // root list -> into the root
	if b.dir != base || len(b.names) != 2 || b.names[0] != "a sub" || b.romCount != 2 {
		t.Fatalf("dir=%q names=%v roms=%d", b.dir, b.names, b.romCount)
	}
	b.open(0)
	if b.dir != filepath.Join(base, "a sub") {
		t.Fatalf("%q", b.dir)
	}
	b.up()
	b.up() // at a root: back to the root list
	if b.dir != "" || b.rows() != 1 {
		t.Fatalf("dir=%q rows=%d", b.dir, b.rows())
	}
}

func TestBrowserUnreadableFolderKeepsPlace(t *testing.T) {
	b := &browser{dir: "/keep"}
	b.enter(filepath.Join(t.TempDir(), "missing"))
	if b.dir != "/keep" || b.note == "" {
		t.Fatalf("dir=%q note=%q", b.dir, b.note)
	}
}

func TestBrowseRootsUsesAndroidStorageHook(t *testing.T) {
	sd := t.TempDir()
	platform.StorageRoots = func() string { return "Internal memory|" + sd + "\nGone|/definitely/not/here\nbroken line" }
	defer func() { platform.StorageRoots = nil }()
	found := false
	for _, r := range browseRoots() {
		if r.Path == sd && r.Label == "Internal memory" {
			found = true
		}
		if r.Path == "/definitely/not/here" {
			t.Fatal("non-existent storage must be dropped")
		}
	}
	if !found {
		t.Fatal("hook root missing")
	}
}
