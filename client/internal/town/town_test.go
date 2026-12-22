package town

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func TestBuildListsOnlyReadyContentPerBuilding(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 0x40000)
	rom[100] = 1
	_ = os.WriteFile(filepath.Join(dir, "x.dat.sfc"), rom, 0o644)
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	sum := sha256.Sum256(rom)
	have := hex.EncodeToString(sum[:])
	mk := func(id, sha string) station.Manifest {
		m := station.Manifest{ID: id, Title: "T " + id, Region: "NTSC-J", Revision: "1", LoadMode: "bsx_rom",
			Files: []station.File{{Role: "rom", Name: id + ".sfc", SHA256: sha, Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		m.Bios = &struct {
			Name string `json:"name"`
		}{"BS-X.bin"}
		return m
	}
	now := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
	ent := func(id, slot, cid string) station.Entry {
		return station.Entry{ID: id, Slot: slot, ContentID: cid, Title: "T " + cid, Start: now.Add(-time.Minute), End: now.Add(time.Hour), Say: "program_start", Host: "stella"}
	}
	d := &station.Data{Now: now, SlotIDs: []string{"a", "b"},
		Station: station.Station{
			Slots:    []station.Slot{{ID: "a", Name: "A very long building name that is too long", BuildingID: 2, Mugshot: 16}, {ID: "b", Name: "B", BuildingID: 1}},
			Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "Now on air: {title}"}}},
		Catalog: map[string]station.Manifest{"ok": mk("ok", have), "missing": mk("missing", "00"+have[2:])},
		Entries: []station.Entry{ent("1", "a", "ok"), ent("2", "b", "missing")}}
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	b, err := Build(d, ix, sys, "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	// The town's characters (Type 1, after the buildings) come and go with the date; only the buildings are counted.
	var buildings []*bsx.Folder
	for _, f := range b.Folders {
		if f.Type == 0 {
			buildings = append(buildings, f)
		}
	}
	if len(buildings) != 2 || len(buildings[0].Files) != 1 || len(buildings[1].Files) != 0 {
		t.Fatalf("buildings: %d (of %d folders)", len(buildings), len(b.Folders))
	}
	if len(bsx.SJIS(b.Folders[0].Name)) > 20 {
		t.Fatal("building name must fit 20 bytes")
	}
	if f := b.Folders[0].Files[0]; f.Desc != " Now on air: T ok" || f.StartH != 10 {
		t.Fatalf("file: %+v", f)
	}
	content, err := Prepare(d, ix, sys, "en")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(content), "BSX0124-0.bin")); err != nil {
		t.Fatal("channel map missing")
	}
}

func TestAStandaloneGameIsNotBSDataAndStaysOutOfTheTown(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 0x40000)
	rom[7] = 3
	_ = os.WriteFile(filepath.Join(dir, "g.sfc"), rom, 0o644)
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	sum := sha256.Sum256(rom)
	sha := hex.EncodeToString(sum[:])
	mk := func(mode string) station.Manifest {
		m := station.Manifest{ID: "g", Title: "G", LoadMode: mode, Files: []station.File{{Role: "rom", Name: "g.sfc", SHA256: sha, Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		return m
	}
	now := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
	for mode, want := range map[string]int{"bsx_rom": 1, "rom": 0} {
		d := &station.Data{Now: now, SlotIDs: []string{"a"}, Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}},
			Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "x"}}},
			Catalog: map[string]station.Manifest{"g": mk(mode)},
			Entries: []station.Entry{{ID: "1", Slot: "a", ContentID: "g", Title: "G", Start: now.Add(-time.Minute), End: now.Add(time.Hour), Say: "program_start"}}}
		ix := scan.NewIndex("")
		ix.Scan([]string{dir})
		b, err := Build(d, ix, sys, "en", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(b.Folders[0].Files); got != want {
			t.Errorf("load_mode %q: %d file(s) in the town, want %d", mode, got, want)
		}
	}
}

