package romm

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

func sum256(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func sum1(b []byte) string   { s := sha1.Sum(b); return hex.EncodeToString(s[:]) }

func rom(seed byte) []byte {
	b := make([]byte, 4096)
	for i := range b {
		b[i] = byte(i*7) + seed
	}
	return b
}

// zipOf packs one member at a given deflate level, so two archives of the same ROM differ byte for byte.
func zipOf(t *testing.T, name string, data []byte, level int) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	zw.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, level) })
	method := zip.Deflate
	if level == 0 {
		method = zip.Store // no compression at all
	}
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
	_, _ = w.Write(data)
	_ = zw.Close()
	return buf.Bytes()
}

func TestNormalizeBase(t *testing.T) {
	ok := map[string]string{
		"romm.example.org":          "https://romm.example.org",
		"https://romm.example.org/": "https://romm.example.org",
		"192.168.1.5:8080":          "http://192.168.1.5:8080",
		"localhost:3000":            "http://localhost:3000",
		"nas.local":                 "http://nas.local",
		"https://x.org/romm/":       "https://x.org/romm",
	}
	for in, want := range ok {
		if got, err := NormalizeBase(in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "http://romm.example.org", "ftp://x", "http://8.8.8.8"} {
		if _, err := NormalizeBase(bad); err == nil {
			t.Errorf("%q must be refused: a token never travels over plain http on the internet", bad)
		}
	}
}

func TestParsePairing(t *testing.T) {
	cases := []struct{ in, base, code string }{
		{"12345678", "", "12345678"},
		{"MXWT-SDZE", "", "MXWT-SDZE"},
		{"192.168.0.106:8080/pair?code=MXWT-SDZE", "192.168.0.106:8080", "MXWT-SDZE"},
		{"http://romm.lan/pair?code=12345678", "http://romm.lan", "12345678"},
		{"  12345678 \n", "", "12345678"},
		{"not a code!", "", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		if b, code := ParsePairing(c.in); b != c.base || code != c.code {
			t.Errorf("%q: %q %q", c.in, b, code)
		}
	}
}

type fake struct {
	t        *testing.T
	roms     map[int]romRow
	firmware []fwRow
	paired   bool
	tokens   []string
}
type romRow struct {
	name string
	data []byte
}
type fwRow struct {
	ID      int    `json:"id"`
	Name    string `json:"file_name"`
	SHA1    string `json:"sha1_hash"`
	Missing bool   `json:"missing_from_fs"`
	data    []byte
}

func (f *fake) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/client-tokens/exchange", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b["code"] != "12345678" || f.paired {
			http.Error(w, "no", 404)
			return
		}
		f.paired = true
		_ = json.NewEncoder(w).Encode(map[string]string{"raw_token": "rmm_abc"})
	})
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			f.tokens = append(f.tokens, r.Header.Get("Authorization"))
			if r.Header.Get("Authorization") != "Bearer rmm_abc" {
				http.Error(w, "unauthorised", 401)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/api/roms/by-hash", auth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 0})
	}))
	mux.HandleFunc("/api/roms", auth(func(w http.ResponseWriter, r *http.Request) {
		var items []map[string]any
		for id, row := range f.roms {
			if strings.Contains(strings.ToLower(row.name), strings.ToLower(strings.Fields(r.URL.Query().Get("search_term"))[0])) {
				items = append(items, map[string]any{"id": id, "fs_name": row.name})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	}))
	mux.HandleFunc("/api/roms/", auth(func(w http.ResponseWriter, r *http.Request) {
		for id, row := range f.roms {
			if strings.HasPrefix(r.URL.Path, "/api/roms/"+itoa(id)+"/content/") {
				_, _ = w.Write(row.data)
				return
			}
		}
		http.NotFound(w, r)
	}))
	mux.HandleFunc("/api/firmware", auth(func(w http.ResponseWriter, r *http.Request) { _ = json.NewEncoder(w).Encode(f.firmware) }))
	mux.HandleFunc("/api/firmware/", auth(func(w http.ResponseWriter, r *http.Request) {
		for _, fw := range f.firmware {
			if strings.HasPrefix(r.URL.Path, "/api/firmware/"+itoa(fw.ID)+"/content/") {
				_, _ = w.Write(fw.data)
				return
			}
		}
		http.NotFound(w, r)
	}))
	return mux
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func setup(t *testing.T, f *fake) *Client {
	f.t = t
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	c, err := New(srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPairExchangesTheCodeOnceAndStoresTheToken(t *testing.T) {
	f := &fake{}
	c := setup(t, f)
	if _, err := c.Pair("00000000"); err == nil || !strings.Contains(err.Error(), "not valid any more") {
		t.Fatalf("a wrong code: %v", err)
	}
	tok, err := c.Pair("12345678")
	if err != nil || tok != "rmm_abc" || c.Token != "rmm_abc" {
		t.Fatalf("%q %v", tok, err)
	}
	if _, err := c.Pair("12345678"); err == nil {
		t.Fatal("a pairing code works once")
	}
	if len(f.tokens) != 0 {
		t.Fatal("the exchange itself must carry no credentials")
	}
}

func TestFetchROMKeepsAnArchiveOfAnyCompressionWhenTheContentIsRight(t *testing.T) {
	want := rom(1)
	headered := append(make([]byte, 512), want...) // a copier header must not change the verdict either
	for name, data := range map[string][]byte{
		"fast":     zipOf(t, "Game (Japan) (BS).sfc", want, 1),
		"stored":   zipOf(t, "Game (Japan) (BS).sfc", want, 0),
		"headered": zipOf(t, "Game (Japan) (BS).sfc", headered, 6),
		"plain":    want,
	} {
		t.Run(name, func(t *testing.T) {
			ext := ".zip"
			if name == "plain" {
				ext = ".sfc"
			}
			f := &fake{roms: map[int]romRow{7: {"Game Title" + ext, data}}, paired: true}
			c := setup(t, f)
			c.Token = "rmm_abc"
			dir := t.TempDir()
			got, err := c.FetchROM(station.File{SHA256: sum256(want), SHA1: sum1(want)}, "Game Title", dir)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Dir(got) != dir || !Contains(got, sum256(want)) {
				t.Fatalf("kept %s", got)
			}
		})
	}
	a, b := zipOf(t, "x.sfc", want, 1), zipOf(t, "x.sfc", want, 0)
	if bytes.Equal(a, b) {
		t.Fatal("the test needs archives that differ as bytes")
	}
}

func TestFetchROMRejectsTheWrongDumpAndLeavesNothingBehind(t *testing.T) {
	f := &fake{roms: map[int]romRow{
		1: {"Game Title (Rev A).zip", zipOf(t, "g.sfc", rom(2), 6)}, // same title, different content
		2: {"Game Title (Hack).sfc", rom(3)},
	}, paired: true}
	c := setup(t, f)
	c.Token = "rmm_abc"
	dir := t.TempDir()
	_, err := c.FetchROM(station.File{SHA256: sum256(rom(1))}, "Game Title", dir)
	if err == nil || !strings.Contains(err.Error(), "none is the expected dump") {
		t.Fatalf("got %v", err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("rejected downloads must be deleted: %v", ents)
	}
}

func TestFetchROMTriesTheNextCandidate(t *testing.T) {
	f := &fake{roms: map[int]romRow{
		1: {"Game Title (Rev A).sfc", rom(2)},
		2: {"Game Title.zip", zipOf(t, "g.sfc", rom(1), 6)},
	}, paired: true}
	c := setup(t, f)
	c.Token = "rmm_abc"
	got, err := c.FetchROM(station.File{SHA256: sum256(rom(1))}, "Game Title", t.TempDir())
	if err != nil || !strings.HasSuffix(got, "Game Title.zip") {
		t.Fatalf("%q %v", got, err)
	}
}

func TestFetchROMNeedsAValidToken(t *testing.T) {
	c := setup(t, &fake{roms: map[int]romRow{1: {"Game Title.sfc", rom(1)}}})
	c.Token = "rmm_wrong"
	if _, err := c.FetchROM(station.File{SHA256: sum256(rom(1))}, "Game Title", t.TempDir()); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("%v", err)
	}
}

func biosImage(tag byte) []byte {
	b := make([]byte, 1<<20)
	copy(b[0x7FC0:], "Satellaview BS-X")
	b[0] = tag
	return b
}

func TestFetchBiosInstallsOnlyAKnownDump(t *testing.T) {
	en, jp, stranger := biosImage(1), biosImage(2), biosImage(3)
	known := []station.BiosInfo{
		{ID: "jp", Language: "ja", SHA256: sum256(jp), SHA1: sum1(jp)},
		{ID: "en", Language: "en", SHA256: sum256(en), SHA1: sum1(en)},
	}
	f := &fake{paired: true, firmware: []fwRow{
		{ID: 1, Name: "BS-X (Odd).bin", SHA1: sum1(stranger), data: stranger},
		{ID: 2, Name: "BS-X (En).bin", SHA1: sum1(en), data: en},
		{ID: 3, Name: "BS-X.bin", SHA1: sum1(jp), data: jp},
		{ID: 4, Name: "gone.bin", Missing: true},
	}}
	c := setup(t, f)
	c.Token = "rmm_abc"

	dir := t.TempDir()
	got, err := c.FetchBios(known, "en", dir)
	if err != nil || got.ID != "en" {
		t.Fatalf("%+v %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "BS-X.bin")); sum256(b) != sum256(en) {
		t.Fatal("the English dump must be installed as BS-X.bin")
	}
	dir = t.TempDir()
	if got, err := c.FetchBios(known, "ja", dir); err != nil || got.ID != "jp" {
		t.Fatalf("preference ja: %+v %v", got, err)
	}

	// Only an unrecognised BS-X on the server: refused, nothing installed.
	f2 := &fake{paired: true, firmware: []fwRow{{ID: 1, Name: "BS-X (Odd).bin", data: stranger}}}
	c2 := setup(t, f2)
	c2.Token = "rmm_abc"
	dir = t.TempDir()
	if _, err := c2.FetchBios(known, "en", dir); err == nil || !strings.Contains(err.Error(), "recognises") {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "BS-X.bin")); err == nil {
		t.Fatal("an unknown dump must not be installed")
	}
}
