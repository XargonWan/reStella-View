package bsx

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestIncludeChain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "payload.bin")
	payload := []byte("synthetic")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	second := &File{Channel: Channel{Service: 1, Program: 5, LCI: 0x126, Type: 5}, Path: path}
	first := &File{Channel: Channel{Service: 1, Program: 4, LCI: 0x125, Type: 5}, Path: path}
	parent := &File{Channel: Channel{Service: 1, Program: 3, LCI: 0x123, Type: 5}, ID: 8, Path: path, Includes: []*File{first, second}}
	b := &Broadcast{
		Welcome: Channel{Service: 1, LCI: 0x120, Type: 1},
		Town:    Channel{Service: 1, Program: 1, LCI: 0x121, Type: 2},
		Dir:     Channel{Service: 1, Program: 2, LCI: 0x122, Type: 3},
		Folders: []*Folder{{Name: "Games", Files: []*File{parent}}},
	}
	if _, err := Export(b, dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "BSX0122-0.bin"))
	if err != nil {
		t.Fatal(err)
	}
	d := raw[10:]
	if len(d) < 2 || d[1] != 2 || !bytes.Contains(d, []byte("Include Files\x00")) {
		t.Fatal("missing hidden include folder")
	}
	for _, pointer := range [][]byte{{0, 1, 0, 4, 0, 0}, {0, 1, 0, 5, 0, 0}} {
		if !bytes.Contains(d, pointer) {
			t.Fatalf("missing chain pointer %x", pointer)
		}
	}
	channelMap, err := os.ReadFile(filepath.Join(dir, "BSX0124-0.bin"))
	if err != nil {
		t.Fatal(err)
	}
	for i, program := range []byte{0, 1, 4, 5, 3, 2} {
		offset := 16 + i*13
		if len(channelMap) < offset+3 || channelMap[offset+1] != 0 || channelMap[offset+2] != program {
			t.Fatalf("unexpected channel order at index %d", i)
		}
	}
	for _, name := range []string{"BSX0125-0.bin", "BSX0126-0.bin"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || len(raw) < 10 || !bytes.Equal(raw[10:], payload) {
			t.Fatalf("invalid include payload %s: %v", name, err)
		}
	}
}
