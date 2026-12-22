package bsx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// combinedDump is packDump() plus a second programme: a LoROM BS header at 0x67FB0 allocating blocks 3-6 (the shape
// of Bakushow Mondai inside the Tamori no Picross 8-13 dump). Same bytes as the launcher test's _combined_dump().
func combinedDump() []byte {
	d := packDump()
	h := 0x67fb0
	copy(d[h+0x20:], []byte{0x78, 0, 0, 0})
	d[h+0x2a] = 0x33
	copy(d[h+0x2c:], []byte{0x78, 0x56, 0x87, 0xa9})
	return d
}

// Same digest as SECOND_PROGRAM_EXPORT_SHA256 in launcher/tests/test_launcher.py (Go/Python parity).
const secondProgramExportSHA256 = "11cb6d61016912786c1312386d68ec70fa4627ab47a4cc1f7aebcbdd3c7e7b10"

func TestSelectProgramGivesTheSecondProgrammeAlone(t *testing.T) {
	p, err := SelectProgram(combinedDump(), 0x67fb0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 0x80000 {
		t.Fatalf("programme is %#x bytes, want 0x80000", len(p))
	}
	for i, want := range []byte{0x13, 0x14, 0x15, 0x16} {
		if p[i*0x20000+0x100] != want {
			t.Errorf("block %d = %#x, want %#x", i, p[i*0x20000+0x100], want)
		}
	}
	if findBSHeader(p) != 0x7fb0 {
		t.Fatalf("the selected programme's header must be the first one found, got %#x", findBSHeader(p))
	}
	src := filepath.Join(t.TempDir(), "prog.bs")
	if err := os.WriteFile(src, p, 0o644); err != nil {
		t.Fatal(err)
	}
	b := &Broadcast{
		Dir: Channel{Service: 0x0101, Program: 0x0006, Name: "D", LCI: 0x122, Timeout: 10, Type: TypeDirectory},
		Folders: []*Folder{{Name: "F", Message: "m", Files: []*File{{Channel: Channel{Service: 0x0103, Program: 0x0100,
			Name: "Bakushow", LCI: 0x123, Timeout: 10, Type: TypeFile}, Path: src, Dest: Destination(len(p))}}}},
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
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != secondProgramExportSHA256 {
		t.Errorf("payload sha256 %x differs from the Python exporter's", sum)
	}
}

func TestSelectProgramRefusesAWrongSelector(t *testing.T) {
	d := combinedDump()
	for _, off := range []int{0x7fb0, len(d)} { // no header; outside the file
		if _, err := SelectProgram(d, off, 0); err == nil {
			t.Errorf("offset %#x must be refused", off)
		}
	}
	w := combinedDump()
	w[0x67fd0] = 0x70 // blocks 4-6: the header's own block 3 is not allocated
	if _, err := SelectProgram(w, 0x67fb0, 0); err == nil {
		t.Error("a header outside its first allocated block must be refused")
	}
	if _, err := SelectProgram(d, 0xffb0, 0); err != nil {
		t.Errorf("the first programme is selectable too: %v", err)
	}
	if _, err := SelectProgram(d[:0xc0000], 0x67fb0, 0); err == nil {
		t.Error("a block beyond the file must be refused")
	}
}

// A stale bitmap (Gekkan Coin Toss: 0x21 on a full 1 MiB programme) is overridden by program_blocks: the blocks are
// kept and the copy's bitmap names them contiguously, so the exporter sends the whole programme.
func TestSelectProgramBlocksOverrideAStaleBitmap(t *testing.T) {
	p, err := SelectProgram(packDump(), 0, 0xff)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 0x100000 || p[7*0x20000+0x100] != 0x17 || p[0xffd0] != 0xff {
		t.Fatalf("override: %#x bytes, bitmap %#x", len(p), p[0xffd0])
	}
	if p, _ := SelectProgram(packDump(), 0, 0x05); len(p) != 0x40000 || p[0x20100] != 0x12 || p[0xffd0] != 0x03 {
		t.Fatal("blocks 0 and 2 must give a 2-block copy with bitmap 0x03")
	}
	if _, err := SelectProgram(packDump(), 0, 0x06); err == nil {
		t.Error("blocks that leave out the header's block must be refused")
	}
}
