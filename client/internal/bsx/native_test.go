package bsx

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The SatellaWave export of tests/fixtures/satellawave/native (tools/sw-harness/make_fixtures.py), byte for byte:
// a shop folder with two items, a download with an include, a second file, an Event Plaza and two time channels.
// Shop items must also appear in the channel map, as SatellaWave and the Python exporter list them.
func TestNativeExportMatchesSatellaWave(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "tests", "fixtures", "satellawave", "native")
	saved, err := os.ReadFile(filepath.Join(dir, "saved.xml"))
	if err != nil {
		t.Fatal(err)
	}
	pay := func(n string) string { return filepath.Join(dir, "payload", n) }
	var npc [64]bool
	npc[0], npc[40], npc[63] = true, true, true
	b := &Broadcast{
		Welcome: Channel{Service: 0x0101, Program: 0x0004, Name: "Welcome Message", LCI: 0x120, Timeout: 10, Type: TypeMessage}, WelcomeTx: "Welcome & \"hello\" <reStella>\nsecond line",
		Town: Channel{Service: 0x0101, Program: 0x0005, Name: "Town Status", LCI: 0x121, Timeout: 10, Type: TypeTown}, TownApu: 3, TownRadio: 1, TownNPC: npc, TownFountain: 12, TownSeason: 4,
		Dir: Channel{Service: 0x0101, Program: 0x0006, Name: "Directory", LCI: 0x122, Timeout: 10, Type: TypeDirectory},
		Folders: []*Folder{
			{Name: "Shop", Message: "Buy\nsomething", Purpose: 1, Type: 1, ID: 40, Mugshot: 3, Items: []Item{
				{ID: 7, Name: "Lucky charm", Desc: "A synthetic item", Usage: "Hold it", Price: 1234, OneUse: true},
				{ID: 8, Name: "Map", Desc: "Another item", Usage: "Read it", Price: 999999999999},
			}},
			{Name: "Game Factory", Message: "New games every day.", ID: 10, Mugshot: 16, Files: []*File{
				{Channel: Channel{Service: 0x0103, Program: 0x0100, Name: "Test Game", LCI: 0x123, Timeout: 10, Type: TypeFile}, ID: 1, Desc: "A synthetic download",
					Path: pay("game.dat"), Autostart: 2, Dest: 1, AtHome: true, Month: 12, Day: 24, StartH: 10, StartM: 30, EndH: 23, EndM: 59,
					Includes: []*File{{Channel: Channel{Service: 0x0103, Program: 0x0200, Name: "Test Data", LCI: 0x125, Timeout: 10, Type: TypeFile}, ID: 2, Desc: "Included data",
						Path: pay("data.dat"), Autostart: 1, Dest: 1, Streamed: true, Month: 1, Day: 2, StartH: 0, StartM: 0, EndH: 1, EndM: 0}}},
				{Channel: Channel{Service: 0x0103, Program: 0x0300, Name: "Second", LCI: 0x126, Timeout: 10, Type: TypeFile}, ID: 3,
					Path: pay("second.dat"), Autostart: 1, Dest: 2, Month: 6, Day: 1, StartH: 23, StartM: 0, EndH: 23, EndM: 59},
			}},
		},
		Extra: []Channel{{Service: 0x0101, Program: 0x0008, Name: "Time Channel [BS-X]", Timeout: 10}, {Service: 0x0102, Program: 0x0030, Name: "Time Channel [Game]", Timeout: 10}},
		Plaza: plazaElement.Find(saved),
	}
	out := t.TempDir()
	if _, err := Export(b, out); err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.Glob(filepath.Join(dir, "*.bin.golden"))
	got, _ := filepath.Glob(filepath.Join(out, "*.bin"))
	if len(want) == 0 || len(got) != len(want) {
		t.Fatalf("files: got %d, want %d", len(got), len(want))
	}
	for _, w := range want {
		a, _ := os.ReadFile(w)
		name := strings.TrimSuffix(filepath.Base(w), ".golden")
		g, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || !bytes.Equal(a, g) {
			t.Errorf("%s differs from SatellaWave", name)
		}
	}
}
