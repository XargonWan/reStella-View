package resolve

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func hexsum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// bpsWhole is the smallest valid BPS: one TargetRead with the whole target.
func bpsWhole(src, dst []byte) []byte {
	num := func(v uint64) []byte {
		var o []byte
		for {
			x := byte(v & 0x7f)
			v >>= 7
			if v == 0 {
				return append(o, x|0x80)
			}
			o = append(o, x)
			v--
		}
	}
	p := append([]byte("BPS1"), num(uint64(len(src)))...)
	p = append(p, num(uint64(len(dst)))...)
	p = append(p, num(0)...)
	p = append(p, num(uint64(len(dst)-1)<<2|1)...)
	p = append(p, dst...)
	p = binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(src))
	p = binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(dst))
	return binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(p))
}

func fakePatch(t *testing.T, patch []byte) string {
	sha := hexsum(patch)
	oldK, oldB := patchKnown, patchBytes
	t.Cleanup(func() { patchKnown, patchBytes = oldK, oldB })
	patchKnown = func(s string) bool { return s == sha }
	patchBytes = func(s string) ([]byte, bool) { return patch, s == sha }
	return sha
}

// A translation whose ROM the user does not have is found through the Japanese original: Check says Ready without
// patching anything, Materialize makes the translated copy in the cache, verified by hash, and leaves the original alone.
func TestATranslationIsMadeFromTheOriginalByHash(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), []byte("b"), 0o644)
	orig := bytes.Repeat([]byte("J"), 4096)
	tr := bytes.Repeat([]byte("E"), 4096)
	// the original lives inside a ZIP, as in the user's collection
	zp := filepath.Join(dir, "orig.zip")
	zf, _ := os.Create(zp)
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("orig.sfc")
	_, _ = w.Write(orig)
	zw.Close()
	zf.Close()
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	psha := fakePatch(t, bpsWhole(orig, tr))
	m := manifest(hexsum(tr))
	m.Patches = []station.Patch{{ID: "p", Format: "bps", SHA256: psha, AppliesToSHA256: hexsum(orig), ResultSHA256: hexsum(tr)}}

	r := Check(m, ix, sys)
	if r.Status != Ready || len(r.Files) != 1 || r.Files[0].PatchSHA256 != psha {
		t.Fatalf("want Ready through the patch, got %v %+v", r.Status, r.Files)
	}
	if _, err := os.Stat(patchedPath(hexsum(tr))); err == nil {
		t.Fatal("Check must not patch (it runs every frame)")
	}
	path, err := Launchable(m, r)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); !bytes.Equal(b, tr) {
		t.Fatal("launchable file is not the translated ROM")
	}
	// next time the cached copy is found directly
	if r2 := Check(m, ix, sys); r2.Status != Ready || r2.Files[0].PatchSHA256 != "" || r2.Files[0].Path != path {
		t.Fatalf("cached translation not reused: %+v", r2.Files)
	}
}

func TestAPatchWhoseResultDoesNotMatchIsRefused(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, sys := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), []byte("b"), 0o644)
	orig := bytes.Repeat([]byte("J"), 4096)
	_ = os.WriteFile(filepath.Join(dir, "orig.sfc"), orig, 0o644)
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	wrong := bytes.Repeat([]byte("W"), 4096)
	psha := fakePatch(t, bpsWhole(orig, wrong))
	want := hexsum(bytes.Repeat([]byte("E"), 4096))
	m := manifest(want)
	m.Patches = []station.Patch{{ID: "p", Format: "bps", SHA256: psha, AppliesToSHA256: hexsum(orig), ResultSHA256: want}}
	r := Check(m, ix, sys)
	if r.Status != Ready {
		t.Fatalf("source present: %v", r.Status)
	}
	if _, err := Launchable(m, r); err == nil {
		t.Fatal("a wrong result was handed to the core")
	}
	if _, err := os.Stat(patchedPath(want)); err == nil {
		t.Fatal("a wrong result was cached")
	}
	// without the patch in the client the programme is simply missing
	patchKnown = func(string) bool { return false }
	r = Check(m, ix, sys)
	if r.Status != MissingROM {
		t.Fatal("unknown patch must leave the ROM missing")
	}
	// ...and say that only a client update makes it (the original is here, the patch is newer than the build)
	if len(r.Missing) != 1 || !r.Missing[0].NeedsUpdate {
		t.Fatalf("a translation whose patch the client lacks must ask for an update: %+v", r.Missing)
	}
	m.Patches[0].AppliesToSHA256 = hexsum([]byte("not here"))
	if r := Check(m, ix, sys); r.Missing[0].NeedsUpdate {
		t.Fatal("without the original an update does not help: plain missing")
	}
}

// With the user's real dumps (skipped elsewhere): every catalog manifest that carries a patch is made from its original
// with the embedded patch and gives exactly the published hash.
func TestRealPatchTranslationsOnTheUsersDumps(t *testing.T) {
	home, _ := os.UserHomeDir()
	roms := filepath.Join(home, ".local", "share", "restella-view", "local-content")
	if _, err := os.Stat(roms); err != nil {
		t.Skip("no local collection")
	}
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	paths, _ := filepath.Glob("../../../station/catalog/tr_*.json")
	ix := scan.NewIndex("")
	ix.Scan([]string{roms})
	done := 0
	for _, p := range paths {
		var m station.Manifest
		b, _ := os.ReadFile(p)
		if json.Unmarshal(b, &m) != nil || len(m.Patches) == 0 {
			continue
		}
		h, ok := patchSource(m, m.Files[0], ix)
		if !ok {
			t.Logf("%s: original not in the local collection", m.ID)
			continue
		}
		out, err := Materialize(h)
		if err != nil {
			t.Fatalf("%s: %v", m.ID, err)
		}
		data, _ := os.ReadFile(out)
		if hexsum(data) != m.Files[0].SHA256 {
			t.Fatalf("%s: wrong result", m.ID)
		}
		done++
	}
	if done == 0 {
		t.Skip("no original of a patch translation found locally")
	}
	t.Logf("%d translations made and verified", done)
}
