package main

import "github.com/XargonWan/reStella-View/client/internal/libretro"

// Developer-tool hooks: each feature file (oam.go, mouse.go, trace.go) registers its flags and
// per-frame work in init(), so runCore stays one loop.
var (
	startHooks  []func(c *libretro.Core)
	beforeHooks []func(c *libretro.Core, frame int, out string)
	afterHooks  []func(c *libretro.Core, frame int, out string, shot bool)
	// buttonHooks handle pseudo buttons of -keys that are not on the joypad (e.g. MLEFT).
	buttonHooks = map[int]func(c *libretro.Core, down bool){}
)

// setButton routes a -keys button to its hook or to the joypad.
func setButton(c *libretro.Core, b int, down bool) {
	if h, ok := buttonHooks[b]; ok {
		h(c, down)
		return
	}
	c.SetButton(b, down)
}
