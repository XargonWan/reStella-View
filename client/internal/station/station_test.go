package station

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func write(t *testing.T, dir, rel, body string) {
	p := filepath.Join(dir, filepath.FromSlash(rel))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	dir := t.TempDir()
	write(t, dir, "catalog.json", `{"items":[{"id":"a","title":"Alpha","category":"x"},{"id":"b","title":"Beta","category":"x"}]}`)
	write(t, dir, "station.json", `{"name":"s","characters":[{"id":"stella","name":"Stella"}],"slots":[{"id":"one","name":"One"},{"id":"two","name":"Two"}],
	 "dialogue":{"program_start":{"en":"Now: {title}!","it":"Ora: {title}!"},"series_part":{"en":"Part {part} of {parts}: {title}"}}}`)
	write(t, dir, "schedules/2026-W51.json", `{"start":"2026-12-14T00:00:00Z","entries":[
	 {"id":"1","start":"2026-12-19T10:00:00Z","end":"2026-12-19T10:20:00Z","slot":"one","content_id":"a","title":"Alpha","say":"program_start","host":"stella"},
	 {"id":"2","start":"2026-12-19T10:00:00Z","end":"2026-12-19T10:10:00Z","slot":"two","content_id":"b","title":"Beta","say":"series_part","host":"stella","series":{"id":"s","part":2,"parts":4}},
	 {"id":"3","start":"2026-12-19T10:20:00Z","end":"2026-12-19T10:40:00Z","slot":"one","content_id":"b","title":"Beta","say":"program_start","host":"stella"}]}`)
	write(t, dir, "schedules/fallback.json", `{"start":"2001-01-01T00:00:00Z","entries":[{"id":"f","start":"2001-01-01T00:00:00Z","end":"2001-01-08T00:00:00Z","slot":"one","content_id":"a","title":"Loop","source":"auto"}]}`)
	return dir
}

func TestParallelSlotsCurrentAndUpcoming(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	d, err := Load(fixture(t), time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC), true)
	if err != nil {
		t.Fatal(err)
	}
	if c := d.Current("one", d.Now); c == nil || c.Title != "Alpha" {
		t.Fatalf("slot one: %+v", c)
	}
	if c := d.Current("two", d.Now); c == nil || c.Title != "Beta" {
		t.Fatalf("slot two: %+v", c)
	}
	u := d.Upcoming(d.Now, 5, "")
	if len(u) != 1 || u[0].ID != "3" {
		t.Fatalf("upcoming: %+v", u)
	}
}

func TestDialogueTemplatesAndFallbackLanguage(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	d, _ := Load(fixture(t), time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC), true)
	e := d.Current("two", d.Now)
	if sp, txt := d.Line(e, "en"); sp != "stella" || txt != "Part 2 of 4: Beta" {
		t.Fatalf("%q %q", sp, txt)
	}
	e1 := d.Current("one", d.Now)
	if _, txt := d.Line(e1, "it"); txt != "Ora: Alpha!" {
		t.Fatalf("%q", txt)
	}
	if _, txt := d.Line(e1, "ja"); txt != "Now: Alpha!" { // missing language falls back to English
		t.Fatalf("%q", txt)
	}
	if d.CharacterName("stella") != "Stella" {
		t.Fatal("character name")
	}
}

func TestFallbackLoopAndOfflineCache(t *testing.T) {
	data := t.TempDir()
	t.Setenv("RESTELLA_DATA_DIR", data)
	dir := fixture(t)
	now := time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC) // no weekly file exists for this week
	d, err := Load(dir, now, true)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Fallback || d.Current("one", now) == nil {
		t.Fatalf("expected the fallback loop to cover now: %+v", d.Entries)
	}
	// network gone: cached copies are used
	os.RemoveAll(dir)
	d2, err := Load(dir, now, true)
	if err != nil || !d2.Offline {
		t.Fatalf("offline cache: %v offline=%v", err, d2 != nil && d2.Offline)
	}
}

func TestRefusesPlainHTTPRemote(t *testing.T) {
	if _, err := fetch("http://example.com/api", "catalog.json"); err == nil {
		t.Fatal("plain HTTP to a remote host must be refused")
	}
}

func TestSoundLinkIsRecognisedFromTheDescriptionOrTheROMName(t *testing.T) {
	for _, c := range []struct {
		m    Manifest
		want bool
	}{
		{Manifest{Description: "Satellaview broadcast content. Originally accompanied by SoundLink audio."}, true},
		{Manifest{Files: []File{{Name: "Game (Japan) (BS SoundLink).sfc"}}}, true},
		{Manifest{Description: "Satellaview broadcast content.", Files: []File{{Name: "Dr. Mario (Japan) (BS).sfc"}}}, false},
		{Manifest{}, false},
	} {
		if got := c.m.SoundLink(); got != c.want {
			t.Errorf("%+v: %v", c.m, got)
		}
	}
}

// Reloading from the cache because the caller chose not to use the network (a settings change) is not "offline".
func TestAReloadFromTheCacheByChoiceIsNotOffline(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := fixture(t)
	now := time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC)
	if _, err := Load(dir, now, true); err != nil {
		t.Fatal(err)
	}
	d, err := Load(dir, now, false)
	if err != nil {
		t.Fatal(err)
	}
	if d.Offline {
		t.Fatal("no fetch was attempted, so nothing failed: the app must not say it is offline")
	}
}

// With the network down the first file is retried and the rest fall straight to the cache: five files must not each
// wait through their own retries (it took minutes to show the cached schedule).
func TestADeadNetworkIsTriedOnceNotOncePerFile(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir := fixture(t)
	now := time.Date(2027, 3, 3, 12, 0, 0, 0, time.UTC)
	if _, err := Load(dir, now, true); err != nil { // fills the cache
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "down", 503)
	}))
	defer srv.Close()
	d, err := Load(srv.URL, now, true)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Offline {
		t.Fatal("the cache was used because the fetch failed: that is offline")
	}
	if n := hits.Load(); n > 3 {
		t.Fatalf("%d requests: the first file is retried, the others must not be", n)
	}
}
