package libretro

import "github.com/ebitengine/purego"

// SNES mouse for developer tools (cmd/probe -mouse): Mario Paint and Special Tee Shot need it.

// Libretro device ids for SetPortDevice.
const (
	DeviceJoypad = 1
	DeviceMouse  = 2
)

// Mouse button ids (RETRO_DEVICE_ID_MOUSE_LEFT/RIGHT).
const (
	MouseLeft  = 2
	MouseRight = 3
)

// SetPortDevice plugs a device (DeviceJoypad, DeviceMouse) into a controller port (0 = port 1).
func (c *Core) SetPortDevice(port, device uint32) {
	var fn func(uint32, uint32)
	purego.RegisterLibFunc(&fn, c.lib, "retro_set_controller_port_device")
	fn(port, device)
	if device == DeviceMouse {
		c.mu.Lock()
		c.mousePort = port
		c.mu.Unlock()
	}
}

// MoveMouse queues a relative mouse movement for the mouse port, delivered on the next poll(s) at most
// maxMouseStep per axis per frame (the SNES mouse reports small deltas; big jumps are clipped by games).
func (c *Core) MoveMouse(dx, dy int) {
	c.mu.Lock()
	c.mouseDX += dx
	c.mouseDY += dy
	c.mu.Unlock()
}

// SetMouseButton presses or releases MouseLeft/MouseRight of the mouse.
func (c *Core) SetMouseButton(id int, down bool) {
	if id == MouseLeft || id == MouseRight {
		c.mu.Lock()
		c.mouseBtn[id-MouseLeft] = down
		c.mu.Unlock()
	}
}

const maxMouseStep = 4

// mouseState answers a RETRO_DEVICE_MOUSE query (c.mu held): X/Y drain the queued movement.
func (c *Core) mouseState(id uintptr) uintptr {
	step := func(v *int) int {
		d := *v
		if d > maxMouseStep {
			d = maxMouseStep
		} else if d < -maxMouseStep {
			d = -maxMouseStep
		}
		*v -= d
		return d
	}
	switch id {
	case 0:
		return uintptr(uint16(int16(step(&c.mouseDX))))
	case 1:
		return uintptr(uint16(int16(step(&c.mouseDY))))
	case MouseLeft, MouseRight:
		if c.mouseBtn[id-MouseLeft] {
			return 1
		}
	}
	return 0
}

// MousePending reports whether queued mouse movement is still being delivered.
func (c *Core) MousePending() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.mouseDX != 0 || c.mouseDY != 0
}