func TestExtendedBroadcastListsAMarkerNeverTheGame(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 0x400000) // a 4 MiB translation: must never be offered as a BS download
	rom[9] = 5
	_ = os.WriteFile(filepath.Join(dir, "g.sfc"), rom, 0o644)
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	sum := sha256.Sum256(rom)
	m := station.Manifest{ID: "tr_g", Title: "G (English)", LoadMode: "rom", Files: []station.File{{Role: "rom", Name: "g.sfc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}}
	m.Core.ID = "snes9x"
	now := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
	start := now.Add(-time.Minute)
	d := &station.Data{Now: now, SlotIDs: []string{"a"}, Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}},
		Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "x"}}},
		Catalog: map[string]station.Manifest{"tr_g": m},
		Entries: []station.Entry{{ID: "1", Slot: "a", ContentID: "tr_g", Title: "G (English)", Start: start, End: now.Add(time.Hour), Say: "program_start"}}}
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	path, b, err := PrepareBroadcastWith(d, ix, sys, "en", Options{Extended: true})
	if err != nil {
		t.Fatal(err)
	}
	files := b.Folders[0].Files
	if len(files) != 1 || files[0].Marker == nil || files[0].Path != "" || files[0].Dest != 3 {
		t.Fatalf("want one marker (destination 3, no game path), got %+v", files)
	}
	if mk := files[0].Marker; mk.ContentID != "tr_g" || mk.Token != bsx.MarkerToken("tr_g", start.Unix()) {
		t.Fatalf("marker %+v", mk)
	}
	// What is broadcast is the marker program, not the game.
	var data []byte
	for i := 0; ; i++ {
		part, err := os.ReadFile(filepath.Join(filepath.Dir(path), fmt.Sprintf("BSX%04X-%d.bin", files[0].LCI, i)))
		if err != nil {
			break
		}
		data = append(data, part[10:]...)
	}
	if len(data) != 0x80000 || !bytes.Equal(data[0x100:0x110], bsx.MarkerSignature(b.ExportID, files[0].Marker.Token)) {
		t.Fatalf("broadcast file: %d bytes, signature % x", len(data), data[0x100:0x110])
	}
	if !HasMarkers(b) {
		t.Fatal("HasMarkers")
	}

	// The selection bridge: only a marker of this revision and of a token on offer selects anything.
	wram := make([]byte, 0x20000)
	if _, ran := Selection(b, wram); ran {
		t.Fatal("no marker has run yet")
	}
	copy(wram[bsx.MarkerWRAM:], bsx.MarkerSignature(b.ExportID, files[0].Marker.Token))
	if id, ran := Selection(b, wram); !ran || id != "tr_g" {
		t.Fatalf("valid marker: %q %v", id, ran)
	}
	copy(wram[bsx.MarkerWRAM:], bsx.MarkerSignature(b.ExportID-1, files[0].Marker.Token))
	if id, ran := Selection(b, wram); !ran || id != "" {
		t.Fatalf("marker of the previous revision must be stale: %q %v", id, ran)
	}
	copy(wram[bsx.MarkerWRAM:], bsx.MarkerSignature(b.ExportID, bsx.MarkerToken("tr_g", start.Unix()-3600)))
	if id, ran := Selection(b, wram); !ran || id != "" {
		t.Fatalf("marker of another airing must be stale: %q %v", id, ran)
	}

	// Without the bridge (stock core) the game stays out of the town, as before.
	b, err = Build(d, ix, sys, "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Folders[0].Files) != 0 || HasMarkers(b) {
		t.Fatal("no markers without Options.Extended")
	}
}

