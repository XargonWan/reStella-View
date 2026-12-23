package town

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/biospatch"
)

// A Japanese BIOS whose fan translation cannot be fetched boots unchanged, the user is told why, and the user's
// file on disk is not written.
func TestBootBIOSFallsBackAndNeverWritesTheUserFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "BS-X.bin")
	bios := bytes.Repeat([]byte{0x5A}, 1<<20)
	if err := os.WriteFile(path, bios, 0o644); err != nil {
		t.Fatal(err)
	}
	oldT, oldF := biospatch.Translations, biospatch.Fetch
	t.Cleanup(func() { biospatch.Translations, biospatch.Fetch = oldT, oldF })
	biospatch.Translations = func() ([]biospatch.Translation, error) {
		return []biospatch.Translation{{ID: "t", Name: "T", SourceSHA256: biospatch.SHA256(bios), URL: "x"}}, nil
	}
	fetched := 0
	biospatch.Fetch = func(string) ([]byte, error) { fetched++; return nil, errors.New("offline") }
	data, _ := os.ReadFile(path)
	var notes []string
	out := BootBIOS(data, Options{BIOSTranslation: true, CacheDir: t.TempDir(), Note: func(s string) { notes = append(notes, s) }})
	if !bytes.Equal(out, bios) || len(notes) != 1 || !strings.Contains(notes[0], "Japanese BIOS as it is") {
		t.Fatalf("want the original BIOS and a note, got notes %q", notes)
	}
	if on, _ := os.ReadFile(path); !bytes.Equal(on, bios) {
		t.Fatal("user's BIOS file changed")
	}
	notes = nil
	BootBIOS(data, Options{BIOSTranslation: false, Note: func(s string) { notes = append(notes, s) }})
	if fetched != 1 || len(notes) != 0 {
		t.Fatalf("translation off must not fetch or note (fetched %d, notes %q)", fetched, notes)
	}
}
