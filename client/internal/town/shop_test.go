package town

import (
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

// shopData is shared with launcher/tests/test_shops.py: both exporters must write the same directory bytes.
func shopData(now time.Time) *station.Data {
	dl := map[string]map[string]string{"welcome": {"en": "W"}}
	for _, k := range []string{"b8", "b6", "b20", "p1"} {
		dl["shop_"+k+"_greeting"] = map[string]string{"en": "Hello from " + k}
		dl["shop_"+k+"_item"] = map[string]string{"en": "Souvenir " + k}
		dl["shop_"+k+"_desc"] = map[string]string{"en": "Desc " + k}
		dl["shop_"+k+"_usage"] = map[string]string{"en": "Usage " + k}
	}
	return &station.Data{Now: now, SlotIDs: []string{"main"},
		Station: station.Station{Slots: []station.Slot{{ID: "main", Name: "Main", BuildingID: 2, Mugshot: 16}}, Dialogue: dl},
		Town:    []station.TownState{{Start: now.Add(-time.Hour).Format(time.RFC3339), End: now.Add(time.Hour).Format(time.RFC3339), NPCs: []int{6, 11, 17, 27, 35}}}}
}

// ShopDirectorySHA is the SHA-256 of BSX0122-0.bin for shopData at 2026-12-22 05:00 UTC (14:00 JST), checked by the
// Python test too.
const ShopDirectorySHA = "f19e25da8dd426d7345096061068eedd4a287b5b0b19f919c9b882e6a26df30e"

func TestShopsOpenInTheirWindowsWithOneSouvenir(t *testing.T) {
	now := time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC) // 14:00 JST: Convenience, Beach, Dr. Hiroshi open; Sewerage closed
	b, err := Build(shopData(now), scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	got := map[[2]byte]*bsx.Folder{}
	for _, f := range b.Folders {
		if f.Purpose == 1 {
			got[[2]byte{f.Type, f.ID}] = f
		}
	}
	for _, k := range [][2]byte{{0, 8}, {0, 6}, {1, 1}} {
		f := got[k]
		if f == nil || len(f.Items) != 1 || len(f.Files) != 0 || f.Items[0].Price != SouvenirPrice {
			t.Fatalf("shop %v: %+v", k, f)
		}
	}
	if got[[2]byte{0, 20}] != nil || len(got) != 3 {
		t.Fatalf("Sewerage must be closed at 14:00 JST: %d shops", len(got))
	}
	// Dr. Hiroshi's flag replaces the last resident (five flags at most), and he gets no plain dialogue folder.
	if !b.TownNPC[1] || b.TownNPC[35] || !b.TownNPC[6] {
		t.Fatalf("flags 1/35/6 = %v/%v/%v", b.TownNPC[1], b.TownNPC[35], b.TownNPC[6])
	}
	for _, f := range b.Folders {
		if f.Type == 1 && (f.ID == 35 || (f.ID == 1 && f.Purpose != 1)) {
			t.Fatalf("unexpected person folder %d purpose %d", f.ID, f.Purpose)
		}
	}
	// Night: only the Sewerage.
	n := 0
	night, _ := Build(shopData(time.Date(2026, 12, 22, 16, 0, 0, 0, time.UTC)), scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	for _, f := range night.Folders {
		if f.Purpose == 1 {
			n++
			if f.ID != 20 {
				t.Fatalf("shop %d open at 01:00 JST", f.ID)
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d shops at 01:00 JST, want the Sewerage", n)
	}
	b.ExportID = 1
	out := t.TempDir()
	if _, err := bsx.Export(b, out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(out, fmt.Sprintf("BSX%04X-0.bin", b.Dir.LCI)))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if h := hex.EncodeToString(sum[:]); h != ShopDirectorySHA {
		t.Fatalf("directory sha %s, want %s (keep launcher/tests/test_shops.py in step)", h, ShopDirectorySHA)
	}
}
