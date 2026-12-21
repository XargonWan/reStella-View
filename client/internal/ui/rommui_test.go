package ui

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func TestFetchFromRommKeepsOnlyTheVerifiedDumpAndTheIndexSeesIt(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	good := bytes.Repeat([]byte{0x5a, 0x01, 0x77}, 1500)
	bad := bytes.Repeat([]byte{0x11, 0x22}, 2000)
	h := sha256.Sum256(good)
	want := hex.EncodeToString(h[:])
	var z bytes.Buffer
	zw := zip.NewWriter(&z)
	w, _ := zw.Create("Show (Japan) (BS).sfc")
	_, _ = w.Write(good)
	_ = zw.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer rmm_tok" {
			http.Error(rw, "no", 401)
			return
		}
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/roms/by-hash"):
			_ = json.NewEncoder(rw).Encode(map[string]any{"id": 0})
		case r.URL.Path == "/api/roms":
			_ = json.NewEncoder(rw).Encode(map[string]any{"items": []map[string]any{{"id": 1, "fs_name": "Show (hack).sfc"}, {"id": 2, "fs_name": "Show.zip"}}})
		case r.URL.Path == "/api/roms/1/content/Show%20%28hack%29.sfc" || strings.HasPrefix(r.URL.Path, "/api/roms/1/content/"):
			_, _ = rw.Write(bad)
		case strings.HasPrefix(r.URL.Path, "/api/roms/2/content/"):
			_, _ = rw.Write(z.Bytes())
		default:
			http.NotFound(rw, r)
		}
	}))
	defer srv.Close()

	g := &Game{ix: scan.NewIndex(filepath.Join(t.TempDir(), "idx.json")), cfg: config.Config{RommURL: srv.URL, RommToken: "rmm_tok"}}
	g.data = &station.Data{
		Now:     time.Now().UTC(),
		Catalog: map[string]station.Manifest{"show": {ID: "show", Title: "Show", Files: []station.File{{Name: "Show.sfc", SHA256: want, Source: "user_provided"}}}},
		Entries: []station.Entry{{ID: "e", ContentID: "show", Start: time.Now().Add(-time.Minute), End: time.Now().Add(time.Hour)}},
		SlotIDs: []string{"main"},
	}
	g.data.Station.Bios = nil
	files, _ := g.wanted(g.snapshot())
	if len(files) != 1 {
		t.Fatalf("one ROM is missing, got %d", len(files))
	}
	g.fetchFromRomm()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		g.mu.Lock()
		busy := g.busy
		g.mu.Unlock()
		if busy == "" && g.ix.Count() > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, ok := g.ix.Lookup(want); !ok {
		t.Fatalf("the verified ROM must be in the index (message: %q)", g.message)
	}
	files, _ = g.wanted(g.snapshot())
	if len(files) != 0 {
		t.Fatalf("nothing should be missing now: %+v", files)
	}
	if !strings.Contains(g.message, "1 fetched and verified") {
		t.Fatalf("message %q", g.message)
	}
	if _, ok := g.ix.Lookup(hex.EncodeToString(func() []byte { s := sha256.Sum256(bad); return s[:] }())); ok {
		t.Fatal("the wrong dump must never be indexed")
	}
}

func TestPairingPromptFlowStoresTheTokenAndKeepsConfigPrivate(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if r.URL.Path != "/api/client-tokens/exchange" || b["code"] != "MXWT-SDZE" {
			http.Error(rw, "no", 404)
			return
		}
		_ = json.NewEncoder(rw).Encode(map[string]string{"raw_token": "rmm_new"})
	}))
	defer srv.Close()
	g := &Game{ix: scan.NewIndex(""), cfg: config.Load()}
	g.pairRomm(srv.URL, "MXWT-SDZE")
	deadline := time.Now().Add(5 * time.Second)
	token := func() string { g.mu.Lock(); defer g.mu.Unlock(); return g.cfg.RommToken }
	for time.Now().Before(deadline) && token() == "" {
		time.Sleep(20 * time.Millisecond)
	}
	if g.cfg.RommToken != "rmm_new" || g.cfg.RommURL != srv.URL {
		t.Fatalf("%+v", g.cfg)
	}
	for time.Now().Before(deadline) && config.Load().RommToken == "" { // Save runs just after the token is set
		time.Sleep(20 * time.Millisecond)
	}
	if c := config.Load(); c.RommToken != "rmm_new" {
		t.Fatal("the token must be saved")
	}
	if runtime.GOOS != "windows" { // Windows has no Unix permission bits
		st, err := osStat(filepath.Join(config.DataDir(), "config.json"))
		if err != nil || st.Mode().Perm() != 0o600 {
			t.Fatalf("config.json holds a secret and must be 0600: %v %v", st, err)
		}
	}
	g.disconnectRomm()
	if g.rommConnected() || config.Load().RommToken != "" {
		t.Fatal("disconnect forgets the token")
	}
}
