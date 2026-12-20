package station

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestChooseVariant(t *testing.T) {
	cases := []struct{ set, lang, bios, want, why string }{
		{"world", "ja", "ja", "world", "forced"},
		{"jp", "en", "", "jp", "forced"},
		{"auto", "ja", "", "jp", "language"},
		{"auto", "en", "ja", "jp", "bios"},
		{"auto", "ja", "en", "jp", "language"},
		{"auto", "en", "en", "world", "default"},
		{"", "", "", "world", "default"},
		{"auto", "it", "", "world", "default"},
	}
	for _, c := range cases {
		got, why := ChooseVariant(c.set, c.lang, c.bios)
		if got != c.want || why != c.why {
			t.Errorf("%+v: got %s/%s", c, got, why)
		}
	}
}

func TestSystemLanguage(t *testing.T) {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		t.Setenv(k, "")
	}
	if SystemLanguage() != "" {
		t.Fatal("unknown must be empty")
	}
	t.Setenv("LANG", "ja_JP.UTF-8")
	if SystemLanguage() != "ja" {
		t.Fatal("LANG")
	}
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if SystemLanguage() != "en" {
		t.Fatal("LC_ALL wins")
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LANGUAGE", "ja:en")
	if SystemLanguage() != "ja" {
		t.Fatal("LANGUAGE list")
	}
}

func TestDetectBiosByHashNotName(t *testing.T) {
	dir := t.TempDir()
	jp := append([]byte("JP"), make([]byte, biosSize-2)...)
	en := append([]byte("EN"), make([]byte, biosSize-2)...)
	h := func(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
	known := []BiosInfo{{ID: "jp", Language: "ja", SHA256: h(jp)}, {ID: "en", Language: "en", SHA256: h(en)}}
	write := func(name string, b []byte) { _ = os.WriteFile(filepath.Join(dir, name), b, 0o644) }

	write("BS-X.bin", en) // right name, English content
	if k := DetectBios(dir, known); k == nil || k.ID != "en" {
		t.Fatalf("got %+v", k)
	}
	write("BS-X.bin", make([]byte, biosSize)) // unknown hash
	if DetectBios(dir, known) != nil {
		t.Fatal("an unknown hash says nothing about language")
	}
	write("BS-X.bin", append(make([]byte, 512), jp...)) // copier header ignored
	if k := DetectBios(dir, known); k == nil || k.Language != "ja" {
		t.Fatalf("headered: %+v", k)
	}
	if DetectBios(filepath.Join(dir, "none"), known) != nil || DetectBios("", known) != nil {
		t.Fatal("missing dir")
	}
}

func variantFixture(t *testing.T, bios []BiosInfo) string {
	dir := t.TempDir()
	write(t, dir, "catalog.json", `{"items":[{"id":"a","title":"Alpha","category":"x"}]}`)
	b := ""
	for i, k := range bios {
		if i > 0 {
			b += ","
		}
		b += `{"id":"` + k.ID + `","name":"x","language":"` + k.Language + `","sha256":"` + k.SHA256 + `"}`
	}
	write(t, dir, "station.json", `{"name":"s","slots":[{"id":"one","name":"One"}],"bios":[`+b+`]}`)
	write(t, dir, "schedules/index.json", `{"default":"world","variants":{"world":{},"jp":{}}}`)
	for _, v := range []string{"world", "jp"} {
		write(t, dir, "schedules/"+v+"/2026-W51.json", `{"entries":[{"id":"1","start":"2026-12-19T10:00:00Z","end":"2026-12-19T11:00:00Z","slot":"one","content_id":"a","title":"`+v+`"}]}`)
		write(t, dir, "schedules/"+v+"/fallback.json", `{"start":"2001-01-01T00:00:00Z","entries":[{"id":"f","start":"2001-01-01T00:00:00Z","end":"2001-01-08T00:00:00Z","slot":"one","content_id":"a","title":"fb-`+v+`"}]}`)
	}
	return dir
}

func TestLoadWithFollowsTheChosenVariant(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE"} {
		t.Setenv(k, "")
	}
	t.Setenv("LANG", "en_US.UTF-8")
	now := time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)
	sys := t.TempDir()
	jp := append([]byte("JP"), make([]byte, biosSize-2)...)
	s := sha256.Sum256(jp)
	dir := variantFixture(t, []BiosInfo{{ID: "jp", Language: "ja", SHA256: hex.EncodeToString(s[:])}})

	title := func(o Options) (string, string, string) {
		d, err := LoadWith(dir, now, true, o)
		if err != nil {
			t.Fatal(err)
		}
		return d.Variant, d.VariantReason, d.Entries[0].Title
	}
	if v, why, tt := title(Options{SystemDir: sys}); v != "world" || why != "default" || tt != "world" {
		t.Fatalf("no BIOS, English: %s %s %s", v, why, tt)
	}
	_ = os.WriteFile(filepath.Join(sys, "BS-X.bin"), jp, 0o644)
	if v, why, tt := title(Options{SystemDir: sys}); v != "jp" || why != "bios" || tt != "jp" {
		t.Fatalf("Japanese BIOS: %s %s %s", v, why, tt)
	}
	if v, why, _ := title(Options{SystemDir: sys, Setting: "world"}); v != "world" || why != "forced" {
		t.Fatalf("forced world: %s %s", v, why)
	}
	if v, why, _ := title(Options{SystemDir: t.TempDir(), Lang: "ja"}); v != "jp" || why != "language" {
		t.Fatalf("language: %s %s", v, why)
	}
	// Fallback loop follows the variant too.
	d, _ := LoadWith(dir, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), true, Options{Setting: "jp"})
	if !d.Fallback || d.Entries[0].Title != "fb-jp" {
		t.Fatalf("fallback: %+v", d.Entries[0])
	}
}

func TestLoadWithoutVariantsKeepsTheLegacyPaths(t *testing.T) {
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	d, err := LoadWith(fixture(t), time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC), true, Options{Setting: "jp"})
	if err != nil || d.Variant != "" || d.VariantReason != "legacy" {
		t.Fatalf("%v %+v", err, d)
	}
}
