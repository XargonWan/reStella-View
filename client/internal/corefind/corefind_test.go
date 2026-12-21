package corefind

import (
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
