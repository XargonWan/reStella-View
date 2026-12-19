package ui

import "testing"

func TestResamplerProducesRoughly48kFromCoreRate(t *testing.T) {
	r := &ring{}
	r.setRate(32040)
	in := make([]int16, 2*3204) // 0.1 s of stereo at 32.04 kHz
	for i := range in {
		in[i] = 1000
	}
	r.push(in)
	frames := len(r.buf) / 4
	if frames < 4780 || frames > 4820 { // 0.1 s at 48 kHz = 4800 frames
		t.Fatalf("frames=%d", frames)
	}
}

func TestRingDropsOldestAndReadPadsSilence(t *testing.T) {
	r := &ring{}
	r.setRate(48000)
	for i := 0; i < 20; i++ {
		r.push(make([]int16, 2*48000/10)) // 2 s in total, far above the latency cap
	}
	if len(r.buf) > outRate/5*4 {
		t.Fatalf("buffer not capped: %d", len(r.buf))
	}
	p := make([]byte, 1<<20)
	n, _ := r.Read(p)
	if n != len(p) {
		t.Fatal("Read must always fill the buffer (silence when starved)")
	}
	if p[len(p)-1] != 0 {
		t.Fatal("tail must be silence")
	}
}

func TestWrapFitsWidthAndTruncates(t *testing.T) {
	lines := wrap("a very long program title that cannot fit on a single narrow line at all", 15, 120, false, 2)
	if len(lines) != 2 {
		t.Fatalf("%v", lines)
	}
	for _, l := range lines {
		if textWidth(l, 15, false) > 120 {
			t.Fatalf("line too wide: %q", l)
		}
	}
}
