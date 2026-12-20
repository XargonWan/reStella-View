package romm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

type packServer struct {
	mu      sync.Mutex
	files   map[int]remoteFile // by file id
	data    map[int][]byte
	asked   []string
	sendBad map[int]bool // serve other bytes than the listed file
}

func newPackServer(t *testing.T, files map[string][]byte) (*packServer, *Client) {
	ps := &packServer{files: map[int]remoteFile{}, data: map[int][]byte{}, sendBad: map[int]bool{}}
	id := 100
	for name, b := range files {
		id++
		ps.files[id] = remoteFile{ID: id, FileName: name, Size: int64(len(b)), SHA1: sum1(b)}
		ps.data[id] = b
	}
	mux := http.NewServeMux()
	auth := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "Bearer rmm_abc" {
			http.Error(w, "no", 401)
			return false
		}
		return true
	}
	mux.HandleFunc("/api/roms/by-hash", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		for _, f := range ps.files {
			if f.SHA1 == r.URL.Query().Get("sha1_hash") {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "fs_name": "Pack"})
				return
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 0})
	})
	mux.HandleFunc("/api/roms", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r) {
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		}
	})
	mux.HandleFunc("/api/roms/", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		ps.mu.Lock()
		ps.asked = append(ps.asked, r.URL.RequestURI())
		ps.mu.Unlock()
		if r.URL.Path == "/api/roms/7" {
			var list []remoteFile
			for _, f := range ps.files {
				list = append(list, f)
			}
			_ = json.NewEncoder(w).Encode(remoteROM{ID: 7, Files: list})
			return
		}
		fid, _ := strconv.Atoi(r.URL.Query().Get("file_ids"))
		b, ok := ps.data[fid]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if ps.sendBad[fid] {
			b = append([]byte{}, b...)
			b[0] ^= 0xff
		}
		_, _ = w.Write(b)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := New(srv.URL, "rmm_abc")
	if err != nil {
		t.Fatal(err)
	}
	return ps, c
}

func packManifest(rom, msu, pcm []byte) station.Manifest {
	m := station.Manifest{ID: "pack", Title: "Pack"}
	m.Files = []station.File{
		{Role: "rom", Name: "Pack.smc", SHA256: sum256(rom), SHA1: sum1(rom), Size: int64(len(rom)), Source: "user_provided"},
		{Role: "data", Name: "Pack.msu", SHA256: sum256(msu), Size: int64(len(msu)), Source: "user_provided"},
		{Role: "audio", Name: "Pack-1.pcm", SHA256: sum256(pcm), Size: int64(len(pcm)), Source: "user_provided"},
	}
	return m
}

func TestFetchPackBringsTheROMAndEveryCompanionUnderTheNamesThePackUses(t *testing.T) {
	rom, msu, pcm := rom(1), rom(2)[:100], rom(3)
	ps, c := newPackServer(t, map[string][]byte{"pack.SMC": rom, "Pack.msu": msu, "pack-1.PCM": pcm})
	dir := t.TempDir()
	res, err := c.FetchPack(packManifest(rom, msu, pcm), dir)
	if err != nil {
		t.Fatal(err)
	}
	if res.Fetched != 3 || len(res.Missing) != 0 || res.Dir != filepath.Join(dir, "pack") {
		t.Fatalf("%+v", res)
	}
	for _, n := range []string{"Pack.smc", "Pack.msu", "Pack-1.pcm"} { // the manifest's names, not the server's case
		if _, err := os.Stat(filepath.Join(res.Dir, n)); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(res.Dir, ".romm-*")); len(left) != 0 {
		t.Fatalf("temp files left: %v", left)
	}
	for _, a := range ps.asked {
		if strings.Contains(a, "/content/") && !strings.Contains(a, "file_ids=") {
			t.Fatalf("a whole-entry zip was asked for: %s", a)
		}
	}
	// A second run finds everything there and downloads nothing.
	ps.asked = nil
	res, err = c.FetchPack(packManifest(rom, msu, pcm), dir)
	if err != nil || res.Fetched != 0 || res.Have != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	for _, a := range ps.asked {
		if strings.Contains(a, "/content/") {
			t.Fatalf("downloaded again: %s", a)
		}
	}
}

func TestFetchPackNeverKeepsATrackWhoseHashIsWrong(t *testing.T) {
	rom, msu, pcm := rom(1), rom(2)[:100], rom(3)
	ps, c := newPackServer(t, map[string][]byte{"Pack.smc": rom, "Pack.msu": msu, "Pack-1.pcm": pcm})
	for id, f := range ps.files {
		if f.FileName == "Pack-1.pcm" {
			ps.sendBad[id] = true // same name and size, other bytes
		}
	}
	res, err := c.FetchPack(packManifest(rom, msu, pcm), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Missing) != 1 || res.Missing[0] != "Pack-1.pcm" || res.Fetched != 2 {
		t.Fatalf("%+v", res)
	}
	if _, err := os.Stat(filepath.Join(res.Dir, "Pack-1.pcm")); err == nil {
		t.Fatal("a track that fails its hash must not be left in the folder")
	}
	if left, _ := filepath.Glob(filepath.Join(res.Dir, ".romm-*")); len(left) != 0 {
		t.Fatalf("temp files left: %v", left)
	}
}

func TestFetchPackReportsCompanionsRomMDoesNotHave(t *testing.T) {
	rom, msu, pcm := rom(1), rom(2)[:100], rom(3)
	_, c := newPackServer(t, map[string][]byte{"Pack.smc": rom}) // the entry has only the ROM
	res, err := c.FetchPack(packManifest(rom, msu, pcm), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if res.Fetched != 1 || strings.Join(res.Missing, ",") != "Pack.msu,Pack-1.pcm" {
		t.Fatalf("the game plays without music and says so: %+v", res)
	}
}

func TestFetchPackRefusesAWrongROMAndATrackOfAnotherSize(t *testing.T) {
	good, msu, pcm := rom(1), rom(2)[:100], rom(3)
	_, c := newPackServer(t, map[string][]byte{"Pack.smc": rom(9), "Pack.msu": msu, "Pack-1.pcm": pcm[:10]})
	m := packManifest(good, msu, pcm)
	if res, err := c.FetchPack(m, t.TempDir()); err == nil {
		t.Fatalf("another ROM under the right name is not the pack: %+v", res)
	}
	_, c = newPackServer(t, map[string][]byte{"Pack.smc": good, "Pack.msu": msu, "Pack-1.pcm": pcm[:10]})
	res, err := c.FetchPack(m, t.TempDir())
	if err != nil || len(res.Missing) != 1 || res.Missing[0] != "Pack-1.pcm" {
		t.Fatalf("a track of another size is not the track: %+v %v", res, err)
	}
}
