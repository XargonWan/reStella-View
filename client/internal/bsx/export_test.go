package bsx

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testROM(t *testing.T, dir string) string {
	b := make([]byte, 0x40000)
	h := 0x7fb0
	b[h+0x2a] = 0x33
	b[h+0x2c], b[h+0x2e] = 0x12, 0xed
	b[h+0x2d], b[h+0x2f] = 0x34, 0xcb
	b[h+0x20] = 0x03
	p := filepath.Join(dir, "rom.dat")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// The golden hashes were produced by the Python launcher's exporter (itself a port of SatellaWave),
// so this test keeps both implementations byte-identical.
func TestExportMatchesPythonGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		LCI   map[string]uint16 `json:"lci"`
		Files map[string]string `json:"files"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	used := map[uint16]bool{}
	lci := func() uint16 { v := NextLCI(used); used[v] = true; return v }
	rom := testROM(t, t.TempDir())
	b := &Broadcast{
		Welcome: Channel{Service: 0x0101, Program: 4, Name: "Welcome", LCI: lci(), Timeout: 10, Type: TypeMessage}, WelcomeTx: "Welcome to reStella View!",
		Town: Channel{Service: 0x0101, Program: 5, Name: "Town", LCI: lci(), Timeout: 10, Type: TypeTown}, TownApu: 3,
		Dir:   Channel{Service: 0x0101, Program: 6, Name: "Directory", LCI: lci(), Timeout: 10, Type: TypeDirectory},
		Extra: []Channel{{Service: 0x0101, Program: 8, Name: "Time", Timeout: 10}, {Service: 0x0102, Program: 0x30, Name: "TimeG", Timeout: 10}},
	}
	f := &File{Channel: Channel{Service: 0x0103, Program: 0, Name: "Lemmings", LCI: lci(), Timeout: 10, Type: TypeFile}, Desc: "Now on air: Lemmings!", Path: rom,
		Autostart: 1, Dest: 1, Month: 12, Day: 19, StartH: 10, StartM: 30, EndH: 11, EndM: 0}
	b.Folders = []*Folder{{Name: "Broadcast Station", Message: "Hello!", ID: 2, Mugshot: 16, Files: []*File{f}}}
	for k, want := range map[string]uint16{"welcome": b.Welcome.LCI, "town": b.Town.LCI, "dir": b.Dir.LCI, "file": f.LCI} {
		if golden.LCI[k] != want {
			t.Fatalf("LCI %s = %d, golden %d", k, want, golden.LCI[k])
		}
	}
	out := t.TempDir()
	n, err := Export(b, out)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(golden.Files) {
		t.Fatalf("wrote %d files, golden has %d", n, len(golden.Files))
	}
	for name, want := range golden.Files {
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s differs from the Python exporter: %s != %s", name, got, want)
		}
	}
}

func TestSJISAndCut(t *testing.T) {
	if got := SJIS("A\nB"); string(got) != "A\rB" {
		t.Fatalf("newline: %q", got)
	}
	if len(SJIS("ようこそ")) != 8 {
		t.Fatal("hiragana must be 2 bytes each")
	}
	if c := Cut("ようこそ、reStella", 5); len(SJIS(c)) > 5 || c != "よう" {
		t.Fatalf("cut: %q", c)
	}
}

func TestSaveChannelFileFragments(t *testing.T) {
	dir := t.TempDir()
	data := make([]byte, 51200)
	ps, err := SaveChannelFile(data, 0x127, dir)
	if err != nil || len(ps) != 2 {
		t.Fatalf("%v %v", ps, err)
	}
	b0, _ := os.ReadFile(ps[0])
	if len(b0) != 10+32768 || b0[5] != 1 || b0[6] != 2 {
		t.Fatalf("header %v", b0[:10])
	}
}

func TestRejectsOversizedDestination(t *testing.T) {
	big := filepath.Join(t.TempDir(), "big.dat")
	_ = os.WriteFile(big, make([]byte, 0x180000), 0o644)
	f := &File{Channel: Channel{Service: 0x0103, LCI: 0x127}, Path: big, Dest: 1}
	b := &Broadcast{Dir: Channel{LCI: 0x126}, Folders: []*Folder{{Name: "F", Files: []*File{f}}}}
	if _, err := Export(b, t.TempDir()); err == nil {
		t.Fatal("expected an error for a file that does not fit PSRAM")
	}
}

func TestNextLCISequence(t *testing.T) {
	used := map[uint16]bool{}
	var seq []uint16
	for i := 0; i < 40; i++ {
		v := NextLCI(used)
		used[v] = true
		seq = append(seq, v)
	}
	if seq[0] != 0x120 || seq[1] != 0x125 || seq[2] != 0x126 {
		t.Fatalf("%x", seq[:3])
	}
	for _, v := range seq {
		if v == 0x124 {
			t.Fatal("0x124 is reserved for the channel map")
		}
	}
}

func TestAtHomeIsOneBitOfTheFileFlags(t *testing.T) {
	mk := func(home bool) []byte {
		return fileEntry(&File{Channel: Channel{Service: 0x0103, Name: "P"}, ID: 1, Desc: "d", AtHome: home}, 0x80000)
	}
	on, off := mk(true), mk(false)
	if len(on) != len(off) {
		t.Fatal("same length")
	}
	n := 0
	for i := range on {
		if on[i] != off[i] {
			n++
			if on[i] != 0x00 || off[i] != 0x04 {
				t.Fatalf("byte %d: %02x vs %02x (the bit means NOT at home)", i, on[i], off[i])
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d bytes differ", n)
	}
}

// Destination follows SatellaWave's default and never picks PSRAM (Error 09 in Snes9x on view now).
func TestDestinationNeverPSRAM(t *testing.T) {
	for size, want := range map[int]byte{0x40000: 3, 0x80000: 3, 0x80001: 2, 0x100000: 2} {
		if got := Destination(size); got != want {
			t.Errorf("Destination(%#x) = %d, want %d", size, got, want)
		}
	}
}
