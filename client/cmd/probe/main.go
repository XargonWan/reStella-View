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

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
)

var names = map[string]int{"B": libretro.BtnB, "Y": libretro.BtnY, "SELECT": libretro.BtnSelect, "START": libretro.BtnStart,
	"UP": libretro.BtnUp, "DOWN": libretro.BtnDown, "LEFT": libretro.BtnLeft, "RIGHT": libretro.BtnRight, "A": libretro.BtnA, "X": libretro.BtnX,
	"L": libretro.BtnL, "R": libretro.BtnR}

func main() {
	core := flag.String("core", "", "libretro core")
	system := flag.String("system", "", "system dir with BS-X.bin")
	roms := flag.String("roms", "", "folder with the Satellaview ROMs")
	keys := flag.String("keys", "", "frame:BUTTON[/hold],... (a press is held 6 frames unless /hold says more); @FILE reads the list from a file")
	shots := flag.String("shots", "", "frames to screenshot, comma separated")
	out := flag.String("out", ".", "screenshot folder")
	frames := flag.Int("frames", 1200, "frames to run")
	at := flag.String("at", "", "pretend it is this UTC time (2006-01-02T15:04)")
	packIn := flag.String("pack", "", "start from a copy of this Memory Pack image instead of a blank one")
	townDir := flag.String("town", "", "use this ready-made town folder (BS-X Town.sfc + BSX*.bin, e.g. from the SatellaWave harness) instead of building one")
	base := flag.String("base", config.DefaultBaseURL, "station API (URL or a local build/site/api/v1 folder)")
	lang := flag.String("lang", "en", "client language (ja selects the Japan schedule in auto)")
	flag.BoolVar(&dumpMem, "dump", false, "also save WRAM and VRAM (f<frame>.wram/.vram) at every screenshot frame")
	npcs := flag.String("npcs", "", "force these resident IDs (comma separated) into the town instead of the scheduled ones")
	srmIn := flag.String("srm", "", "start from a copy of this 32 KiB BS-X SRAM (.srm) instead of a blank one")
	watch := flag.Bool("watch", false, "print the frame and value whenever the BS-X SRAM money field ($10:501E, 6 bytes) or the Mr. Money flags change")
	allHome := flag.Bool("athome", false, "list every exported file in the home Receive Program menu (also SoundLink ones), for scripted downloads")
	rawFlags := flag.String("flags", "", "raise these raw town-status NPC/event flags (SatellaWave checklist index, 0-63, comma separated) without a resident folder, e.g. 46 Fisher Take, 56-58 Mr. Money")
	peek := flag.String("peek", "", "print the frame and value whenever these WRAM bytes change (hex offsets into the 128 KiB WRAM, comma separated; 1FFFF = $7F:FFFF)")
	poke := flag.String("poke", "", "TEST ONLY: write WRAM bytes at a frame, frame:HEXOFFSET=HEXVALUE,... (e.g. to give a game a non-zero score before it pays GIGA); frame:sHEXOFFSET=HEXVALUE writes the BS-X SRAM instead")
	season := flag.Int("season", -1, "TEST ONLY: force the town-status season (0 none, 1 spring .. 4 winter, SatellaWave numbering)")
	apu := flag.Int("apu", -1, "TEST ONLY: force the town-status APU setup (0-3)")
	radio := flag.Int("radio", -1, "TEST ONLY: force the town-status radio setup (0-3)")
	keep := flag.String("keep", "", "write the final Memory Pack (probe.bs) and SRAM (probe.srm) to this folder")
	shop := flag.String("shop", "", "TEST ONLY: add a broadcast shop folder, KIND:ID:Name=price;Name=price (KIND building|npc, ID SatellaWave building/people index), replacing any folder of that kind and id")
	extended := flag.Bool("extended", false, "list standalone games as Extended Broadcast markers and stop at the first marker that starts (see extended.go)")
	launch := flag.Int("launch", 0, "with -extended: run the chosen standalone game for this many frames, then boot the town again")
	ruler := flag.String("ruler", "", "TEST ONLY: write this raw message (\\n = new line, no wrapping) into every building folder, to measure the BIOS text boxes")
	rulerName := flag.String("ruler-name", "", "TEST ONLY: give every building folder this raw name")
	titleDesc := flag.String("title-desc", "", "TEST ONLY: describe every file of the building folders as \"Now on air: TITLE!\" through the town's own fitting (FitDesc + MarginBox), to check a long title in the real BIOS")
	rulerDesc := flag.String("ruler-desc", "", "TEST ONLY: write this raw description (\\n = new line) into every file of the building folders")
	flag.Parse()
	saveIn, saveOut, watchMoney = *srmIn, *keep, *watch
	for _, v := range strings.Split(*poke, ",") {
		var f, a, b int
		if n, _ := fmt.Sscanf(v, "%d:s%x=%x", &f, &a, &b); n == 3 {
			pokes = append(pokes, [3]int{f, a | sramPoke, b}) // s prefix: BS-X SRAM instead of WRAM
		} else if n, _ := fmt.Sscanf(v, "%d:%x=%x", &f, &a, &b); n == 3 {
			pokes = append(pokes, [3]int{f, a, b})
		}
	}
	for _, v := range strings.Split(*peek, ",") {
		if n, err := strconv.ParseUint(strings.TrimSpace(v), 16, 32); err == nil {
			peekAt = append(peekAt, int(n))
		}
	}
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
	path, built, err := town.PrepareBroadcastWith(d, ix, *system, *lang, town.Options{Extended: *extended})
	if err != nil {
		fmt.Println("prepare:", err)
		os.Exit(2)
	}
	for _, v := range strings.Split(*rawFlags, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= 0 && n < 64 {
			built.TownNPC[n] = true
		}
	}
	if *season >= 0 {
		built.TownSeason = byte(*season)
	}
	if *apu >= 0 {
		built.TownApu = byte(*apu)
	}
	if *radio >= 0 {
		built.TownRadio = byte(*radio)
	}
	if *season >= 0 || *apu >= 0 || *radio >= 0 {
		fmt.Printf("  town status: season %d apu %d radio %d\n", built.TownSeason, built.TownApu, built.TownRadio)
	}
	if *shop != "" {
		fo, err := shopFolder(*shop)
		if err != nil {
			fmt.Println("shop:", err)
			os.Exit(2)
		}
		kept := built.Folders[:0]
		for _, f := range built.Folders {
			if f.Type != fo.Type || f.ID != fo.ID {
				kept = append(kept, f)
			}
		}
		built.Folders = append(kept, fo)
		if fo.Type == 1 {
			built.TownNPC[fo.ID] = true
		}
		fmt.Printf("  shop %s id %d with %d broadcast items\n", map[byte]string{0: "building", 1: "npc"}[fo.Type], fo.ID, len(fo.Items))
	}
	if *ruler != "" || *rulerName != "" || *rulerDesc != "" || *titleDesc != "" {
		for _, fo := range built.Folders {
			if fo.Type == 0 && len(fo.Items) == 0 {
				if *ruler != "" {
					fo.Message = strings.ReplaceAll(*ruler, `\n`, "\n") // raw: no Margin, to measure the BIOS box
				}
				if *rulerName != "" {
					fo.Name = *rulerName
				}
				for _, f := range fo.Files {
					if *titleDesc != "" {
						f.Desc = bsx.MarginBox(town.FitDesc("Now on air: "+*titleDesc+"!", *titleDesc), 254, bsx.DescWidth, bsx.BoxLines)
					}
					if *rulerDesc != "" {
						f.Desc = strings.ReplaceAll(*rulerDesc, `\n`, "\n")
					}
				}
			}
		}
	}
	if *allHome || *rawFlags != "" || *shop != "" || *season >= 0 || *apu >= 0 || *radio >= 0 || *ruler != "" || *rulerName != "" || *rulerDesc != "" || *titleDesc != "" {
		for _, fo := range built.Folders {
			for i := range fo.Files {
				fo.Files[i].AtHome = fo.Files[i].AtHome || *allHome
			}
		}
		if _, err = bsx.Export(built, filepath.Dir(path)); err != nil {
			fmt.Println("export:", err)
			os.Exit(2)
		}
	}
	b := built
	for _, fo := range b.Folders {
		if fo.Type == 1 {
			fmt.Printf("  npc %-3d %-18s %q\n", fo.ID, fo.Name, fo.Message)
		}
		for _, f := range fo.Files {
			marker := ""
			if f.Marker != nil {
				marker = " marker=" + f.Marker.ContentID
			}
			fmt.Printf("  %-18s %-22s %02d-%02d %02d:%02d-%02d:%02d athome=%v%s\n", fo.Name, f.Name, f.Month, f.Day, f.StartH, f.StartM, f.EndH, f.EndM, f.AtHome, marker)
		}
	}
	if p := d.PlazaOnAir(d.Now); p != nil {
		fmt.Printf("  plaza %s (event %s, %s - %s, reconstructed) exported\n", p.ID, p.EventID, p.StartS, p.EndS)
	} else {
		fmt.Println("  no plaza on air")
	}
	if *extended {
		afterFrame = extendedHook(built)
		if *launch > 0 && saveOut == "" {
			saveOut, _ = os.MkdirTemp("", "probe-keep") // the return to town boots from what this session saves
		}
	}
	runCore(*core, *system, path, *keys, *shots, *out, *frames, *packIn)
	launchChosen(d, ix, *core, *system, *lang, *out, *launch)
}

