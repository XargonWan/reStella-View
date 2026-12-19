package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		cur, lat string
		want     bool
	}{
		{"v0.2.0", "v0.3.0", true}, {"v0.2.0", "v0.2.0", false}, {"v0.10.0", "v0.9.0", false}, {"v1.0.0", "v0.9.9", false},
		{"v0.2.0", "v0.2.1", true}, {"dev", "v9.0.0", false}, {"main", "v9.0.0", false}, {"v0.2.0-rc1", "v0.2.1", true},
	}
	for _, c := range cases {
		if got := Newer(c.cur, c.lat); got != c.want {
			t.Errorf("Newer(%q,%q)=%v", c.cur, c.lat, got)
		}
	}
}

func TestParseSums(t *testing.T) {
	h := strings.Repeat("a", 64)
	m := ParseSums(strings.NewReader(h + "  a.exe\n" + strings.ToUpper(h) + " *b.apk\nbad line\n"))
	if m["a.exe"] != h || m["b.apk"] != h || len(m) != 2 {
		t.Fatalf("%v", m)
	}
}

func TestReplaceFileKeepsModeAndOld(t *testing.T) {
	d := t.TempDir()
	target, nf := filepath.Join(d, "app"), filepath.Join(d, "new")
	_ = os.WriteFile(target, []byte("old"), 0o755)
	_ = os.WriteFile(nf, []byte("new"), 0o644)
	if err := ReplaceFile(target, nf); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(target); string(b) != "new" {
		t.Fatalf("%s", b)
	}
	if b, _ := os.ReadFile(target + ".old"); string(b) != "old" {
		t.Fatal("old copy missing")
	}
	if st, _ := os.Stat(target); runtime.GOOS != "windows" && st.Mode().Perm()&0o100 == 0 {
		t.Fatal("must stay executable")
	}
	if err := ReplaceFile(filepath.Join(d, "missing"), nf); err == nil {
		t.Fatal("missing target must fail")
	}
}

func serve(t *testing.T, payload []byte, sum string) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			fmt.Fprintf(w, `{"tag_name":"v0.3.0","html_url":"x","body":"notes","assets":[{"name":%q,"browser_download_url":"%s/asset","size":%d},{"name":"SHA256SUMS.txt","browser_download_url":"%s/sums"}]}`,
				AssetName(), srv.URL, len(payload), srv.URL)
		case "/asset":
			w.Write(payload)
		case "/sums":
			fmt.Fprintf(w, "%s  %s\n", sum, AssetName())
		}
	}))
	return srv
}

func TestCheckDownloadVerifiesChecksum(t *testing.T) {
	if AssetName() == "" {
		t.Skip("no asset for this platform")
	}
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	allowAny = true
	defer func() { allowAny = false }()
	payload := []byte("new build")
	s := sha256.Sum256(payload)
	srv := serve(t, payload, hex.EncodeToString(s[:]))
	defer srv.Close()
	old := APIURL
	APIURL = srv.URL + "/latest"
	defer func() { APIURL = old }()
	in, err := Check("v0.2.0")
	if err != nil || !in.Newer || in.Tag != "v0.3.0" || in.AssetURL == "" {
		t.Fatalf("%+v %v", in, err)
	}
	p, err := Download(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "new build" {
		t.Fatal("content")
	}
	// tampered download is rejected and leaves no file
	bad := serve(t, payload, strings.Repeat("0", 64))
	defer bad.Close()
	APIURL = bad.URL + "/latest"
	in2, _ := Check("v0.2.0")
	if _, err := Download(in2, nil); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum error, got %v", err)
	}
}

func TestRefusesForeignDownloadHost(t *testing.T) {
	in := &Info{Asset: "a", AssetURL: "https://evil.example/a", SumsURL: allowedPrefix + "x/SHA256SUMS.txt"}
	if _, err := Download(in, nil); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("%v", err)
	}
}
