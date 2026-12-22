package station

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"time"
)

func TestPlazaFetchedByHashAndShownOnlyInItsWindow(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := fixture(t)
	art := `<eventplaza name="Fest"></eventplaza>`
	sum := sha256.Sum256([]byte(art))
	good := hex.EncodeToString(sum[:])
	write(t, dir, "plaza/fest.xml", art)
	write(t, dir, "plaza/bad.xml", art+" ")
	write(t, dir, "plaza/index.json", `{"protocol_version":1,"plazas":[
	 {"id":"fest","event_id":"e","title":"E","start":"2026-12-19T10:00:00Z","end":"2026-12-19T12:00:00Z","sha256":"`+good+`","url":"plaza/fest.xml","reconstructed":true},
	 {"id":"bad","event_id":"f","title":"F","start":"2026-12-19T12:00:00Z","end":"2026-12-19T14:00:00Z","sha256":"`+good+`","url":"plaza/bad.xml","reconstructed":true},
	 {"id":"evil","event_id":"g","title":"G","start":"2026-12-19T10:00:00Z","end":"2026-12-19T14:00:00Z","sha256":"`+good+`","url":"../catalog.json","reconstructed":true}]}`)
	now := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	d, err := Load(dir, now, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{now, ""}, // before the window
		{now.Add(time.Hour), "fest"},
		{now.Add(3 * time.Hour), ""}, // the hash of bad.xml does not match: never shown
		{now.Add(6 * time.Hour), ""}, // after every window
	} {
		got := ""
		if p := d.PlazaOnAir(tc.at); p != nil {
			got = p.ID
			if string(p.XML) != art {
				t.Fatalf("plaza bytes %q", p.XML)
			}
		}
		if got != tc.want {
			t.Errorf("at %s: plaza %q, want %q", tc.at.Format(time.Kitchen), got, tc.want)
		}
	}
	// offline: the verified copy comes from the cache
	os.RemoveAll(dir)
	d2, err := Load(dir, now, true)
	if err != nil || d2.PlazaOnAir(now.Add(time.Hour)) == nil {
		t.Fatalf("cached plaza missing: %v", err)
	}
}

func TestEndedPlazaWindowKeptWhileItsAfterRunLineShows(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := fixture(t)
	art := `<eventplaza name="Tent"></eventplaza>`
	sum := sha256.Sum256([]byte(art))
	good := hex.EncodeToString(sum[:])
	write(t, dir, "plaza/tent.xml", art)
	write(t, dir, "plaza/index.json", `{"protocol_version":1,"plazas":[
	 {"id":"tent","event_id":"t1","title":"T","start":"2026-12-19T10:00:00Z","end":"2026-12-19T11:00:00Z","sha256":"`+good+`","url":"plaza/tent.xml","reconstructed":true,
	  "run_start":"2026-12-19T10:00:00Z","run_end":"2026-12-19T11:00:00Z","after":{"en":"Thanks!"}},
	 {"id":"tent","event_id":"t0","title":"T","start":"2026-12-18T10:00:00Z","end":"2026-12-18T11:00:00Z","sha256":"`+good+`","url":"plaza/tent.xml","reconstructed":true}]}`)
	for _, tc := range []struct {
		at   time.Time
		want int
	}{{time.Date(2026, 12, 20, 10, 59, 0, 0, time.UTC), 1}, {time.Date(2026, 12, 20, 11, 0, 0, 0, time.UTC), 0}} {
		d, err := Load(dir, tc.at, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Plazas) != tc.want || (tc.want == 1 && (d.Plazas[0].After["en"] != "Thanks!" || d.Plazas[0].RunEnd.IsZero())) {
			t.Errorf("at %s: plazas %+v, want %d", tc.at, d.Plazas, tc.want)
		}
	}
}
