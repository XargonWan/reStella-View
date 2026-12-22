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

// ShopDirectorySHA is the SHA-256 of BSX0122-0.bin for shopData at 2026-12-22 05:00 UTC (World: every shop open), checked by the
// Python test too.
const ShopDirectorySHA = "2b131afc0b3a702287ab313bad0acdcf828d73b68b81c4aa4b5dbeb397441a1c"

// shopsAt lists the shop folders (type, id) a town built at now offers.
func shopsAt(t *testing.T, now time.Time, variant string) map[[2]byte]*bsx.Folder {
	d := shopData(now)
	d.Variant = variant
	b, err := Build(d, scan.NewIndex(""), t.TempDir(), "en", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	got := map[[2]byte]*bsx.Folder{}
	for _, f := range b.Folders {
		if f.Purpose == 1 {
			got[[2]byte{f.Type, f.ID}] = f
		}
	}
	return got
}

// Japan keeps the JST windows (the Convenience Center around the clock); World players live in every timezone, so
// there every shop, Dr. Hiroshi too, is always open. Mirror: launcher/tests/test_shops.py.
func TestShopWindowsApplyToJapanOnly(t *testing.T) {
	jp := map[int][][2]byte{
		5:  {{0, 8}, {0, 6}, {1, 1}}, // 14:00 JST
		16: {{0, 8}, {0, 20}},        // 01:00 JST
		19: {{0, 8}},                 // 04:00 JST
	}
	for h, want := range jp {
		got := shopsAt(t, time.Date(2026, 12, 22, h, 0, 0, 0, time.UTC), "jp")
		if len(got) != len(want) {
			t.Fatalf("Japan %02d:00 UTC: %d shops, want %v", h, len(got), want)
		}
		for _, k := range want {
			if got[k] == nil {
				t.Fatalf("Japan %02d:00 UTC: shop %v closed", h, k)
			}
		}
	}
	for _, h := range []int{5, 16, 19} {
		if got := shopsAt(t, time.Date(2026, 12, 22, h, 0, 0, 0, time.UTC), "world"); len(got) != 4 {
			t.Fatalf("World %02d:00 UTC: %d shops, want all 4", h, len(got))
		}
	}
}

func TestShopsOpenWithOneSouvenir(t *testing.T) {
	now := time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC) // World: all four shops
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
	for _, k := range [][2]byte{{0, 8}, {0, 6}, {0, 20}, {1, 1}} {
		f := got[k]
		if f == nil || len(f.Items) != 1 || len(f.Files) != 0 || f.Items[0].Price != SouvenirPrice {
			t.Fatalf("shop %v: %+v", k, f)
		}
	}
	if got[[2]byte{0, 20}] == nil || len(got) != 4 {
		t.Fatalf("World must open every shop: %d shops", len(got))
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
