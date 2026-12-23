package biospatch

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func bpsEncNum(n uint64) []byte {
	var out []byte
	for {
		x := byte(n & 0x7f)
		n >>= 7
		if n == 0 {
			return append(out, x|0x80)
		}
		out = append(out, x)
		n--
	}
}

// makeBPS writes a BPS that keeps src and replaces bytes [at, at+len(repl)) with repl (SourceRead/TargetRead only).
func makeBPS(src []byte, at int, repl []byte) []byte {
	p := []byte("BPS1")
	p = append(p, bpsEncNum(uint64(len(src)))...)
	p = append(p, bpsEncNum(uint64(len(src)))...)
	p = append(p, bpsEncNum(0)...)
	p = append(p, bpsEncNum(uint64(at-1)<<2|0)...)
	p = append(p, bpsEncNum(uint64(len(repl)-1)<<2|1)...)
	p = append(p, repl...)
	p = append(p, bpsEncNum(uint64(len(src)-at-len(repl)-1)<<2|0)...)
	tgt := append([]byte(nil), src...)
	copy(tgt[at:], repl)
	p = binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(src))
	p = binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(tgt))
	return binary.LittleEndian.AppendUint32(p, crc32.ChecksumIEEE(p))
}

type fixture struct {
	src, bps, zipped, want []byte
	tr                     Translation
}

// newFixture stands in a fan translation for a synthetic 1 MiB "Japanese BIOS" (no real BIOS bytes).
func newFixture(t *testing.T) *fixture {
	t.Helper()
	src := make([]byte, 1<<20)
	rand.New(rand.NewSource(7)).Read(src)
	bps := makeBPS(src, 0x40000, []byte("Welcome to the town!"))
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("readme.txt")
	_, _ = w.Write([]byte("by the author"))
	w, _ = zw.Create("Patch.bps")
	_, _ = w.Write(bps)
	_ = zw.Close()
	out, err := ApplyBPS(src, bps)
	if err != nil {
		t.Fatal(err)
	}
	want := FixChecksum(out)
	f := &fixture{src: src, bps: bps, zipped: zb.Bytes(), want: want, tr: Translation{
		ID: "test", Name: "Test translation", Credit: "by Someone", URL: "https://example.invalid/p.zip",
		ArchiveSHA256: sum(zb.Bytes()), Member: "Patch.bps", PatchSHA256: sum(bps), SourceSHA256: sum(src),
		OutputSHA256: sum(out), ChecksumFixedSHA256: sum(want),
	}}
	oldT, oldF := Translations, Fetch
	t.Cleanup(func() { Translations, Fetch = oldT, oldF })
	Translations = func() ([]Translation, error) { return []Translation{f.tr}, nil }
	return f
}

func (f *fixture) serve(hits *int) {
	Fetch = func(string) ([]byte, error) { *hits++; return f.zipped, nil }
}

func TestTranslateChainsByHashAndCachesThePatch(t *testing.T) {
	f := newFixture(t)
	hits := 0
	f.serve(&hits)
	cache := t.TempDir()
	orig := append([]byte(nil), f.src...)
	out, tr, err := Translate(f.src, cache)
	if err != nil || tr == nil || !bytes.Equal(out, f.want) {
		t.Fatalf("translate: err=%v", err)
	}
	if !bytes.Equal(f.src, orig) {
		t.Fatal("source bytes modified in place")
	}
	if _, err := os.Stat(filepath.Join(cache, "fan-patches", f.tr.PatchSHA256+".bps")); err != nil {
		t.Fatal("patch not cached")
	}
	Fetch = func(string) ([]byte, error) { return nil, errors.New("offline") }
	if out, _, err := Translate(f.src, cache); err != nil || !bytes.Equal(out, f.want) || hits != 1 {
		t.Fatalf("cached run: err=%v hits=%d", err, hits)
	}
}

