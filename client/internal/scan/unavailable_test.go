package scan

import (
	"os"
	"path/filepath"
	"testing"
)

// A ROM folder that is momentarily missing (external drive not mounted yet) keeps what was found in it, instead of
// an index with no ROMs (an empty town); a folder that is there but emptied is forgotten as before.
func TestAFolderThatIsMomentarilyMissingKeepsItsROMs(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "drive")
	_ = os.MkdirAll(dir, 0o755)
	rom := make([]byte, 0x8000)
	rom[3] = 7
	_ = os.WriteFile(filepath.Join(dir, "a.sfc"), rom, 0o644)
	ix := NewIndex("")
	ix.Scan([]string{dir})
	if ix.Count() != 1 {
		t.Fatalf("count %d", ix.Count())
	}
	_ = os.Rename(dir, dir+".away")
	ix.Scan([]string{dir})
	if ix.Count() != 1 {
		t.Fatal("an unavailable folder emptied the index")
	}
	_ = os.Rename(dir+".away", dir)
	_ = os.Remove(filepath.Join(dir, "a.sfc"))
	ix.Scan([]string{dir})
	if ix.Count() != 0 {
		t.Fatal("a ROM removed from a present folder must be forgotten")
	}
}