func TestOnlyNonSoundLinkContentIsOfferedFromHome(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 0x40000)
	rom[9] = 5
	_ = os.WriteFile(filepath.Join(dir, "g.sfc"), rom, 0o644)
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	sum := sha256.Sum256(rom)
	sha := hex.EncodeToString(sum[:])
	mk := func(desc string) station.Manifest {
		m := station.Manifest{ID: "g", Title: "G", Description: desc, LoadMode: "bsx_rom", Files: []station.File{{Role: "rom", Name: "g.sfc", SHA256: sha, Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		return m
	}
	now := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
	for desc, want := range map[string]bool{"Satellaview broadcast content.": true, "Originally accompanied by SoundLink audio": false} {
		d := &station.Data{Now: now, SlotIDs: []string{"a"}, Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}},
			Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "x"}}},
			Catalog: map[string]station.Manifest{"g": mk(desc)},
			Entries: []station.Entry{{ID: "1", Slot: "a", ContentID: "g", Title: "G", Start: now.Add(-time.Minute), End: now.Add(time.Hour), Say: "program_start"}}}
		ix := scan.NewIndex("")
		ix.Scan([]string{dir})
		b, err := Build(d, ix, sys, "en", time.UTC)
		if err != nil || len(b.Folders[0].Files) != 1 {
			t.Fatalf("%v %d", err, len(b.Folders))
		}
		if got := b.Folders[0].Files[0].AtHome; got != want {
			t.Errorf("%q: AtHome=%v want %v", desc, got, want)
		}
	}
}

func TestOnlyWhatIsOnAirNowIsOfferedToTheBSX(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	mkrom := func(tag byte) []byte {
		b := make([]byte, 0x40000)
		b[11] = tag
		return b
	}
	cat := map[string]station.Manifest{}
	for i, id := range []string{"now", "later", "earlier"} {
		rom := mkrom(byte(i + 1))
		_ = os.WriteFile(filepath.Join(dir, id+".sfc"), rom, 0o644)
		sum := sha256.Sum256(rom)
		m := station.Manifest{ID: id, Title: id, LoadMode: "bsx_rom", Files: []station.File{{Role: "rom", Name: id + ".sfc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		cat[id] = m
	}
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	now := time.Date(2026, 12, 20, 20, 30, 0, 0, time.UTC)
	ent := func(id string, from, to time.Duration) station.Entry {
		return station.Entry{ID: id, Slot: "a", ContentID: id, Title: id, Start: now.Add(from), End: now.Add(to), Say: "program_start"}
	}
	d := &station.Data{Now: now, SlotIDs: []string{"a"}, Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}},
		Dialogue: map[string]map[string]string{"welcome": {"en": "W"}, "program_start": {"en": "x"}}},
		Catalog: cat,
		Entries: []station.Entry{ent("earlier", -time.Hour, -40*time.Minute), ent("now", -5*time.Minute, 15*time.Minute), ent("later", 150*time.Minute, 170*time.Minute)}}
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	b, err := Build(d, ix, sys, "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range b.Folders[0].Files {
		got = append(got, f.Name)
	}
	if len(got) != 1 || got[0] != "now" {
		t.Fatalf("the BS-X was offered %v; only what is on air may be (a programme two hours ahead was received and played)", got)
	}
}

