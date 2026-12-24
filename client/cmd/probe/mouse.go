package main

// -mouse: a SNES mouse in port 1 (Mario Paint, Special Tee Shot); -move moves it, MLEFT/MRIGHT click.

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
)

// Pseudo button ids for the mouse in -keys.
const (
	btnMouseLeft  = 100
	btnMouseRight = 101
)

var (
	mouseOn    bool
	mouseSpec  string
	mouseMoves map[int][2]int // frame -> relative move
)

func init() {
	flag.BoolVar(&mouseOn, "mouse", false, "plug a SNES mouse into port 1 instead of the joypad; move it with -move, click with MLEFT/MRIGHT in -keys")
	flag.StringVar(&mouseSpec, "move", "", "with -mouse: relative moves frame:dx/dy,... (delivered 4 px per frame per axis)")
	names["MLEFT"], names["MRIGHT"] = btnMouseLeft, btnMouseRight
	buttonHooks[btnMouseLeft] = func(c *libretro.Core, down bool) { c.SetMouseButton(libretro.MouseLeft, down) }
	buttonHooks[btnMouseRight] = func(c *libretro.Core, down bool) { c.SetMouseButton(libretro.MouseRight, down) }
	startHooks = append(startHooks, func(c *libretro.Core) {
		var err error
		if mouseMoves, err = parseMouse(mouseSpec); err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
		if mouseOn {
			c.SetPortDevice(0, libretro.DeviceMouse)
		}
	})
	beforeHooks = append(beforeHooks, func(c *libretro.Core, i int, _ string) {
		if mv, ok := mouseMoves[i]; ok {
			c.MoveMouse(mv[0], mv[1])
		}
	})
}

// parseMouse reads "frame:dx/dy,..." (relative moves; several at one frame add up).
func parseMouse(spec string) (map[int][2]int, error) {
	out := map[int][2]int{}
	for _, m := range strings.Split(spec, ",") {
		if m == "" {
			continue
		}
		f, mv, ok := strings.Cut(m, ":")
		dx, dy, ok2 := strings.Cut(mv, "/")
		n, e1 := strconv.Atoi(f)
		x, e2 := strconv.Atoi(dx)
		y, e3 := strconv.Atoi(dy)
		if !ok || !ok2 || e1 != nil || e2 != nil || e3 != nil {
			return nil, fmt.Errorf("bad mouse move %q (want frame:dx/dy)", m)
		}
		out[n] = [2]int{out[n][0] + x, out[n][1] + y}
	}
	return out, nil
}
