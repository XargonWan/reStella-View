package corefind

import (
	"archive/zip"
	"bytes"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFindIgnoresStockCores(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RESTELLA_DATA_DIR", dir)
	t.Setenv("HOME", dir)
	cores := filepath.Join(dir, "cores")
	_ = os.MkdirAll(cores, 0o755)
	p := filepath.Join(cores, coreFileName())
	_ = os.WriteFile(p, []byte("x"), 0o755)
	if got := Find(""); got != "" {
		t.Fatalf("a core without the RetroXR mark must be ignored, got %q", got)
	}
	_ = os.WriteFile(p+".source", []byte(sourceMark+"\n"), 0o644)
	if got := Find(""); got != p {
		t.Fatalf("marked core = %q, want %q", got, p)
	}
	own := filepath.Join(dir, "mine.so")
	_ = os.WriteFile(own, []byte("x"), 0o755)
	if got := Find(own); got != own {
		t.Fatalf("explicit core_path must win, got %q", got)
	}
}

func TestEnsureReplacesCoreAfterUpdate(t *testing.T) {
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create(coreFileName())
	_, _ = w.Write([]byte("fork-core"))
	_ = zw.Close()
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { hits++; _, _ = rw.Write(zb.Bytes()) }))
	defer srv.Close()
	urlOverride = srv.URL
	defer func() { urlOverride = "" }()
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	p := filepath.Join(config.DataDir(), "cores", coreFileName())
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte("stock-core"), 0o755) // unmarked: whatever it is, it goes
	if n, err := Ensure("v1.0.0", true); err != nil || !n {
		t.Fatalf("unmarked core: installed=%v err=%v", n, err)
	}
	if b, _ := os.ReadFile(p); string(b) != "fork-core" {
		t.Fatalf("core not replaced: %q", b)
	}
	if n, _ := Ensure("v1.0.0", true); n || hits != 1 {
		t.Fatalf("same version must not redownload (hits=%d)", hits)
	}
	if n, _ := Ensure("v1.1.0", true); !n || hits != 2 {
		t.Fatalf("new version must redownload (hits=%d)", hits)
	}
	if n, _ := Ensure("dev", false); n || hits != 2 {
		t.Fatalf("dev build must keep a valid core (hits=%d)", hits)
	}
}
