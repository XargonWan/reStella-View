package resolve

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

func manifest(sha string) station.Manifest {
	m := station.Manifest{ID: "x", Title: "X", Region: "NTSC-J", Revision: "1", LoadMode: "bsx_rom",
		Files: []station.File{{Role: "rom", Name: "a.sfc", SHA256: sha, Source: "user_provided"}}}
	m.Core.ID = "snes9x"
	m.Bios = &struct {
		Name string `json:"name"`
	}{"BS-X.bin"}
	return m
}

func TestCheckStatusesAndNoDownloadHints(t *testing.T) {
	dir, sys := t.TempDir(), t.TempDir()
	rom := make([]byte, 4096)
	rom[0] = 7
	_ = os.WriteFile(filepath.Join(dir, "a.sfc"), rom, 0o644)
	sum := sha256.Sum256(rom)
	sha := hex.EncodeToString(sum[:])
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	m := manifest(sha)
	if r := Check(m, ix, sys); r.Status != MissingBIOS {
		t.Fatalf("want MissingBIOS, got %v", r.Status)
	}
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), []byte("b"), 0o644)
	if r := Check(m, ix, sys); r.Status != Ready || len(r.Files) != 1 {
		t.Fatalf("want Ready, got %v", r.Status)
	}
	m.Files[0].SHA256 = strings.Repeat("0", 64)
	r := Check(m, ix, sys)
	if r.Status != MissingROM || len(r.Missing) == 0 || r.Missing[0].SHA256 == "" || r.Missing[0].Region != "NTSC-J" {
		t.Fatalf("missing ROM must describe the file: %+v", r)
	}
	m.LoadMode = "placeholder"
	if Check(m, ix, sys).Status != Unsupported {
		t.Fatal("placeholder content is unsupported")
	}
}

