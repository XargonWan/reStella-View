package resolve

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// TestRealMSUPack is an integration check on the user's own files; it runs only when pointed at them:
//
//	RESTELLA_REAL_PACK=<folder of one MSU-1 pack> RESTELLA_REAL_MANIFEST=station/catalog/tr_x.json \
//	RESTELLA_CORE=<snes9x_libretro.so> RESTELLA_SYSTEM=<folder with BS-X.bin> go test ./internal/resolve -run RealMSUPack -v
func TestRealMSUPack(t *testing.T) {
	pack, mf, corePath, sys := os.Getenv("RESTELLA_REAL_PACK"), os.Getenv("RESTELLA_REAL_MANIFEST"), os.Getenv("RESTELLA_CORE"), os.Getenv("RESTELLA_SYSTEM")
	if pack == "" || mf == "" || corePath == "" {
		t.Skip("set RESTELLA_REAL_PACK, RESTELLA_REAL_MANIFEST and RESTELLA_CORE to run on real files")
	}
	t.Setenv("RESTELLA_DATA_DIR", t.TempDir())
	var m station.Manifest
	b, err := os.ReadFile(mf)
	if err != nil || json.Unmarshal(b, &m) != nil {
		t.Fatalf("manifest: %v", err)
	}
	ix := scan.NewIndex("")
	ix.Scan([]string{pack})
	r := Check(m, ix, sys)
	t.Logf("status=%v companions=%d audio-missing=%d", r.Status, len(r.Companions), len(r.AudioMissing))
	if r.Status != Ready || len(r.AudioMissing) != 0 {
		t.Fatalf("the real pack must resolve completely: %+v", r.AudioMissing)
	}
	path, err := Launchable(m, r)
	if err != nil {
		t.Fatal(err)
	}
	peak := func(content string) (int, int) {
		c, err := libretro.Open(corePath, sys, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		peak, frames := 0, 0
		c.SetAudioSink(func(s []int16) {
			frames += len(s) / 2
			for _, v := range s {
				if int(v) > peak {
					peak = int(v)
				} else if -int(v) > peak {
					peak = -int(v)
				}
			}
		})
		if err := c.Load(content); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 1800; i++ {
			c.Run()
		}
		return peak, frames
	}
	withPeak, n := peak(path)
	// The same ROM alone in an empty folder: no .msu, no .pcm.
	lone := filepath.Join(t.TempDir(), filepath.Base(path))
	rom, _ := filepath.EvalSymlinks(path)
	data, _ := os.ReadFile(rom)
	_ = os.WriteFile(lone, data, 0o644)
	alonePeak, _ := peak(lone)
	t.Logf("audio frames=%d peak with the pack=%d, ROM alone=%d", n, withPeak, alonePeak)
	if withPeak <= alonePeak {
		t.Errorf("the MSU-1 tracks must change what the core plays (with=%d alone=%d)", withPeak, alonePeak)
	}
}
