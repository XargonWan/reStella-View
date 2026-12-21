// Command probe drives the real BS-X BIOS in Snes9x through the town the client builds, pressing keys at set frames
// and saving screenshots. It is a developer tool for checking what the BIOS does with an exported broadcast.
//
//	probe -core X -system DIR -roms DIR -keys "600:A,660:DOWN" -shots "700,900" -out shots/ -frames 1200
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

var names = map[string]int{"B": libretro.BtnB, "Y": libretro.BtnY, "SELECT": libretro.BtnSelect, "START": libretro.BtnStart,
	"UP": libretro.BtnUp, "DOWN": libretro.BtnDown, "LEFT": libretro.BtnLeft, "RIGHT": libretro.BtnRight, "A": libretro.BtnA, "X": libretro.BtnX}

func main() {
	core := flag.String("core", "", "libretro core")
	system := flag.String("system", "", "system dir with BS-X.bin")
	roms := flag.String("roms", "", "folder with the Satellaview ROMs")
	keys := flag.String("keys", "", "frame:BUTTON[/hold],... (a press is held 6 frames unless /hold says more)")
	shots := flag.String("shots", "", "frames to screenshot, comma separated")
	out := flag.String("out", ".", "screenshot folder")
	frames := flag.Int("frames", 1200, "frames to run")
	at := flag.String("at", "", "pretend it is this UTC time (2006-01-02T15:04)")
	packIn := flag.String("pack", "", "start from a copy of this Memory Pack image instead of a blank one")
	townDir := flag.String("town", "", "use this ready-made town folder (BS-X Town.sfc + BSX*.bin, e.g. from the SatellaWave harness) instead of building one")
	base := flag.String("base", config.DefaultBaseURL, "station API (URL or a local build/site/api/v1 folder)")
	lang := flag.String("lang", "en", "client language (ja selects the Japan schedule in auto)")
	npcs := flag.String("npcs", "", "force these resident IDs (comma separated) into the town instead of the scheduled ones")
	flag.Parse()
	now := time.Now().UTC()
	if *at != "" {
		t, err := time.Parse("2006-01-02T15:04", *at)
		if err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
		now = t
	}
	if *townDir != "" {
		runCore(*core, *system, filepath.Join(*townDir, "BS-X Town.sfc"), *keys, *shots, *out, *frames, *packIn)
		return
	}
	d, err := station.LoadWith(*base, now, true, station.Options{Lang: *lang, SystemDir: *system})
	if err != nil {
		fmt.Println("station:", err)
		os.Exit(2)
	}
	if *npcs != "" {
		st := d.CurrentTown()
		st.Start, st.End = now.Add(-time.Hour).Format(time.RFC3339), now.Add(time.Hour).Format(time.RFC3339)
		st.NPCs = nil
		for _, v := range strings.Split(*npcs, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				st.NPCs = append(st.NPCs, n)
			}
		}
		d.Town = []station.TownState{st}
	}
	ix := scan.NewIndex("")
	ix.Scan([]string{*roms})
	path, err := town.Prepare(d, ix, *system, *lang)
	if err != nil {
		fmt.Println("prepare:", err)
		os.Exit(2)
	}
	b, _ := town.Build(d, ix, *system, *lang, time.Local)
	for _, fo := range b.Folders {
		if fo.Type == 1 {
			fmt.Printf("  npc %-3d %-18s %q\n", fo.ID, fo.Name, fo.Message)
		}
		for _, f := range fo.Files {
			fmt.Printf("  %-18s %-22s %02d-%02d %02d:%02d-%02d:%02d athome=%v\n", fo.Name, f.Name, f.Month, f.Day, f.StartH, f.StartM, f.EndH, f.EndM, f.AtHome)
		}
	}
	runCore(*core, *system, path, *keys, *shots, *out, *frames, *packIn)
}

func runCore(core, system, path, keys, shots, out string, frames int, packIn string) {
	c, err := libretro.Open(core, system, os.TempDir())
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(2)
	}
	defer c.Close()
	saves, _ := os.MkdirTemp("", "probe-saves")
	defer os.RemoveAll(saves)
	if packIn != "" {
		b, rerr := os.ReadFile(packIn)
		if rerr != nil {
			fmt.Println("pack:", rerr)
			os.Exit(2)
		}
		_ = os.WriteFile(filepath.Join(saves, "probe.bs"), b, 0o644)
	}
	if err = c.LoadBSX(path, filepath.Join(saves, "probe.bs")); err != nil {
		fmt.Println("bsx subsystem load failed, plain load:", err)
		err = c.Load(path)
	}
	if err != nil {
		fmt.Println("load:", err)
		os.Exit(3)
	}
	press := map[int]int{}
	holdFor := map[int]int{}
	for _, k := range strings.Split(keys, ",") {
		if k == "" {
			continue
		}
		p := strings.SplitN(k, ":", 2)
		n, _ := strconv.Atoi(p[0])
		btn, hold, _ := strings.Cut(p[1], "/") // BUTTON[/frames]: hold longer than the default 6 frames
		press[n] = names[strings.ToUpper(btn)]
		holdFor[n] = 6
		if h, err := strconv.Atoi(hold); err == nil && h > 0 {
			holdFor[n] = h
		}
		if _, ok := names[strings.ToUpper(btn)]; !ok {
			fmt.Println("unknown key", p[1])
			os.Exit(2)
		}
	}
	want := map[int]bool{}
	for _, s := range strings.Split(shots, ",") {
		if n, err := strconv.Atoi(s); err == nil {
			want[n] = true
		}
	}
	_ = os.MkdirAll(out, 0o755)
	held := map[int]int{} // button -> frame to release
	for i := 0; i <= frames; i++ {
		if b, ok := press[i]; ok {
			c.SetButton(b, true)
			held[b] = i + holdFor[i]
		}
		for b, until := range held {
			if i >= until {
				c.SetButton(b, false)
				delete(held, b)
			}
		}
		c.Run()
		if want[i] {
			f, _ := c.Frame()
			img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
			copy(img.Pix, f.Pix)
			fh, _ := os.Create(filepath.Join(out, fmt.Sprintf("f%05d.png", i)))
			_ = png.Encode(fh, img)
			fh.Close()
		}
	}
}