func TestEventPlazaOnlyAdvertisedWithReadyBroadcast(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 0x40000)
	rom[13] = 7
	if err := os.WriteFile(filepath.Join(dir, "event.sfc"), rom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(rom)
	m := station.Manifest{ID: "event", Title: "Event", LoadMode: "bsx_rom", Files: []station.File{{Role: "rom", Name: "event.sfc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}}
	m.Core.ID = "snes9x"
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	d := &station.Data{Now: now, SlotIDs: []string{"event_plaza"}, Station: station.Station{Slots: []station.Slot{{ID: "event_plaza", Name: "Event Plaza", BuildingID: 15}}},
		Catalog: map[string]station.Manifest{"event": m},
		Entries: []station.Entry{{ID: "1", Slot: "event_plaza", ContentID: "event", Title: "Event", Start: now, End: now.Add(time.Hour)}}}
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	for _, tc := range []struct {
		name string
		at   time.Time
		want bool
	}{
		{"before", now.Add(-time.Minute), false},
		{"during", now, true},
		{"after", now.Add(time.Hour), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d.Now = tc.at
			b, err := Build(d, ix, sys, "en", time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range b.Folders {
				if f.Type == 0 && f.ID == 15 {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("Event Plaza present=%v, want %v", found, tc.want)
			}
		})
	}
}

func TestNativeBroadcastAcrossBuildings(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	d := &station.Data{Now: now, Catalog: map[string]station.Manifest{}}
	for i, id := range []int{2, 1, 10, 7, 12, 15} {
		name := fmt.Sprintf("slot%d", id)
		rom := make([]byte, 0x40000)
		rom[100] = byte(i + 1)
		if err := os.WriteFile(filepath.Join(dir, name+".sfc"), rom, 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(rom)
		m := station.Manifest{ID: name, Title: name, LoadMode: "bsx_rom", Files: []station.File{{Role: "rom", Name: name + ".sfc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}}
		m.Core.ID = "snes9x"
		d.Catalog[name] = m
		d.SlotIDs = append(d.SlotIDs, name)
		d.Station.Slots = append(d.Station.Slots, station.Slot{ID: name, Name: name, BuildingID: id})
		d.Entries = append(d.Entries, station.Entry{ID: name, Slot: name, ContentID: name, Title: name, Start: now, End: now.Add(time.Hour)})
	}
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	b, err := Build(d, ix, sys, "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[byte]bool{}
	for _, folder := range b.Folders {
		if folder.Type != 0 {
			continue
		}
		if len(folder.Files) != 1 || folder.Files[0].Name != fmt.Sprintf("slot%d", folder.ID) {
			t.Fatalf("incorrect native content in building %d", folder.ID)
		}
		if ids[folder.Files[0].ID] {
			t.Fatal("duplicate file ID")
		}
		if folder.Files[0].Program == 0 {
			// Real BS-X BIOS (Snes9x): a file with program number 0 is never listed in Receive Program.
			t.Fatalf("building %d: file has the unlisted program number 0", folder.ID)
		}
		ids[folder.Files[0].ID] = true
	}
	if len(ids) != 6 {
		t.Fatalf("expected six buildings with distinct files, got %d", len(ids))
	}
	if _, err := bsx.Export(b, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareAdvancesDirectoryRevision(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	sys := t.TempDir()
	if err := os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644); err != nil {
		t.Fatal(err)
	}
	d := &station.Data{Now: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC), SlotIDs: []string{"a"}, Station: station.Station{Slots: []station.Slot{{ID: "a", Name: "A", BuildingID: 2}}}}
	for _, want := range []byte{1, 2, 3} {
		path, b, err := PrepareBroadcast(d, scan.NewIndex(""), sys, "en")
		if err != nil {
			t.Fatal(err)
		}
		if b.ExportID != want {
			t.Fatalf("revision = %d, want %d", b.ExportID, want)
		}
		for _, tc := range []struct {
			lci    uint16
			offset int
		}{
			{b.Dir.LCI, 10},
			{b.Town.LCI, 11},
			{b.Town.LCI, 12},
		} {
			raw, err := os.ReadFile(filepath.Join(filepath.Dir(path), fmt.Sprintf("BSX%04X-0.bin", tc.lci)))
			if err != nil {
				t.Fatal(err)
			}
			if len(raw) <= tc.offset || raw[tc.offset] != want {
				t.Fatalf("LCI %04X offset %d: revision mismatch", tc.lci, tc.offset)
			}
		}
	}
}

func TestResidentsSpeakTheStationLinesAndUnknownIDsRaiseNoFlag(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC) // even 2-hour block: line index = now/7200 % n
	d := &station.Data{Now: now, Variant: "jp", SlotIDs: []string{"main"},
		Station: station.Station{Slots: []station.Slot{{ID: "main", Name: "Main", BuildingID: 2}},
			Dialogue: map[string]map[string]string{"welcome": {"en": "W"},
				"npc_40_1": {"en": "cat one", "ja": "ねこ一"}, "npc_40_2": {"en": "cat two", "ja": "ねこ二"}}},
		Town: []station.TownState{{Start: "2026-12-21T12:00:00Z", End: "2026-12-21T14:00:00Z", NPCs: []int{40, 44, 33, 56}}}}
	b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if !b.TownNPC[40] || !b.TownNPC[33] || b.TownNPC[44] {
		t.Fatalf("flags 40/33/44 = %v/%v/%v, want true/true/false (44 is a script trigger)", b.TownNPC[40], b.TownNPC[33], b.TownNPC[44])
	}
	if !b.TownNPC[56] { // Mr. Money is an event person: flag raised, no folder (checked below: only 40 and 33)
		t.Fatal("event flag 56 (Mr. Money) not raised")
	}
	msgs := map[byte]string{}
	for _, f := range b.Folders {
		if f.Type == 1 {
			msgs[f.ID] = f.Message
		}
	}
	want := []string{"ねこ一", "ねこ二"}[int(now.Unix()/7200)%2]
	if msgs[40] != "\u3000"+want || msgs[33] != "\u3000こんにちは！" || len(msgs) != 2 {
		t.Fatalf("resident folders %q, want 40=%q, 33 fallback, no 44", msgs, want)
	}
}

func TestPlazaExportedOnlyWhileItsEventIsOnAir(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	art, err := os.ReadFile(filepath.Join("..", "bsx", "testdata", "plaza", "plaza.xml"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	d := &station.Data{SlotIDs: []string{"main", "event_plaza"}, Catalog: map[string]station.Manifest{},
		Station: station.Station{Slots: []station.Slot{{ID: "main", Name: "Main", BuildingID: 2}, {ID: "event_plaza", Name: "Event Plaza", BuildingID: 15}}},
		Plazas:  []station.Plaza{{ID: "fest", Start: now, End: now.Add(4 * time.Hour), XML: art}}}
	for _, tc := range []struct {
		at   time.Time
		want bool
	}{{now.Add(-time.Minute), false}, {now, true}, {now.Add(4 * time.Hour), false}} {
		d.Now = tc.at
		b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		plazaFolder := false
		for _, f := range b.Folders {
			plazaFolder = plazaFolder || (f.Type == 0 && f.ID == 15)
		}
		if (b.Plaza != nil) != tc.want || plazaFolder != tc.want {
			t.Fatalf("at %s: plaza=%v folder=%v, want %v", tc.at, b.Plaza != nil, plazaFolder, tc.want)
		}
		out := t.TempDir()
		if _, err := bsx.Export(b, out); err != nil {
			t.Fatal(err)
		}
		dir, _ := os.ReadFile(filepath.Join(out, fmt.Sprintf("BSX%04X-0.bin", b.Dir.LCI)))
		if bytes.Contains(dir, []byte("reStella Fest")) != tc.want {
			t.Fatalf("at %s: directory carries the plaza=%v", tc.at, !tc.want)
		}
	}
}

func TestEndClockKeepsCrossMidnightEnd(t *testing.T) {
	cet := time.FixedZone("CET", 3600)
	day := time.Date(2026, 12, 22, 23, 30, 0, 0, cet)
	for _, tc := range []struct {
		dur          time.Duration
		wantH, wantM int
	}{{30 * time.Minute, 0, 0}, {time.Hour, 0, 30}, {29 * time.Minute, 23, 59}, {20 * time.Hour, 19, 30}, {24 * time.Hour, 23, 59}} {
		h, m := EndClock(day, day.Add(tc.dur))
		if h != tc.wantH || m != tc.wantM {
			t.Fatalf("%s: got %02d:%02d, want %02d:%02d", tc.dur, h, m, tc.wantH, tc.wantM)
		}
	}
}
