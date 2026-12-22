package livetown

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
)

func rom(t *testing.T, dir, name string, fill byte) string {
	b := bytes.Repeat([]byte{fill}, 0x40000)
	h := 0x7fb0
	b[h+0x2a] = 0x33
	b[h+0x2c], b[h+0x2e] = 0x12, 0xed
	b[h+0x2d], b[h+0x2f] = 0x34, 0xcb
	b[h+0x20] = 0x03
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func broadcast(path, title string, hour byte) *bsx.Broadcast {
	used := map[uint16]bool{}
	lci := func() uint16 { v := bsx.NextLCI(used); used[v] = true; return v }
	b := &bsx.Broadcast{
		Welcome: bsx.Channel{Service: 0x0101, Program: 4, Name: "Welcome", LCI: lci(), Timeout: 10, Type: bsx.TypeMessage}, WelcomeTx: "Hi",
		Town: bsx.Channel{Service: 0x0101, Program: 5, Name: "Town", LCI: lci(), Timeout: 10, Type: bsx.TypeTown},
		Dir:  bsx.Channel{Service: 0x0101, Program: 6, Name: "Directory", LCI: lci(), Timeout: 10, Type: bsx.TypeDirectory},
	}
	f := &bsx.File{Channel: bsx.Channel{Service: 0x0103, Program: 1, Name: title, LCI: lci(), Timeout: 10, Type: bsx.TypeFile},
		Path: path, Autostart: 1, Dest: 1, Month: 12, Day: 22, StartH: hour, EndH: hour + 1, AtHome: true}
	b.Folders = []*bsx.Folder{{Name: "Game Factory", Message: "Hello", ID: 2, Files: []*bsx.File{f}}}
	return b
}

// listing maps every file name in dir to its content.
func listing(t *testing.T, dir string) map[string][]byte {
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string][]byte{}
	for _, e := range es {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		m[e.Name()] = b
	}
	return m
}

func names(m map[string][]byte) []string {
	var n []string
	for k := range m {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// expected is what a clean export of b at revision rev looks like, marker and BIOS included.
func expected(t *testing.T, b *bsx.Broadcast, rev byte, bios []byte) map[string][]byte {
	c := *b
	c.ExportID = rev
	dir := t.TempDir()
	if _, err := bsx.Export(&c, dir); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "BS-X Town.sfc"), bios, 0o644)
	_ = writeMarker(dir, Generation{Revision: rev, Fingerprint: Fingerprint(b)})
	return listing(t, dir)
}

func TestSwapReplacesTheWholeGenerationWithTheNextRevision(t *testing.T) {
	src, cache := t.TempDir(), t.TempDir()
	dir, revPath := filepath.Join(cache, "town"), filepath.Join(cache, "town-revision")
	bios := []byte("bios")
	a := broadcast(rom(t, src, "a.bs", 0x11), "Game A", 10)
	b := broadcast(rom(t, src, "b.bs", 0x22), "Game B", 16)
	// Generation A as town.PrepareBroadcast leaves it: exported at revision 7, revision file written, then stamped.
	a.ExportID = 7
	if _, err := bsx.Export(a, dir); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "BS-X Town.sfc"), bios, 0o644)
	_ = os.WriteFile(revPath, []byte{7}, 0o644)
	if err := Stamp(dir, a); err != nil {
		t.Fatal(err)
	}
	// Generation A has a file B does not (the stale one must not survive) and the core holds a stream open.
	_ = os.WriteFile(filepath.Join(dir, "BSX0999-0.bin"), []byte("stale"), 0o644)
	held, err := os.Open(filepath.Join(dir, "BSX0120-0.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if runtime.GOOS == "windows" {
		// Windows refuses to rename a folder holding an open file (Wine allows it): a failed swap must leave
		// generation A running untouched (the client then falls back to Reset). Then the core lets go and it is retried.
		before := listing(t, dir)
		if _, _, err := Swap(broadcast(filepath.Join(src, "b.bs"), "Game B", 16), dir, bios, revPath); err != nil {
			after := listing(t, dir)
			if len(after) != len(before) || Current(dir).Revision != 7 {
				t.Fatalf("running generation changed after a failed swap: %v", err)
			}
		} else {
			t.Skip("this Windows (Wine) renamed over an open file; the rest is covered on Linux")
		}
		held.Close()
	}

	g, changed, err := Swap(b, dir, bios, revPath)
	if err != nil || !changed {
		t.Fatalf("swap: changed=%v err=%v", changed, err)
	}
	if g.Revision != 8 {
		t.Fatalf("revision %d, want 8 (the BIOS ignores a directory with the revision it holds)", g.Revision)
	}
	got, want := listing(t, dir), expected(t, b, 8, bios)
	delete(want, Marker) // checked through Current: it fingerprints the schedule, not the remapped LCIs
	if c := Current(dir); c.Revision != 8 || c.Fingerprint != Fingerprint(broadcast(filepath.Join(src, "b.bs"), "Game B", 16)) {
		t.Fatalf("marker %+v", c)
	}
	for name, w := range want {
		if !bytes.Equal(got[name], w) {
			t.Fatalf("%s is not generation B's", name)
		}
	}
	// Besides generation B only generation A's programme fragments may remain (unlisted, for a download running
	// across the swap), byte for byte A's, under an LCI B does not use.
	aFile := a.Folders[0].Files[0]
	if b.Folders[0].Files[0].LCI == aFile.LCI {
		t.Fatal("generation B reuses generation A's programme LCI for other data: a running download would mix them")
	}
	aParts := expected(t, a, 7, bios)
	for name, data := range got {
		if _, ok := want[name]; ok || name == Marker {
			continue
		}
		if !strings.HasPrefix(name, fmt.Sprintf("BSX%04X-", aFile.LCI)) || !bytes.Equal(aParts[name], data) {
			t.Fatalf("%s left in the new generation (only A's programme fragments may be carried)", name)
		}
	}
	if _, ok := got[fmt.Sprintf("BSX%04X-0.bin", aFile.LCI)]; !ok {
		t.Fatal("generation A's programme was dropped while a download may still read it")
	}
	if r, _ := os.ReadFile(revPath); len(r) != 1 || r[0] != 8 {
		t.Fatalf("revision file %v, want [8]", r)
	}
	for _, leftover := range []string{dir + ".next", dir + ".old"} {
		if _, err := os.Stat(leftover); err == nil {
			t.Fatalf("%s left behind", leftover)
		}
	}

	// Same schedule again: nothing is rewritten and the revision stays, so the BIOS keeps its list.
	before := listing(t, dir)
	g2, changed, err := Swap(broadcast(filepath.Join(src, "b.bs"), "Game B", 16), dir, bios, revPath)
	if err != nil || changed || g2.Revision != 8 {
		t.Fatalf("unchanged schedule: changed=%v rev=%d err=%v", changed, g2.Revision, err)
	}
	after := listing(t, dir)
	for name := range before {
		if !bytes.Equal(before[name], after[name]) {
			t.Fatalf("%s rewritten for an unchanged schedule", name)
		}
	}
}

