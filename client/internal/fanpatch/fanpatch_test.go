package fanpatch

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every embedded patch is byte-identical to a file kept in station/translation-patches (the canonical copy, with
// its licence notice), and is named after its own SHA-256.
func TestEmbeddedPatchesAreCopiesOfTheStationFiles(t *testing.T) {
	station := map[string]bool{}
	paths, _ := filepath.Glob("../../../station/translation-patches/*/*")
	for _, p := range paths {
		if l := strings.ToLower(p); strings.HasSuffix(l, ".bps") || strings.HasSuffix(l, ".ips") {
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			s := sha256.Sum256(b)
			station[hex.EncodeToString(s[:])] = true
		}
	}
	if len(station) == 0 {
		t.Fatal("no station patches found")
	}
	ents, err := fs.ReadDir(files, "patches")
	if err != nil || len(ents) == 0 {
		t.Fatal("no embedded patches", err)
	}
	for _, e := range ents {
		sha := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if !station[sha] {
			t.Errorf("%s is not a station/translation-patches file", e.Name())
		}
		if _, ok := Get(sha); !ok || !Has(sha) {
			t.Errorf("%s: Get/Has fail (name is not its sha256?)", e.Name())
		}
	}
	if _, ok := Get(strings.Repeat("0", 64)); ok || Has(strings.Repeat("0", 64)) {
		t.Error("an unknown patch was found")
	}
}
