// smoke loads a core headlessly, runs N frames and prints statistics (used by CI and for local checks).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
)

func main() {
	core := flag.String("core", "", "libretro core path")
	system := flag.String("system", "", "system dir (BIOS)")
	content := flag.String("content", "", "content path")
	frames := flag.Int("frames", 300, "frames to run")
	out := flag.String("png", "", "write the last frame here")
	flag.Parse()
	c, err := libretro.Open(*core, *system, os.TempDir())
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
	for i := 0; i < *frames; i++ {
		c.Run()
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
	if *out != "" && f.W > 0 {
		img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
		copy(img.Pix, f.Pix)
		_ = color.RGBA{}
		fh, _ := os.Create(*out)
		_ = png.Encode(fh, img)
		fh.Close()
	}
}
