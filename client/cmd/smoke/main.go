// smoke loads a core headlessly, runs N frames and prints statistics (used by CI and for local checks).
// With -keys/-shots it also drives a standalone game by script, and it always reports the time the core
// spends per frame, so a "the game lags" report can be split into core cost vs frontend pacing.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
)

var names = map[string]int{"B": libretro.BtnB, "Y": libretro.BtnY, "SELECT": libretro.BtnSelect, "START": libretro.BtnStart,
	"UP": libretro.BtnUp, "DOWN": libretro.BtnDown, "LEFT": libretro.BtnLeft, "RIGHT": libretro.BtnRight,
	"A": libretro.BtnA, "X": libretro.BtnX, "L": libretro.BtnL, "R": libretro.BtnR}

func main() {
	core := flag.String("core", "", "libretro core path")
	system := flag.String("system", "", "system dir (BIOS)")
	content := flag.String("content", "", "content path")
	frames := flag.Int("frames", 300, "frames to run")
	out := flag.String("png", "", "write the last frame here")
	keys := flag.String("keys", "", "frame:BUTTON[/hold],... (held 6 frames unless /hold says more)")
	shots := flag.String("shots", "", "frames to screenshot, comma separated (written to -out as f<frame>.png)")
	outDir := flag.String("out", ".", "screenshot folder")
	saves := flag.String("saves", "", "save dir (default: the temp dir)")
	flag.Parse()
	saveDir := *saves
	if saveDir == "" {
		saveDir = os.TempDir()
	}
	c, err := libretro.Open(*core, *system, saveDir)
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(2)
	}
	defer c.Close()
	var audioFrames int
	c.SetAudioSink(func(s []int16) { audioFrames += len(s) / 2 })
	if err := c.Load(*content); err != nil {
		fmt.Println("load:", err)
		os.Exit(3)
	}
	press, hold := map[int]int{}, map[int]int{}
	for _, k := range strings.Split(*keys, ",") {
		if k == "" {
			continue
		}
		f, b, ok := strings.Cut(k, ":")
		n, err := strconv.Atoi(f)
		btn, h, _ := strings.Cut(strings.ToUpper(b), "/")
		id, known := names[btn]
		if !ok || err != nil || !known {
			fmt.Println("bad key", k)
			os.Exit(2)
		}
		press[n], hold[n] = id, 6
		if v, err := strconv.Atoi(h); err == nil && v > 0 {
			hold[n] = v
		}
	}
	shotAt := map[int]bool{}
	for _, s := range strings.Split(*shots, ",") {
		if n, err := strconv.Atoi(s); err == nil {
			shotAt[n] = true
		}
	}
	release := map[int][]int{}
	times := make([]time.Duration, 0, *frames)
	for i := 0; i < *frames; i++ {
		if id, ok := press[i]; ok {
			c.SetButton(id, true)
			release[i+hold[i]] = append(release[i+hold[i]], id)
		}
		for _, id := range release[i] {
			c.SetButton(id, false)
		}
		t := time.Now()
		c.Run()
		times = append(times, time.Since(t))
		if shotAt[i] {
			save(c, filepath.Join(*outDir, fmt.Sprintf("f%d.png", i)))
		}
	}
	f, seq := c.Frame()
	nonBlack := 0
	for i := 0; i+3 < len(f.Pix); i += 4 {
		if f.Pix[i] != 0 || f.Pix[i+1] != 0 || f.Pix[i+2] != 0 {
			nonBlack++
		}
	}
	fmt.Printf("core=%s %s av=%dx%d fps=%.3f rate=%.0f frames=%d video_frames=%d size=%dx%d nonblack=%d audio_frames=%d\n",
		c.Name, c.Version, c.AV.BaseWidth, c.AV.BaseHeight, c.AV.FPS, c.AV.SampleRate, *frames, seq, f.W, f.H, nonBlack, audioFrames)
	if len(times) > 0 {
		sorted := append([]time.Duration(nil), times...)
		sort.Slice(sorted, func(a, b int) bool { return sorted[a] < sorted[b] })
		var sum time.Duration
		slow := 0
		for _, d := range times {
			sum += d
			if d > 16*time.Millisecond {
				slow++
			}
		}
		fmt.Printf("frame_time avg=%v p50=%v p99=%v max=%v over16ms=%d\n", sum/time.Duration(len(times)),
			sorted[len(sorted)/2], sorted[len(sorted)*99/100], sorted[len(sorted)-1], slow)
	}
	if *out != "" {
		save(c, *out)
	}
}

func save(c *libretro.Core, path string) {
	f, _ := c.Frame()
	if f.W == 0 {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	copy(img.Pix, f.Pix)
	fh, err := os.Create(path)
	if err != nil {
		return
	}
	_ = png.Encode(fh, img)
	fh.Close()
}
