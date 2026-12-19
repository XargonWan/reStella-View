package ui

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const outRate = 48000

// ring is a mutex protected PCM buffer (16-bit LE stereo) fed by the core and drained by the audio player.
type ring struct {
	mu      sync.Mutex
	buf     []byte
	srcRate float64
	pos     float64 // fractional read position for the linear resampler
	last    [2]float64
	muted   bool
}

func (r *ring) setRate(rate float64) {
	r.mu.Lock()
	r.srcRate = rate
	r.pos = 0
	r.buf = r.buf[:0]
	r.mu.Unlock()
}

// push resamples interleaved stereo int16 from the core rate to 48 kHz.
func (r *ring) push(s []int16) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.srcRate <= 0 {
		r.srcRate = 32040
	}
	if r.muted {
		return
	}
	step := r.srcRate / outRate
	n := len(s) / 2
	for r.pos < float64(n) {
		i := int(r.pos)
		f := r.pos - float64(i)
		var l0, r0 float64
		if i == 0 {
			l0, r0 = r.last[0], r.last[1]
		} else {
			l0, r0 = float64(s[(i-1)*2]), float64(s[(i-1)*2+1])
		}
		l1, r1 := float64(s[i*2]), float64(s[i*2+1])
		l := int16(l0 + (l1-l0)*f)
		rr := int16(r0 + (r1-r0)*f)
		r.buf = append(r.buf, byte(l), byte(uint16(l)>>8), byte(rr), byte(uint16(rr)>>8))
		r.pos += step
	}
	r.pos -= float64(n)
	if n > 0 {
		r.last = [2]float64{float64(s[(n-1)*2]), float64(s[(n-1)*2+1])}
	}
	if max := outRate / 5 * 4; len(r.buf) > max { // keep latency under ~200 ms: drop the oldest audio
		r.buf = r.buf[len(r.buf)-max:]
	}
}

// Read implements io.Reader for the audio player; silence when starved.
func (r *ring) Read(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	for i := n; i < len(p); i++ {
		p[i] = 0
	}
	return len(p), nil
}

var audioCtx *audio.Context

func audioContext() *audio.Context {
	if audioCtx == nil {
		audioCtx = audio.NewContext(outRate)
	}
	return audioCtx
}
