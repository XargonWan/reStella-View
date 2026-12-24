package libretro

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Optional read trace of the RetroXR/snes9x fork (cmd/probe -trace): restella_trace.cpp in the core.

// TraceRecord is one entry of the fork's read trace.
type TraceRecord struct {
	Kind uint32 // 0 byte read, 1 word read, 2 DMA (B-bus register in bits 8-15)
	PC   uint32 // PBPC of the reading instruction; byte count for DMA
	Addr uint32 // 24-bit bus address
	Off  uint32 // offset in the core's ROM buffer (cartridge; BS-X: pack at 0, PSRAM at 0x400000), 0xFFFFFFFF if not there
}

// ErrNoTrace means the core does not export retro_restella_trace_* (only the RetroXR/snes9x fork does).
var ErrNoTrace = errors.New("core has no read trace (needs the RetroXR/snes9x fork with retro_restella_trace_*)")

// TraceSet enables (or disables) recording of CPU reads and DMAs whose bus address is in [lo, hi].
func (c *Core) TraceSet(lo, hi uint32, on bool) error {
	p := lookup(c.lib, "retro_restella_trace_set")
	if p == 0 {
		return ErrNoTrace
	}
	var fn func(uint32, uint32, uint32)
	purego.RegisterFunc(&fn, p)
	e := uint32(0)
	if on {
		e = 1
	}
	fn(lo, hi, e)
	return nil
}

// TraceTake drains the recorded reads, oldest first, and how many were lost to a full ring.
func (c *Core) TraceTake() ([]TraceRecord, uint32, error) {
	p := lookup(c.lib, "retro_restella_trace_take")
	if p == 0 {
		return nil, 0, ErrNoTrace
	}
	var fn func(unsafe.Pointer, uint32, *uint32) uint32
	purego.RegisterFunc(&fn, p)
	var out []TraceRecord
	var lostAll uint32
	buf := make([]uint32, 4*4096)
	for {
		var lost uint32
		n := fn(unsafe.Pointer(&buf[0]), 4096, &lost)
		lostAll += lost
		for i := uint32(0); i < n; i++ {
			out = append(out, TraceRecord{buf[4*i], buf[4*i+1], buf[4*i+2], buf[4*i+3]})
		}
		if n < 4096 {
			return out, lostAll, nil
		}
	}
}
