package libretro

import (
	"os"
	"path/filepath"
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

// Two sessions with the RetroXR/snes9x core: a byte written into the Memory Pack must survive a restart.
//
//	RESTELLA_TEST_CORE=... RESTELLA_TEST_SYSTEM=/dir/with/BS-X.bin RESTELLA_TEST_BSX_SHELL=/path/BS-X.bin go test ./internal/libretro
func TestBSXPackPersists(t *testing.T) {
	core, sys, shell := os.Getenv("RESTELLA_TEST_CORE"), os.Getenv("RESTELLA_TEST_SYSTEM"), os.Getenv("RESTELLA_TEST_BSX_SHELL")
	if core == "" || shell == "" {
		t.Skip("no local fork core / BS-X shell configured")
	}
	saves := t.TempDir()
	pack := filepath.Join(saves, "t.bs")
	run := func(write bool) byte {
		c, err := Open(core, sys, saves)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if err := c.LoadBSX(shell, pack); err != nil {
			t.Fatal(err)
		}
		if !c.HasPack() {
			t.Fatal("core does not expose the Memory Pack (not the RetroXR fork?)")
		}
		for i := 0; i < 120; i++ {
			c.Run()
		}
		mem := c.region(memoryBSXPack)
		if write {
			mem[0x80000] = 0x5A
			return 0
		}
		return mem[0x80000]
	}
	run(true)
	if st, err := os.Stat(pack); err != nil || st.Size() != PackSize {
		t.Fatalf("pack file: %v %v", st, err)
	}
	if got := run(false); got != 0x5A {
		t.Fatalf("pack byte after restart = %#x, want 0x5a", got)
	}
}

func TestPackUsableMatchesWhatTheBIOSAccepts(t *testing.T) {
	if !PackUsable(blankPack()) {
		t.Fatal("the blank pack the client creates must be usable")
	}
	erased := make([]byte, PackSize)
	for i := range erased {
		erased[i] = 0xFF
	}
	if PackUsable(erased) {
		t.Fatal("a pack with its header block erased gives Error 08 in the BIOS (checked with the real BIOS)")
	}
	if PackUsable(make([]byte, 100)) {
		t.Fatal("wrong size")
	}
	hi := make([]byte, PackSize)
	copy(hi[0xFFC0:], blankPack()[0x7FC0:0x7FC0+0x20])
	if !PackUsable(hi) {
		t.Fatal("a HiROM header counts too")
	}
}

func TestLoadBSXSetsAsideAPackWithoutHeader(t *testing.T) {
	core, sys, shell := os.Getenv("RESTELLA_TEST_CORE"), os.Getenv("RESTELLA_TEST_SYSTEM"), os.Getenv("RESTELLA_TEST_BSX_SHELL")
	if core == "" || shell == "" {
		t.Skip("no local fork core / BS-X shell configured")
	}
	saves := t.TempDir()
	pack := filepath.Join(saves, "t.bs")
	bad := make([]byte, PackSize)
	for i := range bad {
		bad[i] = 0xFF
	}
	bad[0x8000] = 0x42 // stands for a half-written program
	if err := os.WriteFile(pack, bad, 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Open(core, sys, saves)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.LoadBSX(shell, pack); err != nil {
		t.Fatal(err)
	}
	if c.PackRepaired == "" {
		t.Fatal("the unusable pack was not set aside")
	}
	kept, err := os.ReadFile(c.PackRepaired)
	if err != nil || kept[0x8000] != 0x42 {
		t.Fatal("the old pack must be kept, not deleted")
	}
	now, _ := os.ReadFile(pack)
	if !PackUsable(now) {
		t.Fatal("the new pack must be usable")
	}
}
