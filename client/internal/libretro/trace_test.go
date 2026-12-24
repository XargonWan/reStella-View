package libretro

import (
	"os"
	"testing"
)

// With the RetroXR/snes9x fork (retro_restella_trace_*) and a BIOS, ROM reads are traced:
//
//	RESTELLA_TEST_TRACE_CORE=/path/fork.so RESTELLA_TEST_SYSTEM=dir RESTELLA_TEST_CONTENT=BS-X.bin go test ./internal/libretro
func TestRealCoreTraceAndSavestate(t *testing.T) {
	core, sys, content := os.Getenv("RESTELLA_TEST_TRACE_CORE"), os.Getenv("RESTELLA_TEST_SYSTEM"), os.Getenv("RESTELLA_TEST_CONTENT")
	if core == "" || content == "" {
		t.Skip("no local fork core/content configured")
	}
	c, err := Open(core, sys, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Load(content); err != nil {
		t.Fatal(err)
	}
	if err := c.TraceSet(0, 0xFFFFFF, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		c.Run()
	}
	recs, _, err := c.TraceTake()
	if err != nil || len(recs) == 0 {
		t.Fatalf("no trace records (%v)", err)
	}
	if err := c.TraceSet(0, 0, false); err != nil {
		t.Fatal(err)
	}
	if st, err := c.Serialize(); err != nil || len(st) < 0x10000 {
		t.Fatalf("savestate %d bytes, %v", len(st), err)
	}
}
