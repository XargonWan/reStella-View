package ui

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// perfLog (RESTELLA_PERF=1) prints, every 2 s, the real tick/frame rate and the slowest Update and Draw, so a
// "the game lags" report can be split into core cost, drawing cost and pacing on the user's own machine.
var perf = struct {
	sync.Mutex
	on                bool
	last              time.Time
	upMax, drMax      time.Duration
	upSum, drSum      time.Duration
	upN, drN, slowUps int
}{on: os.Getenv("RESTELLA_PERF") != ""}

func perfUpdate(start time.Time) {
	if !perf.on {
		return
	}
	d := time.Since(start)
	perf.Lock()
	defer perf.Unlock()
	perf.upSum += d
	perf.upN++
	if d > perf.upMax {
		perf.upMax = d
	}
	if d > 8*time.Millisecond {
		perf.slowUps++
	}
	if time.Since(perf.last) >= 2*time.Second && perf.upN > 0 && perf.drN > 0 {
		fmt.Fprintf(os.Stderr, "perf tps=%.1f fps=%.1f update avg=%v max=%v slow(>8ms)=%d draw avg=%v max=%v\n",
			ebiten.ActualTPS(), ebiten.ActualFPS(), perf.upSum/time.Duration(perf.upN), perf.upMax, perf.slowUps,
			perf.drSum/time.Duration(perf.drN), perf.drMax)
		perf.last = time.Now()
		perf.upMax, perf.drMax, perf.upSum, perf.drSum, perf.upN, perf.drN, perf.slowUps = 0, 0, 0, 0, 0, 0, 0
	}
}

func perfDraw(start time.Time) {
	if !perf.on {
		return
	}
	d := time.Since(start)
	perf.Lock()
	perf.drSum += d
	perf.drN++
	if d > perf.drMax {
		perf.drMax = d
	}
	perf.Unlock()
}
