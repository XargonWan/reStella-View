package town

import (
	"bytes"
	"os"
	"testing"
)

// BootBIOS patches only a BIOS a patch targets, never in place, and not at all with NoBIOSPatches.
func TestBootBIOSPatchesOnlyMatchingHash(t *testing.T) {
	other := bytes.Repeat([]byte{0xFF}, 0x100000)
	if got := BootBIOS(other, Options{}); !bytes.Equal(got, other) {
		t.Fatal("a BIOS with another hash was changed")
	}
	path := os.Getenv("RESTELLA_TEST_BIOS")
	if path == "" {
		t.Skip("set RESTELLA_TEST_BIOS to a BS-X (En) (DRM-Free) dump for the matching case")
	}
	real, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	orig := append([]byte(nil), real...)
	if bytes.Equal(BootBIOS(real, Options{}), real) {
		t.Fatal("matching BIOS not patched")
	}
	if !bytes.Equal(real, orig) {
		t.Fatal("BIOS bytes modified in place")
	}
	if !bytes.Equal(BootBIOS(real, Options{NoBIOSPatches: true}), real) {
		t.Fatal("patched although NoBIOSPatches")
	}
}
