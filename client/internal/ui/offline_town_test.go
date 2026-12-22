package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

func waitIdle(t *testing.T, g *Game) {
	for i := 0; i < 600; i++ {
		g.mu.Lock()
		busy := g.busy
		g.mu.Unlock()
		if busy == "" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("refresh never finished")
}

// Reset while a Pages deploy is half done (new catalog served, the week 404s) or the network is gone: the town is
// built again from the last good state, never empty, and the app says offline.
func TestAResetWhileOfflineRebuildsTheTownFromTheLastGoodState(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	api, roms, sys := t.TempDir(), t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), make([]byte, 1024), 0o644)
	now := time.Now().UTC()
	week := func(t time.Time) string { y, w := t.ISOWeek(); return fmt.Sprintf("%d-W%02d", y, w) }
	ts := func(t time.Time) string { return t.Format("2006-01-02T15:04:05Z") }
	var items, entries string
	for i, id := range []string{"first", "second"} {
		rom := make([]byte, 0x40000)
		rom[11] = byte(i + 1)
		_ = os.WriteFile(filepath.Join(roms, id+".sfc"), rom, 0o644)
		sum := sha256.Sum256(rom)
		if i > 0 {
			items, entries = items+",", entries+","
		}
		items += fmt.Sprintf(`{"id":%q,"title":%q,"load_mode":"bsx_rom","core":{"id":"snes9x"},"files":[{"role":"rom","name":"%s.sfc","sha256":%q,"source":"user_provided"}]}`, id, id, id, hex.EncodeToString(sum[:]))
		entries += fmt.Sprintf(`{"id":%q,"start":%q,"end":%q,"slot":"s%d","content_id":%q,"title":%q,"say":"program_start"}`, id, ts(now.Add(-time.Hour)), ts(now.Add(time.Hour)), i, id, id)
	}
	put := func(rel, body string) {
		p := filepath.Join(api, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(body), 0o644)
	}
	put("catalog.json", `{"items":[`+items+`]}`)
	put("station.json", `{"slots":[{"id":"s0","name":"A","building_id":2},{"id":"s1","name":"B","building_id":3}],"dialogue":{"welcome":{"en":"W"},"program_start":{"en":"x"}}}`)
	put("schedules/index.json", `{"default":"world","variants":{"world":{"weeks":[`+fmt.Sprintf("%q,%q", week(now), week(now.AddDate(0, 0, 7)))+`]}}}`)
	put("schedules/world/"+week(now)+".json", `{"entries":[`+entries+`]}`)
	put("schedules/world/"+week(now.AddDate(0, 0, 7))+".json", `{"entries":[]}`)
	put("schedules/world/fallback.json", `{"start":"2001-01-01T00:00:00Z","entries":[]}`)

	mode := "ok"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := r.URL.Path[1:]
		switch {
		case mode == "down":
			http.Error(w, "down", 503)
		case mode == "deploy" && rel == "catalog.json":
			_, _ = w.Write([]byte(`{"items":[{"id":"new","title":"New"}]}`))
		case mode == "deploy" && filepath.Base(rel) == week(now)+".json":
			http.NotFound(w, r)
		default:
			http.ServeFile(w, r, filepath.Join(api, filepath.FromSlash(rel)))
		}
	}))
	defer srv.Close()

	ix := scan.NewIndex("")
	g := &Game{ix: ix}
	g.cfg.BaseURL, g.cfg.SystemDir, g.cfg.Lang, g.cfg.ScheduleVariant = srv.URL, sys, "en", "world"
	g.cfg.RomDirs = []string{roms}
	files := func() int {
		b, err := town.BuildWith(g.snapshot(), g.ix, sys, "en", time.Local, g.townOptions())
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range b.Folders {
			n += len(f.Files)
		}
		return n
	}
	g.refresh(true)
	waitIdle(t, g)
	if g.data == nil || g.data.Offline || files() != 2 {
		t.Fatalf("priming: data=%v files=%d", g.data != nil, files())
	}
	for _, m := range []string{"deploy", "down"} {
		mode = m
		g.refresh(true)
		waitIdle(t, g)
		if !g.data.Offline {
			t.Fatalf("%s: must say offline", m)
		}
		if n := files(); n != 2 { // what resetCore -> enterTown builds
			t.Fatalf("%s: the town after Reset offers %d programmes, want the 2 of the last good state", m, n)
		}
	}
	// Even with the cache gone (a load that fails outright) the loaded state stays.
	_ = os.RemoveAll(filepath.Join(config.Sub("cache"), "api"))
	g.refresh(true)
	waitIdle(t, g)
	if !g.data.Offline || files() != 2 {
		t.Fatal("a failed load emptied the town")
	}
}
