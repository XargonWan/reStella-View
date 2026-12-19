package bios

import (
	"os"
	"path/filepath"
	"testing"
)

func fake() []byte {
	b := make([]byte, size)
	copy(b[headerAt:], name)
	return b
}

func TestCheck(t *testing.T) {
	if err := Check(fake()); err != nil {
		t.Fatal(err)
	}
	if err := Check(append(make([]byte, 512), fake()...)); err != nil {
		t.Fatalf("copier header: %v", err)
	}
	if Check(make([]byte, size)) == nil {
		t.Fatal("missing header must be rejected")
	}
	if Check(fake()[:1000]) == nil {
		t.Fatal("wrong size must be rejected")
	}
}

func TestInstallCopiesAndStripsHeader(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "weird name.sfc")
	_ = os.WriteFile(src, append(make([]byte, 512), fake()...), 0o644)
	out, err := Install(src, filepath.Join(d, "system"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if len(b) != size || filepath.Base(out) != FileName {
		t.Fatalf("%s %d", out, len(b))
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("source must stay untouched")
	}
	bad := filepath.Join(d, "bad.bin")
	_ = os.WriteFile(bad, make([]byte, 100), 0o644)
	if _, err := Install(bad, filepath.Join(d, "system2")); err == nil {
		t.Fatal("invalid file must be rejected")
	}
	if _, err := os.Stat(filepath.Join(d, "system2", FileName)); err == nil {
		t.Fatal("nothing must be installed on failure")
	}
}
