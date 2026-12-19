package scan

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestScanByHashIgnoresNamesHeadersAndZips(t *testing.T) {
	dir := t.TempDir()
	rom := make([]byte, 8192)
	for i := range rom {
		rom[i] = byte(i)
	}
	sum := sha256.Sum256(rom)
	want := hex.EncodeToString(sum[:])
	_ = os.WriteFile(filepath.Join(dir, "totally renamed.sfc"), rom, 0o644)
	sub := filepath.Join(dir, "sub")
	_ = os.MkdirAll(sub, 0o755)
	f, _ := os.Create(filepath.Join(sub, "x.zip"))
	zw := zip.NewWriter(f)
	w, _ := zw.Create("whatever.smc")
	w.Write(append(make([]byte, 512), rom...)) // copier header
	zw.Close()
	f.Close()
	ix := NewIndex(filepath.Join(dir, "cache.json"))
	files, hashed := ix.Scan([]string{dir})
	if files != 2 || hashed != 2 {
		t.Fatalf("files=%d hashed=%d", files, hashed)
	}
	h, ok := ix.Lookup(want)
	if !ok || h.Size != len(rom) {
		t.Fatalf("not found / wrong size: %+v", h)
	}
	// incremental: nothing re-hashed the second time, even from a fresh index
	ix2 := NewIndex(filepath.Join(dir, "cache.json"))
	if _, hashed := ix2.Scan([]string{dir}); hashed != 0 {
		t.Fatalf("expected cached scan, hashed=%d", hashed)
	}
	if _, ok := ix2.Lookup(want); !ok {
		t.Fatal("lost after cached scan")
	}
}

func TestZipBombAndJunkAreSkipped(t *testing.T) {
	dir := t.TempDir()
	f, _ := os.Create(filepath.Join(dir, "bomb.zip"))
	zw := zip.NewWriter(f)
	w, _ := zw.Create("huge.sfc")
	w.Write(make([]byte, maxROM+1024))
	zw.Close()
	f.Close()
	ix := NewIndex("")
	ix.Scan([]string{dir})
	if ix.Count() != 0 {
		t.Fatal("oversized member must be ignored")
	}
}
