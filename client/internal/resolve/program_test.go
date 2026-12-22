package resolve

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/scan"
)

// twoProgrammeDump is a 1 MiB pack dump, block i filled with 0x10+i: programme A (HiROM header at 0xFFB0, blocks
// 0-2) and programme B (LoROM header at 0x67FB0, blocks 3-6).
func twoProgrammeDump() []byte {
	d := make([]byte, 0, 0x100000)
	for i := 0; i < 8; i++ {
		d = append(d, bytes.Repeat([]byte{byte(0x10 + i)}, 0x20000)...)
	}
	for _, h := range []struct {
		off int
		bm  byte
	}{{0xffb0, 0x07}, {0x67fb0, 0x78}} {
		copy(d[h.off+0x20:], []byte{h.bm, 0, 0, 0})
		d[h.off+0x2a] = 0x33
		copy(d[h.off+0x2c:], []byte{0x34, 0x12, 0xcb, 0xed})
	}
	return d
}

func TestCheckHandsOutTheSelectedProgrammeOfACombinedDump(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), []byte("b"), 0o644)
	dump := twoProgrammeDump()
	f, _ := os.Create(filepath.Join(dir, "dump.zip"))
	zw := zip.NewWriter(f)
	w, _ := zw.Create("dump.sfc")
	w.Write(dump)
	zw.Close()
	f.Close()
	sum := sha256.Sum256(dump)
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})

	m := manifest(hex.EncodeToString(sum[:]))
	if r := Check(m, ix, sys); r.Status != Ready || r.Files[0].Size != 0x100000 {
		t.Fatalf("no selector = the whole dump, as before: %+v", r)
	}
	m.Files[0].ProgramHeader = 0x67fb0
	r := Check(m, ix, sys)
	if r.Status != Ready || len(r.Files) != 1 || r.Files[0].Size != 0x80000 || r.Files[0].Member != "" {
		t.Fatalf("selected programme: %+v", r)
	}
	p, err := os.ReadFile(r.Files[0].Path)
	if err != nil || len(p) != 0x80000 || p[0x100] != 0x13 || p[3*0x20000+0x100] != 0x16 {
		t.Fatalf("selected file is not blocks 3-6 (%v)", err)
	}
	if got, _ := Materialize(r.Files[0]); got != r.Files[0].Path {
		t.Errorf("Materialize must return the selected file, got %s", got)
	}
	m.Files[0].ProgramHeader = 0x47fb0 // no header there
	if r := Check(m, ix, sys); r.Status != MissingROM {
		t.Errorf("a wrong selector must make the ROM missing, got %v", r.Status)
	}
}
