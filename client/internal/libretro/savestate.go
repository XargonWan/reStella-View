package libretro

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Serialize returns a savestate (Snes9x: "#!s9xsnp" blocks, see internal/snesstate).
func (c *Core) Serialize() ([]byte, error) {
	var size func() uintptr
	var ser func(unsafe.Pointer, uintptr) bool
	purego.RegisterLibFunc(&size, c.lib, "retro_serialize_size")
	purego.RegisterLibFunc(&ser, c.lib, "retro_serialize")
	n := size()
	if n == 0 {
		return nil, errors.New("core has no savestates")
	}
	b := make([]byte, n)
	if !ser(unsafe.Pointer(&b[0]), n) {
		return nil, errors.New("retro_serialize failed")
	}
	return b, nil
}
