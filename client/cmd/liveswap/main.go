// Command liveswap checks whether the BS-X notices a broadcast replaced while it runs: it builds town A at -at1,
// boots it, and at frame -swap replaces the broadcast files with town B (built at -at2, next revision) without a
// reset (with livetown.Swap, or -raw renames), screenshotting the home menu's Receive Program list before and after.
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

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/livetown"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

var names = map[string]int{"B": 0, "Y": 1, "SELECT": 2, "START": 3, "UP": 4, "DOWN": 5, "LEFT": 6, "RIGHT": 7, "A": 8, "X": 9, "L": 10, "R": 11}

func build(base, roms, system, lang, at, dir string, rev byte) *bsx.Broadcast {
	t, err := time.Parse("2006-01-02T15:04", at)
	if err != nil {
		panic(err)
	}
	d, err := station.LoadWith(base, t, true, station.Options{Lang: lang, SystemDir: system})
	if err != nil {
		panic(err)
	}
	ix := scan.NewIndex("")
	ix.Scan([]string{roms})
	b, err := town.Build(d, ix, system, lang, time.Local)
	if err != nil {
		panic(err)
	}
	b.ExportID = rev
	if _, err := bsx.Export(b, dir); err != nil {
		panic(err)
	}
	fmt.Println("town", dir, "rev", rev)
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			fmt.Printf("  %-18s %-22s athome=%v\n", fo.Name, f.Name, f.AtHome)
		}
	}
	return b
}

func main() {
	core := flag.String("core", "", "libretro core")
	system := flag.String("system", "", "system dir with BS-X.bin")
	roms := flag.String("roms", "", "ROM folder")
	base := flag.String("base", "", "station API folder")
	lang := flag.String("lang", "en", "language")
	at1 := flag.String("at1", "", "UTC time of town A")
	at2 := flag.String("at2", "", "UTC time of town B")
	rev1 := flag.Int("rev1", 1, "directory revision of town A (255 tests the wraparound to 0)")
	rev2 := flag.Int("rev2", 2, "directory revision of town B")
	work := flag.String("work", "", "work folder")
	swap := flag.Int("swap", -1, "frame at which town B replaces town A (-1 = never)")
	keys := flag.String("keys", "", "frame:BUTTON[/hold],...")
	shots := flag.String("shots", "", "frames to screenshot")
	frames := flag.Int("frames", 8000, "frames")
	raw := flag.Bool("raw", false, "swap with two plain renames and -rev2 instead of livetown.Swap")
	srm := flag.String("srm", "", "start from a copy of this BS-X SRAM (a registered player skips the name entry)")
	flag.Parse()
	live := filepath.Join(*work, "town")
	next := filepath.Join(*work, "townB")
	_ = os.RemoveAll(*work)
	a := build(*base, *roms, *system, *lang, *at1, live, byte(*rev1))
	_ = livetown.Stamp(live, a)
	revPath := filepath.Join(*work, "town-revision")
	_ = os.WriteFile(revPath, []byte{byte(*rev1)}, 0o644)
	nextB := build(*base, *roms, *system, *lang, *at2, next, byte(*rev2))
	bios, _ := os.ReadFile(filepath.Join(*system, "BS-X.bin"))
	content := filepath.Join(live, "BS-X Town.sfc")
	_ = os.WriteFile(content, bios, 0o644)
	_ = os.WriteFile(filepath.Join(next, "BS-X Town.sfc"), bios, 0o644)
	if *srm != "" {
		b, err := os.ReadFile(*srm)
		if err != nil {
			panic(err)
		}
		_ = os.WriteFile(filepath.Join(*work, "BS-X Town.srm"), b, 0o644)
	}
	c, err := libretro.Open(*core, *system, *work)
	if err != nil {
		panic(err)
	}
	defer c.Close()
	if err := c.LoadBSX(content, filepath.Join(*work, "probe.bs")); err != nil {
		panic(err)
	}
	press, hold := map[int]int{}, map[int]int{}
	for _, k := range strings.Split(*keys, ",") {
		if k == "" {
			continue
		}
		p := strings.SplitN(k, ":", 2)
		n, _ := strconv.Atoi(p[0])
		btn, h, _ := strings.Cut(p[1], "/")
		press[n], hold[n] = names[strings.ToUpper(btn)], 6
		if v, err := strconv.Atoi(h); err == nil {
			hold[n] = v
		}
	}
	want := map[int]bool{}
	for _, s := range strings.Split(*shots, ",") {
		if n, err := strconv.Atoi(s); err == nil {
			want[n] = true
		}
	}
	held := map[int]int{}
	for i := 0; i <= *frames; i++ {
		if i == *swap && !*raw {
			g, changed, err := livetown.Swap(nextB, live, bios, revPath)
			fmt.Println("livetown.Swap at frame", i, "revision", g.Revision, "changed", changed, "err", err)
		}
		if i == *swap && *raw {
			old := filepath.Join(*work, "townA")
			if err := os.Rename(live, old); err != nil {
				panic(err)
			}
			if err := os.Rename(next, live); err != nil {
				panic(err)
			}
			fmt.Println("swapped at frame", i)
		}
		if b, ok := press[i]; ok {
			c.SetButton(b, true)
			held[b] = i + hold[i]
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
			fh, _ := os.Create(filepath.Join(*work, fmt.Sprintf("f%05d.png", i)))
			_ = png.Encode(fh, img)
			fh.Close()
		}
	}
}
