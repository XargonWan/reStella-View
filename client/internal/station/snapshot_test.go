package station

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// deployFixture is a station with variants whose index lists the current week.
func deployFixture(t *testing.T) string {
	dir := t.TempDir()
	write(t, dir, "catalog.json", `{"items":[{"id":"a","title":"Alpha"},{"id":"b","title":"Beta"}]}`)
	write(t, dir, "station.json", `{"name":"s","slots":[{"id":"one","name":"One"},{"id":"two","name":"Two"}]}`)
	write(t, dir, "schedules/index.json", `{"default":"world","variants":{"world":{"weeks":["2026-W51"]}}}`)
	write(t, dir, "schedules/world/2026-W51.json", `{"entries":[
	 {"id":"1","start":"2026-12-19T10:00:00Z","end":"2026-12-19T11:00:00Z","slot":"one","content_id":"a","title":"Alpha"},
	 {"id":"2","start":"2026-12-19T10:00:00Z","end":"2026-12-19T11:00:00Z","slot":"two","content_id":"b","title":"Beta"}]}`)
	write(t, dir, "schedules/world/fallback.json", `{"start":"2001-01-01T00:00:00Z","entries":[]}`)
	return dir
}

// serve answers from dir, except the paths in missing (404) and overrides (another body: a newer generation).
func serve(dir string, missing map[string]bool, overrides map[string]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := r.URL.Path[1:]
		if missing[rel] {
			http.NotFound(w, r)
			return
		}
		if b, ok := overrides[rel]; ok {
			_, _ = w.Write([]byte(b))
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, filepath.FromSlash(rel)))
	}))
}

var deployNow = time.Date(2026, 12, 19, 10, 30, 0, 0, time.UTC)

func onAirNow(d *Data) int {
	n := 0
	for _, s := range d.SlotIDs {
		if e := d.Current(s, d.Now); e != nil {
			if _, ok := d.Catalog[e.ContentID]; ok {
				n++
			}
		}
	}
	return n
}

// Mid-deploy: the new index lists a week that 404s and the new catalog is served. The load must come from the last
// good snapshot, whole, and the cache must not take the new catalog.
func TestAHalfDeployedStationLoadsTheLastGoodSnapshot(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := deployFixture(t)
	good := serve(dir, nil, nil)
	if d, err := LoadWith(good.URL, deployNow, true, Options{Setting: "world"}); err != nil || d.Offline || onAirNow(d) != 2 {
		t.Fatalf("priming: %v %+v", err, d)
	}
	good.Close()
	newCat := `{"items":[{"id":"c","title":"Gamma"}]}`
	mid := serve(dir, map[string]bool{"schedules/world/2026-W51.json": true}, map[string]string{"catalog.json": newCat})
	defer mid.Close()
	d, err := LoadWith(mid.URL, deployNow, true, Options{Setting: "world"})
	if err != nil {
		t.Fatal(err)
	}
	if !d.Offline || d.Fallback || onAirNow(d) != 2 {
		t.Fatalf("want the previous snapshot (2 on air, offline): offline=%v fallback=%v on air=%d", d.Offline, d.Fallback, onAirNow(d))
	}
	b, _ := os.ReadFile(filepath.Join(cacheDir(), "catalog.json"))
	if string(b) == newCat {
		t.Fatal("a half-deployed catalog replaced the cached one")
	}
}

// A catalog from one generation and a schedule from another (programmes on air unknown to the catalog) is not a
// good snapshot either.
func TestACatalogThatDoesNotKnowTheProgrammesOnAirIsRejected(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := deployFixture(t)
	good := serve(dir, nil, nil)
	if _, err := LoadWith(good.URL, deployNow, true, Options{Setting: "world"}); err != nil {
		t.Fatal(err)
	}
	good.Close()
	mid := serve(dir, nil, map[string]string{"catalog.json": `{"items":[{"id":"a","title":"Alpha"}]}`})
	defer mid.Close()
	d, err := LoadWith(mid.URL, deployNow, true, Options{Setting: "world"})
	if err != nil || !d.Offline || onAirNow(d) != 2 {
		t.Fatalf("%v offline=%v on air=%d", err, d != nil && d.Offline, onAirNow(d))
	}
}

// Without any snapshot a partial set is still shown (better than nothing), marked offline, and not cached.
func TestAPartialSetWithNoSnapshotIsShownOfflineAndNotCached(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := deployFixture(t)
	mid := serve(dir, map[string]bool{"schedules/world/2026-W51.json": true}, nil)
	defer mid.Close()
	d, err := LoadWith(mid.URL, deployNow, true, Options{Setting: "world"})
	if err != nil || !d.Offline {
		t.Fatalf("%v %+v", err, d)
	}
	if _, err := os.Stat(filepath.Join(cacheDir(), "catalog.json")); err == nil {
		t.Fatal("an incomplete set was written to the cache")
	}
}

// A week the index does not list yet (next week, not published) is not a failure: the set is committed.
func TestAWeekNotYetPublishedIsNotAFailure(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	srv := serve(deployFixture(t), nil, nil)
	defer srv.Close()
	d, err := LoadWith(srv.URL, deployNow, true, Options{Setting: "world"})
	if err != nil || d.Offline {
		t.Fatalf("%v offline=%v", err, d != nil && d.Offline)
	}
	if _, err := os.Stat(filepath.Join(cacheDir(), "schedules", "world", "2026-W51.json")); err != nil {
		t.Fatal("a complete set must be cached")
	}
}