func TestTranslateFallsBackToTheOriginalOnAnyMismatch(t *testing.T) {
	cases := map[string]func(f *fixture){
		"archive hash": func(f *fixture) { f.tr.ArchiveSHA256 = sum([]byte("x")) },
		"patch hash":   func(f *fixture) { f.tr.PatchSHA256 = sum([]byte("x")) },
		"output hash":  func(f *fixture) { f.tr.OutputSHA256 = sum([]byte("x")) },
		"fixed hash":   func(f *fixture) { f.tr.ChecksumFixedSHA256 = sum([]byte("x")) },
		"member":       func(f *fixture) { f.tr.Member = "missing.bps" },
		"network":      func(f *fixture) { Fetch = func(string) ([]byte, error) { return nil, errors.New("down") } },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			hits := 0
			f.serve(&hits)
			spoil(f)
			out, _, err := Translate(f.src, t.TempDir())
			if err == nil || !bytes.Equal(out, f.src) {
				t.Fatalf("want fallback to the original, err=%v", err)
			}
		})
	}
	other := make([]byte, 1<<20)
	if out, tr, err := Translate(other, t.TempDir()); err == nil || tr != nil || &out[0] != &other[0] {
		t.Fatal("translated a BIOS with no known fan translation")
	}
}

func TestApplyBPSRejectsWrongSourceAndDamage(t *testing.T) {
	f := newFixture(t)
	if _, err := ApplyBPS(make([]byte, len(f.src)), f.bps); err == nil {
		t.Fatal("accepted another source")
	}
	bad := append([]byte(nil), f.bps...)
	bad[10] ^= 1
	if _, err := ApplyBPS(f.src, bad); err == nil {
		t.Fatal("accepted a damaged patch")
	}
}

// The embedded table points at the Japanese No-Intro Rev 1 BIOS and ends at the dump our text fixes target.
func TestEmbeddedTranslationChainsIntoTheTextFixes(t *testing.T) {
	ts, err := embeddedTranslations()
	if err != nil || len(ts) != 1 {
		t.Fatal(err, len(ts))
	}
	ps, _ := Manifest()
	if ts[0].SourceSHA256 != "3ce321496edc5d77038de2034eb3fb354d7724afd0bc7fd0319f3eb5d57b984d" || ps[0].TargetSHA256 != ts[0].ChecksumFixedSHA256 {
		t.Fatal("chain broken: translation output is not the text fixes' target")
	}
}

// LuigiBlood's BPS is bundled: the real table entry gets its patch with the network down and nothing cached.
func TestEmbeddedTranslationNeedsNoDownload(t *testing.T) {
	ts, _ := embeddedTranslations()
	old := Fetch
	t.Cleanup(func() { Fetch = old })
	Fetch = func(string) ([]byte, error) { t.Fatal("downloaded a bundled patch"); return nil, nil }
	p, err := patchFile(&ts[0], t.TempDir())
	if err != nil || sum(p) != ts[0].PatchSHA256 || string(p[:4]) != "BPS1" {
		t.Fatal("bundled BIOS patch not used:", err)
	}
}

// With the user's real 'BS-X (En) (DRM-Free)' dump (when present): putting back the header checksum that LuigiBlood's
// BPS writes gives its declared output hash, and FixChecksum turns that back into the dump. Proves the second step.
func TestFixChecksumOnTheRealDump(t *testing.T) {
	home, _ := os.UserHomeDir()
	b, err := os.ReadFile(filepath.Join(home, "retrodeck", "bios", "BS-X (En) (DRM-Free).bin"))
	if err != nil {
		t.Skip("no local BS-X (En) (DRM-Free) dump")
	}
	ts, _ := embeddedTranslations()
	if sum(b) != ts[0].ChecksumFixedSHA256 {
		t.Skip("a different dump")
	}
	raw := append([]byte(nil), b...)
	copy(raw[0x7FDC:], []byte{0x34, 0x71, 0xCB, 0x8E}) // header bytes of the v1.3 BPS output (TargetRead data)
	if sum(raw) != ts[0].OutputSHA256 {
		t.Fatal("v1.3 output hash not reproduced")
	}
	if sum(FixChecksum(raw)) != ts[0].ChecksumFixedSHA256 {
		t.Fatal("checksum fix does not give the DRM-Free dump")
	}
}