// shopFolder parses -shop KIND:ID:Name=price;Name=price into a shop folder (purpose 1).
func shopFolder(spec string) (*bsx.Folder, error) {
	p := strings.SplitN(spec, ":", 3)
	if len(p) < 2 || (p[0] != "building" && p[0] != "npc") {
		return nil, fmt.Errorf("want KIND:ID[:items], KIND building or npc: %q", spec)
	}
	id, err := strconv.Atoi(p[1])
	if err != nil || id < 0 || id > 63 {
		return nil, fmt.Errorf("bad id %q", p[1])
	}
	fo := &bsx.Folder{Name: "Probe Shop", Message: "Probe shop.", Purpose: 1, ID: byte(id)}
	if p[0] == "npc" {
		fo.Type = 1
	}
	if len(p) == 3 {
		for n, it := range strings.Split(p[2], ";") {
			name, price, _ := strings.Cut(it, "=")
			v, _ := strconv.ParseUint(price, 10, 64)
			fo.Items = append(fo.Items, bsx.Item{ID: byte(200 + n), Name: name, Desc: "Probe item.", Usage: "Probe item used.", Price: v})
		}
	}
	return fo, nil
}

// dumpMem saves the core's WRAM/VRAM next to each screenshot (-dump).
var dumpMem bool

