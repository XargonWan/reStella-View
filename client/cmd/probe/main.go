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
	keys := flag.String("keys", "", "frame:BUTTON,... (each press is held 6 frames)")
	shots := flag.String("shots", "", "frames to screenshot, comma separated")
	out := flag.String("out", ".", "screenshot folder")
	frames := flag.Int("frames", 1200, "frames to run")
	at := flag.String("at", "", "pretend it is this UTC time (2006-01-02T15:04)")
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
	d, err := station.LoadWith(config.DefaultBaseURL, now, true, station.Options{Lang: "en", SystemDir: *system})
	if err != nil {
		fmt.Println("station:", err)
		os.Exit(2)
	}
	ix := scan.NewIndex("")
	ix.Scan([]string{*roms})
	path, err := town.Prepare(d, ix, *system, "en")
	if err != nil {
		fmt.Println("prepare:", err)
		os.Exit(2)
	}
	b, _ := town.Build(d, ix, *system, "en", time.Local)
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			fmt.Printf("  %-18s %-22s %02d-%02d %02d:%02d-%02d:%02d athome=%v\n", fo.Name, f.Name, f.Month, f.Day, f.StartH, f.StartM, f.EndH, f.EndM, f.AtHome)
		}
	}
	c, err := libretro.Open(*core, *system, os.TempDir())
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(2)
	}
	defer c.Close()
	saves, _ := os.MkdirTemp("", "probe-saves")
	defer os.RemoveAll(saves)
	if err = c.LoadBSX(path, filepath.Join(saves, "probe.bs")); err != nil {
		fmt.Println("bsx subsystem load failed, plain load:", err)
		err = c.Load(path)
	}
	if err != nil {
		fmt.Println("load:", err)
		os.Exit(3)
	}
	press := map[int]int{}
	for _, k := range strings.Split(*keys, ",") {
		if k == "" {
			continue
		}
		p := strings.SplitN(k, ":", 2)
		n, _ := strconv.Atoi(p[0])
		press[n] = names[strings.ToUpper(p[1])]
		if _, ok := names[strings.ToUpper(p[1])]; !ok {
			fmt.Println("unknown key", p[1])
			os.Exit(2)
		}
	}
	want := map[int]bool{}
	for _, s := range strings.Split(*shots, ",") {
		if n, err := strconv.Atoi(s); err == nil {
			want[n] = true
		}
	}
	_ = os.MkdirAll(*out, 0o755)
	held := map[int]int{} // button -> frame to release
	for i := 0; i <= *frames; i++ {
		if b, ok := press[i]; ok {
			c.SetButton(b, true)
			held[b] = i + 6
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
			fh, _ := os.Create(filepath.Join(*out, fmt.Sprintf("f%05d.png", i)))
			_ = png.Encode(fh, img)
			fh.Close()
		}
	}
}