func TestMaterializeExtractsOnlyBasenameToCache(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	zp := filepath.Join(t.TempDir(), "e.zip")
	f, _ := os.Create(zp)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("../../evil.sfc")
	w.Write(make([]byte, 2048))
	zw.Close()
	f.Close()
	out, err := Materialize(scan.Hit{Path: zp, Member: "../../evil.sfc", SHA256: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(out) != "evil.sfc" || !strings.Contains(out, filepath.Join("cache", "content", strings.Repeat("ab", 32))) {
		t.Fatalf("unsafe output path: %s", out)
	}
}

// msuPack builds a ROM, its .msu and two .pcm tracks in a folder and the manifest that describes them.
func msuPack(t *testing.T, romName string) (dir string, m station.Manifest) {
	dir = t.TempDir()
	rom := make([]byte, 8192)
	rom[3] = 9
	sum := sha256.Sum256(rom)
	_ = os.WriteFile(filepath.Join(dir, romName), rom, 0o644)
	files := []station.File{{Role: "rom", Name: "Pack.smc", SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"}}
	for name, n := range map[string]int{"Pack.msu": 100, "Pack-1.pcm": 2000, "Pack-2.pcm": 3000} {
		body := make([]byte, n)
		for i := range body {
			body[i] = byte(i*7 + n) // different content per file, so a swapped file has another hash
		}
		_ = os.WriteFile(filepath.Join(dir, name), body, 0o644)
		role := "audio"
		if strings.HasSuffix(name, ".msu") {
			role = "data"
		}
		sum := sha256.Sum256(body)
		files = append(files, station.File{Role: role, Name: name, Size: int64(n), SHA256: hex.EncodeToString(sum[:]), Source: "user_provided"})
	}
	m = station.Manifest{ID: "pack", Title: "Pack", LoadMode: "rom", Files: files}
	m.Core.ID = "snes9x"
	return dir, m
}

func TestMSUCompanionsAreFoundByNameAndSizeBesideTheROM(t *testing.T) {
	dir, m := msuPack(t, "Pack.smc")
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	r := Check(m, ix, t.TempDir())
	if r.Status != Ready || len(r.Companions) != 3 || len(r.AudioMissing) != 0 {
		t.Fatalf("complete pack: %+v", r)
	}
	// A companion is never looked up in the ROM hash index.
	_ = os.Remove(filepath.Join(dir, "Pack-2.pcm"))
	r = Check(m, ix, t.TempDir())
	if r.Status != Ready || len(r.AudioMissing) != 1 || r.AudioMissing[0] != "Pack-2.pcm" {
		t.Fatalf("a missing track still plays, without its music: %+v", r)
	}
	_ = os.WriteFile(filepath.Join(dir, "Pack-2.pcm"), make([]byte, 5), 0o644) // truncated copy
	if r = Check(m, ix, t.TempDir()); len(r.AudioMissing) != 1 {
		t.Fatalf("a track of the wrong size does not count: %+v", r)
	}
}

func TestAnMSUPackWithoutItsROMIsMissingNotReady(t *testing.T) {
	dir, m := msuPack(t, "Pack.smc")
	_ = os.Remove(filepath.Join(dir, "Pack.smc"))
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	if r := Check(m, ix, t.TempDir()); r.Status != MissingROM || len(r.Companions) != 0 {
		t.Fatalf("tracks alone are not the game: %+v", r)
	}
}

func TestACompanionInsideAZipCannotBeBesideTheROM(t *testing.T) {
	dir, m := msuPack(t, "Pack.smc")
	data, _ := os.ReadFile(filepath.Join(dir, "Pack.smc"))
	_ = os.Remove(filepath.Join(dir, "Pack.smc"))
	zf, _ := os.Create(filepath.Join(dir, "Pack.zip"))
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("Pack.smc")
	_, _ = w.Write(data)
	_ = zw.Close()
	_ = zf.Close()
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	r := Check(m, ix, t.TempDir())
	if r.Status != Ready || len(r.AudioMissing) != 3 {
		t.Fatalf("a zipped ROM plays without music: %+v", r)
	}
}

func TestLaunchableLinksATreeWithTheNamesThePackUses(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	dir, m := msuPack(t, "renamed by the user.sfc") // the ROM was renamed; the tracks keep the pack's names
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	r := Check(m, ix, t.TempDir())
	if len(r.Companions) != 3 {
		t.Fatalf("%+v", r)
	}
	p, err := Launchable(m, r)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p) != "Pack.smc" {
		t.Fatalf("the core must be given the pack's own name: %s", p)
	}
	for _, n := range []string{"Pack.msu", "Pack-1.pcm", "Pack-2.pcm"} {
		if st, err := os.Stat(filepath.Join(filepath.Dir(p), n)); err != nil || st.Size() == 0 {
			t.Fatalf("%s must be reachable beside the ROM: %v", n, err)
		}
	}
	p2, err := Launchable(m, r)
	if err != nil || p2 != p {
		t.Fatalf("a second call reuses the tree: %q %v", p2, err)
	}
	// Correctly named and already beside its tracks: nothing is linked, the file is used as it is.
	dir2, m2 := msuPack(t, "Pack.smc")
	ix2 := scan.NewIndex("")
	ix2.Scan([]string{dir2})
	r2 := Check(m2, ix2, t.TempDir())
	if p, err := Launchable(m2, r2); err != nil || p != filepath.Join(dir2, "Pack.smc") {
		t.Fatalf("in place: %q %v", p, err)
	}
}

func TestCompanionHashesAreVerifiedNotJustNamedAndSized(t *testing.T) {
	SetMemoPath(filepath.Join(t.TempDir(), "hashes.json"))
	defer SetMemoPath("")
	dir, m := msuPack(t, "Pack.smc")
	ix := scan.NewIndex("")
	ix.Scan([]string{dir})
	sys := t.TempDir()

	r := Check(m, ix, sys)
	if r.AudioUnverified != 3 || len(r.AudioBad) != 0 || len(r.Companions) != 3 {
		t.Fatalf("before any hashing the right names and sizes play but are not proven: %+v", r)
	}
	if n := VerifyCompanions(r); n != 3 {
		t.Fatalf("the background pass reads each file once: %d", n)
	}
	r = Check(m, ix, sys)
	if r.AudioUnverified != 0 || len(r.AudioBad) != 0 {
		t.Fatalf("after hashing: %+v", r)
	}
	for _, c := range r.Companions {
		if c.State != Verified {
			t.Fatalf("%s is %v", c.Name, c.State)
		}
	}
	if VerifyCompanions(r) != 0 {
		t.Fatal("nothing left to hash: the memo remembers")
	}

	// The same name and size with other content: caught once hashed, and never handed to the core.
	bad := filepath.Join(dir, "Pack-1.pcm")
	body, _ := os.ReadFile(bad)
	body[10] ^= 0xff
	_ = os.WriteFile(bad, body, 0o644)
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(bad, future, future) // a rewrite changes the mtime; the old memo no longer applies
	r = Check(m, ix, sys)
	if r.AudioUnverified != 1 {
		t.Fatalf("a changed file is read again: %+v", r)
	}
	VerifyCompanions(r)
	r = Check(m, ix, sys)
	if len(r.AudioBad) != 1 || r.AudioBad[0] != "Pack-1.pcm" || len(r.Companions) != 2 {
		t.Fatalf("the damaged track must be excluded: %+v", r)
	}
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	p, err := Launchable(m, r)
	if err != nil {
		t.Fatal(err)
	}
	if p == filepath.Join(dir, "Pack.smc") {
		t.Fatal("the ROM in place would let the core see the damaged track beside it: a clean tree is needed")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "Pack-1.pcm")); err == nil {
		t.Fatal("the damaged track must not be in the folder the core gets")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "Pack-2.pcm")); err != nil {
		t.Fatalf("the good ones are: %v", err)
	}
}

func TestTheHashMemoSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hashes.json")
	SetMemoPath(path)
	defer SetMemoPath("")
	f := filepath.Join(t.TempDir(), "x.pcm")
	_ = os.WriteFile(f, []byte("hello"), 0o644)
	want, err := HashCompanion(f)
	if err != nil {
		t.Fatal(err)
	}
	SetMemoPath(path) // a new run
	st, _ := os.Stat(f)
	if got, ok := memoLookup(f, st); !ok || got != want {
		t.Fatalf("%q %v", got, ok)
	}
}
