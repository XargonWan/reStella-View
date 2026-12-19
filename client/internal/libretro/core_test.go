package libretro

import (
	"os"
	"testing"
)

// Runs only when a real core and BS-X BIOS are available locally (never in CI, never committed):
//
//	RESTELLA_TEST_CORE=/path/snes9x_libretro.so RESTELLA_TEST_SYSTEM=/path/system RESTELLA_TEST_CONTENT=/path/BS-X.bin go test ./internal/libretro
func TestRealCoreRunsFrames(t *testing.T) {
	core, sys, content := os.Getenv("RESTELLA_TEST_CORE"), os.Getenv("RESTELLA_TEST_SYSTEM"), os.Getenv("RESTELLA_TEST_CONTENT")
	if core == "" {
		t.Skip("no local core configured")
	}
	c, err := Open(core, sys, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.Name != "Snes9x" {
		t.Fatalf("unexpected core %q", c.Name)
	}
	if content == "" {
		return // CI: the core loads and reports its identity; no content is available there
	}
	audio := 0
	c.SetAudioSink(func(s []int16) { audio += len(s) / 2 })
	if err := c.Load(content); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 300; i++ {
		c.Run()
	}
	f, seq := c.Frame()
	if f.W != 256 || f.H < 224 || seq == 0 || audio == 0 {
		t.Fatalf("frame %dx%d seq=%d audio=%d", f.W, f.H, seq, audio)
	}
	if c.AV.SampleRate < 30000 {
		t.Fatalf("sample rate %v", c.AV.SampleRate)
	}
}
