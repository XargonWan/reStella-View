package resolve

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func manifest(sha string) station.Manifest {
	m := station.Manifest{ID: "x", Title: "X", Region: "NTSC-J", Revision: "1", LoadMode: "bsx_rom",
		Files: []station.File{{Role: "rom", Name: "a.sfc", SHA256: sha, Source: "user_provided"}}}
	m.Core.ID = "snes9x"
	m.Bios = &struct {
		Name string `json:"name"`
	}{"BS-X.bin"}
	return m
}

func TestCheckStatusesAndNoDownloadHints(t *testing.T) {
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 4096)
	rom[0] = 7
	_ = os.WriteFile(filepath.Join(dir, "a.sfc"), rom, 0o644)
	sum := sha256.Sum256(rom)
	sha := hex.EncodeToString(sum[:])
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	m := manifest(sha)
	if r := Check(m, ix, sys); r.Status != MissingBIOS {
		t.Fatalf("want MissingBIOS, got %v", r.Status)
	}
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), []byte("b"), 0o644)
	if r := Check(m, ix, sys); r.Status != Ready || len(r.Files) != 1 {
		t.Fatalf("want Ready, got %v", r.Status)
	}
	m.Files[0].SHA256 = strings.Repeat("0", 64)
	r := Check(m, ix, sys)
	if r.Status != MissingROM || len(r.Missing) == 0 || r.Missing[0].SHA256 == "" || r.Missing[0].Region != "NTSC-J" {
		t.Fatalf("missing ROM must describe the file: %+v", r)
	}
	m.LoadMode = "placeholder"
	if Check(m, ix, sys).Status != Unsupported {
		t.Fatal("placeholder content is unsupported")
	}
}

func TestMaterializeExtractsOnlyBasenameToCache(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	zp := filepath.Join(t.TempDir(), "e.zip")
	f, _ := os.Create(zp)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("../../evil.sfc")
	w.Write(make([]byte, 2048))
	zw.Close()
	f.Close()
	out, err := Materialize(scan.Hit{Path: zp, Member: "../../evil.sfc", SHA256: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(out) != "evil.sfc" || !strings.Contains(out, filepath.Join("cache", "content", strings.Repeat("ab", 32))) {
		t.Fatalf("unsafe output path: %s", out)
	}
}
