//go:build windows

package libretro

import "syscall"

// lookup returns the address of an optional exported symbol, or 0 when the core lacks it.
func lookup(lib uintptr, name string) uintptr {
	p, err := syscall.GetProcAddress(syscall.Handle(lib), name)
	if err != nil {
		return 0
	}
	return p
}