func TestSwapFailureKeepsTheRunningGeneration(t *testing.T) {
	src, cache := t.TempDir(), t.TempDir()
	dir, revPath := filepath.Join(cache, "town"), filepath.Join(cache, "town-revision")
	a := broadcast(rom(t, src, "a.bs", 0x11), "Game A", 10)
	if _, _, err := Swap(a, dir, []byte("bios"), revPath); err != nil {
		t.Fatal(err)
	}
	before := listing(t, dir)
	broken := broadcast(filepath.Join(src, "missing.bs"), "Gone", 12)
	if _, changed, err := Swap(broken, dir, []byte("bios"), revPath); err == nil || changed {
		t.Fatalf("a failed export must report an error: changed=%v err=%v", changed, err)
	}
	after := listing(t, dir)
	if len(after) != len(before) {
		t.Fatalf("running generation changed: %v -> %v", names(before), names(after))
	}
	for name := range before {
		if !bytes.Equal(before[name], after[name]) {
			t.Fatalf("%s changed after a failed swap", name)
		}
	}
	if _, err := os.Stat(dir + ".next"); err == nil {
		t.Fatal("staging folder left behind")
	}
}

func TestSwapNeverReusesTheHeldRevision(t *testing.T) {
	src, cache := t.TempDir(), t.TempDir()
	dir, revPath := filepath.Join(cache, "town"), filepath.Join(cache, "town-revision")
	a := broadcast(rom(t, src, "a.bs", 0x11), "Game A", 10)
	_ = os.WriteFile(revPath, []byte{254}, 0o644)
	g, _, err := Swap(a, dir, nil, revPath)
	if err != nil || g.Revision != 255 {
		t.Fatalf("rev %d err %v", g.Revision, err)
	}
	// The revision file was reset by something else to one below the held revision: +1 would repeat it.
	_ = os.WriteFile(revPath, []byte{254}, 0o644)
	g, _, err = Swap(broadcast(filepath.Join(src, "a.bs"), "Game A", 11), dir, nil, revPath)
	if err != nil || g.Revision == 255 {
		t.Fatalf("rev %d repeats the held one (err %v)", g.Revision, err)
	}
}

// The revision is one byte and wraps 255 -> 0. The real BIOS takes the new list after a wrap (it compares for
// inequality, not order: liveswap -rev1 255, docs/wiki/Native-reception-acceptance.md), so 0 is a valid next revision.
func TestSwapWrapsTheRevisionFrom255To0(t *testing.T) {
	src, cache := t.TempDir(), t.TempDir()
	dir, revPath := filepath.Join(cache, "town"), filepath.Join(cache, "town-revision")
	_ = os.WriteFile(revPath, []byte{254}, 0o644)
	g, _, err := Swap(broadcast(rom(t, src, "a.bs", 0x11), "Game A", 10), dir, nil, revPath)
	if err != nil || g.Revision != 255 {
		t.Fatalf("rev %d err %v", g.Revision, err)
	}
	g, changed, err := Swap(broadcast(filepath.Join(src, "a.bs"), "Game A", 11), dir, nil, revPath)
	if err != nil || !changed || g.Revision != 0 || Current(dir).Revision != 0 {
		t.Fatalf("after 255: rev %d (held %d) changed %v err %v, want 0", g.Revision, Current(dir).Revision, changed, err)
	}
	if b, _ := os.ReadFile(revPath); len(b) != 1 || b[0] != 0 {
		t.Fatalf("revision file %v, want [0]", b)
	}
}