// saveIn/saveOut are the -srm and -keep flags.
var saveIn, saveOut string

// watchMoney is the -watch flag.
var watchMoney bool

// peekAt are the -peek WRAM offsets.
var peekAt []int

// pokes are the -poke writes: frame, WRAM offset (or SRAM offset | sramPoke), value.
var pokes [][3]int

const sramPoke = 1 << 30

func runCore(core, system, path, keys, shots, out string, frames int, packIn string) {
	c, err := libretro.Open(core, system, os.TempDir())
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(2)
	}
	closed := false
	defer func() {
		if !closed {
			c.Close()
		}
	}()
	saves, _ := os.MkdirTemp("", "probe-saves")
	defer os.RemoveAll(saves)
	c.SaveDir = saves
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if saveIn != "" {
		b, rerr := os.ReadFile(saveIn)
		if rerr != nil {
			fmt.Println("srm:", rerr)
			os.Exit(2)
		}
		_ = os.WriteFile(filepath.Join(saves, base+".srm"), b, 0o644)
	}
	if saveOut != "" {
		// Close saves SRAM and pack; copy them out afterwards (deferred calls run last-in first-out).
		defer func() {
			c.Close()
			closed = true
			_ = os.MkdirAll(saveOut, 0o755)
			for src, dst := range map[string]string{"probe.bs": "probe.bs", base + ".srm": "probe.srm"} {
				if b, rerr := os.ReadFile(filepath.Join(saves, src)); rerr == nil {
					_ = os.WriteFile(filepath.Join(saveOut, dst), b, 0o644)
				}
			}
		}()
	}
	if packIn != "" {
		b, rerr := os.ReadFile(packIn)
		if rerr != nil {
			fmt.Println("pack:", rerr)
			os.Exit(2)
		}
		// A program smaller than the 1 MiB pack (e.g. a 512 KiB BS dump) fills the rest as erased flash; LoadBSX
		// would otherwise replace the short image with a blank pack and the BIOS would find nothing to load.
		for len(b) < libretro.PackSize {
			b = append(b, 0xFF)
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
	for _, h := range startHooks {
		h(c)
	}
	if strings.HasPrefix(keys, "@") { // @FILE: read the key list from a file (long scripted sessions)
		b, rerr := os.ReadFile(keys[1:])
		if rerr != nil {
			fmt.Println("keys:", rerr)
			os.Exit(2)
		}
		keys = strings.TrimSpace(string(b))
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
	lastWatch := ""
	lastPeek := map[int]byte{}
	held := map[int]int{} // button -> frame to release
	for i := 0; i <= frames; i++ {
		for _, h := range beforeHooks {
			h(c, i, out)
		}
		if b, ok := press[i]; ok {
			setButton(c, b, true)
			held[b] = i + holdFor[i]
		}
		for b, until := range held {
			if i >= until {
				setButton(c, b, false)
				delete(held, b)
			}
		}
		for _, p := range pokes {
			region, name, at := uint32(2), "wram", p[1]
			if at&sramPoke != 0 {
				region, name, at = 0, "sram", at&^sramPoke
			}
			if mem := c.Region(region); p[0] == i && at < len(mem) {
				mem[at] = byte(p[2])
				fmt.Printf("frame %d poke %s %05X = %02X\n", i, name, at, p[2])
			}
		}
		c.Run()
		if afterFrame != nil && afterFrame(c, i) {
			break
		}
		if len(peekAt) > 0 {
			if wr := c.Region(2); wr != nil {
				for _, a := range peekAt {
					if a < len(wr) && (i == 0 || wr[a] != lastPeek[a]) {
						fmt.Printf("frame %d wram %05X = %02X\n", i, a, wr[a])
						lastPeek[a] = wr[a]
					}
				}
			}
		}
		if watchMoney {
			if sr := c.Region(0); len(sr) >= 0x974 {
				cur := string(sr[0x1E:0x24]) + string(sr[0x970:0x974]) + string(sr[0x24:0x26]) + string(sr[0x95A:0x968])
				if cur != lastWatch {
					lastWatch = cur
					m := uint64(0)
					for k := 5; k >= 0; k-- {
						m = m<<8 | uint64(sr[0x1E+k])
					}
					n := int(sr[0x24])
					if n > 17 {
						n = 17
					}
					fmt.Printf("frame %d money %d flags970 % x items %d [% x] counters95A % x\n", i, m, sr[0x970:0x974], sr[0x24], sr[0x26:0x26+4*n], sr[0x95A:0x968])
				}
			}
		}
		for _, h := range afterHooks {
			h(c, i, out, want[i])
		}
		if want[i] {
			f, _ := c.Frame()
			img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
			copy(img.Pix, f.Pix)
			fh, _ := os.Create(filepath.Join(out, fmt.Sprintf("f%05d.png", i)))
			_ = png.Encode(fh, img)
			fh.Close()
			if dumpMem {
				for id, name := range map[uint32]string{2: "wram", 3: "vram"} {
					_ = os.WriteFile(filepath.Join(out, fmt.Sprintf("f%05d.%s", i, name)), c.Region(id), 0o644)
				}
			}
		}
	}
}
