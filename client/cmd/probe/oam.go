package main

// -oam: sprite dumps, so text drawn as sprites can be located (OAM and CGRAM come from a savestate).

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/snesstate"
)

var oamDump bool

func init() {
	flag.BoolVar(&oamDump, "oam", false, "also dump the sprites at every screenshot frame: f<frame>.oam.txt (visible sprites with tile ids per cell), .sprites.png, .objsheet.png (from a savestate)")
	afterHooks = append(afterHooks, func(c *libretro.Core, i int, out string, shot bool) {
		if shot && oamDump {
			if err := dumpOAM(c, filepath.Join(out, fmt.Sprintf("f%05d", i))); err != nil {
				fmt.Println("oam:", err)
			}
		}
	})
}

// dumpOAM writes <base>.oam.txt (visible sprites: index, position, size, tile ids per cell, palette),
// <base>.sprites.png (only the sprites, transparent background) and <base>.objsheet.png (all 512 sprite
// tiles, grey, 2x, tile t at column t%16 row t/16).
func dumpOAM(c *libretro.Core, base string) error {
	st, err := c.Serialize()
	if err != nil {
		return err
	}
	s, err := snesstate.Parse(st)
	if err != nil {
		return err
	}
	if err := os.WriteFile(base+".oam.txt", []byte(oamText(s)), 0o644); err != nil {
		return err
	}
	if err := writePNG(base+".sprites.png", s.Draw()); err != nil {
		return err
	}
	return writePNG(base+".objsheet.png", s.Sheet(-1, 2))
}

func oamText(s *snesstate.State) string {
	var b strings.Builder
	fmt.Fprintf(&b, "pc %06X obj_base %04X obj_gap %04X size_sel %d\n", s.PC, s.OBJBase, s.OBJGap, s.OBJSizeSel)
	fmt.Fprintf(&b, "bg_mode %d", s.BGMode)
	for i, g := range s.BGs {
		fmt.Fprintf(&b, " | bg%d map %04X char %04X size %d scroll %d,%d tile16 %v", i+1, g.MapBase, g.CharBase, g.MapSize, g.HOffset, g.VOffset, g.Tile16)
	}
	b.WriteString("\n")
	fmt.Fprintln(&b, "idx\tx\ty\tw\th\ttile\tpal\tprio\tflip\tcells")
	for _, o := range s.Sprites() {
		if !o.Visible() {
			continue
		}
		flip := map[[2]bool]string{{false, false}: "-", {true, false}: "h", {false, true}: "v", {true, true}: "hv"}[[2]bool{o.HFlip, o.VFlip}]
		var cells []string
		for cy := 0; cy < o.H/8; cy++ {
			var row []string
			for cx := 0; cx < o.W/8; cx++ {
				row = append(row, fmt.Sprintf("%03X", o.TileAt(cx, cy)))
			}
			cells = append(cells, strings.Join(row, " "))
		}
		fmt.Fprintf(&b, "%d\t%d\t%d\t%d\t%d\t%03X\t%d\t%d\t%s\t%s\n", o.Index, o.X, o.Y, o.W, o.H, o.Tile, o.Palette, o.Priority, flip, strings.Join(cells, " | "))
	}
	return b.String()
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
