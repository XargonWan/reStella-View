package bsx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// packDump is a 1 MiB Memory Pack dump: block i filled with 0x10 + i, a HiROM BS header in block 0 allocating
// blocks 0, 1, 2, 7 (the shape of Tamori no Picross 8-13 sharing the pack with another programme). Same bytes as the
// launcher test's _pack_dump().
func packDump() []byte {
	d := make([]byte, 0, 0x100000)
	for i := 0; i < 8; i++ {
		for j := 0; j < 0x20000; j++ {
			d = append(d, byte(0x10+i))
		}
	}
	h := 0xffb0
	copy(d[h+0x20:], []byte{0x87, 0, 0, 0})
	d[h+0x2a] = 0x33
	copy(d[h+0x2c:], []byte{0x34, 0x12, 0xcb, 0xed})
	return d
}

// Same digest as PACK_DUMP_EXPORT_SHA256 in launcher/tests/test_launcher.py (Go/Python parity).
const packDumpExportSHA256 = "568ec7c7d45412a10ed5efa29d1b6a53774845803379792bc84d7a97d90ba6f5"

func TestExportGathersTheBlocksOfAPackDump(t *testing.T) {
	src := filepath.Join(t.TempDir(), "dump.sfc")
	if err := os.WriteFile(src, packDump(), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &Broadcast{
		Dir: Channel{Service: 0x0101, Program: 0x0006, Name: "D", LCI: 0x122, Timeout: 10, Type: TypeDirectory},
		Folders: []*Folder{{Name: "F", Message: "m", Files: []*File{{Channel: Channel{Service: 0x0103, Program: 0x0100,
			Name: "Picross", LCI: 0x123, Timeout: 10, Type: TypeFile}, Path: src, Dest: Destination(0x100000)}}}},
	}
	out := t.TempDir()
	if _, err := Export(b, out); err != nil {
		t.Fatal(err)
	}
	var data []byte
	for i := 0; i < 16; i++ {
		f, err := os.ReadFile(filepath.Join(out, fmt.Sprintf("BSX0123-%d.bin", i)))
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, f[10:]...)
	}
	if _, err := os.Stat(filepath.Join(out, "BSX0123-16.bin")); err == nil || len(data) != 0x80000 {
		t.Fatalf("payload is %#x bytes, want 0x80000", len(data))
	}
	for i, want := range []byte{0x10, 0x11, 0x12, 0x17} {
		if data[i*0x20000+0x100] != want {
			t.Errorf("block %d = %#x, want %#x (block 3 must be pack block 7)", i, data[i*0x20000+0x100], want)
		}
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != packDumpExportSHA256 {
		t.Errorf("payload sha256 %x differs from the Python exporter's", sum)
	}
}

func TestProgramBlocksKeepsContiguousAndExtractedFiles(t *testing.T) {
	d := packDump()
	if programBlocks(d, 0xffb0) == nil {
		t.Fatal("non-contiguous dump not gathered")
	}
	for _, bm := range []byte{0x0f, 0xf0} { // contiguous; extracted file keeping its old pack position
		d[0xffd0] = bm
		if programBlocks(d, 0xffb0) != nil {
			t.Errorf("bitmap %#x must keep the linear read", bm)
		}
	}
	if programBlocks(packDump()[:0x80000], 0xffb0) != nil {
		t.Error("block 7 outside the file must keep the linear read")
	}
}
