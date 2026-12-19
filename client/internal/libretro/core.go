// Package libretro is a minimal libretro frontend host: it loads an unmodified core
// (e.g. Snes9x) through the libretro C ABI and exposes video, audio, input and SRAM.
//
// Only the environment commands needed by SNES cores are answered; everything else is
// refused (returns false), which cores must tolerate.
package libretro

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Joypad button ids (RETRO_DEVICE_ID_JOYPAD_*).
const (
	BtnB = iota
	BtnY
	BtnSelect
	BtnStart
	BtnUp
	BtnDown
	BtnLeft
	BtnRight
	BtnA
	BtnX
	BtnL
	BtnR
	BtnCount
)

const (
	envGetCanDupe       = 3
	envSetRotation      = 1
	envGetOverscan      = 2
	envSetMessage       = 6
	envShutdown         = 7
	envSetPerformance   = 8
	envGetSystemDir     = 9
	envSetPixelFormat   = 10
	envSetInputDesc     = 11
	envSetKeyboardCb    = 12
	envGetVariable      = 15
	envSetVariables     = 16
	envGetVariableUpd   = 17
	envSetSupportNoGame = 18
	envGetLogInterface  = 27
	envGetSaveDir       = 31
	envSetSystemAVInfo  = 32
	envSetControllerInf = 35
	envSetGeometry      = 37
	envGetLanguage      = 39
	envGetCoreOptsVer   = 52

	memorySaveRAM = 0

	pixelFormat0RGB1555 = 0
	pixelFormatXRGB8888 = 1
	pixelFormatRGB565   = 2
)

// AVInfo mirrors retro_system_av_info (40 bytes).
type AVInfo struct {
	BaseWidth, BaseHeight, MaxWidth, MaxHeight uint32
	AspectRatio                                float32
	_                                          uint32
	FPS, SampleRate                            float64
}

type sysInfo struct {
	libraryName, libraryVersion, validExtensions *byte
	needFullpath, blockExtract                   bool
}

type gameInfo struct {
	path *byte
	data unsafe.Pointer
	size uintptr
	meta *byte
}

// Frame is one decoded video frame (RGBA, 4 bytes per pixel).
type Frame struct {
	W, H int
	Pix  []byte
}

// Core is a loaded libretro core. It is not safe for concurrent Run calls.
type Core struct {
	lib uintptr

	fnRun, fnDeinit, fnUnloadGame func()
	fnLoadGame                    func(*gameInfo) uintptr
	fnGetAV                       func(*AVInfo)
	fnGetSysInfo                  func(*sysInfo)
	fnMemSize                     func(uint32) uintptr
	fnMemData                     func(uint32) uintptr

	SystemDir, SaveDir string
	Name, Version      string
	AV                 AVInfo

	mu        sync.Mutex
	frame     Frame
	frameSeq  uint64
	pixFormat int
	audio     func(samples []int16) // interleaved stereo at AV.SampleRate
	input     [BtnCount]bool

	keep   [][]byte // keeps C strings alive
	srmPth string
	loaded bool
}

var current *Core // libretro callbacks are plain C functions, so one active core at a time

// Open loads the shared library and prepares callbacks. systemDir must contain the BIOS files.
func Open(path, systemDir, saveDir string) (*Core, error) {
	if current != nil {
		return nil, errors.New("a core is already loaded")
	}
	lib, err := openLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("load core %s: %w", filepath.Base(path), err)
	}
	c := &Core{lib: lib, SystemDir: systemDir, SaveDir: saveDir, pixFormat: pixelFormat0RGB1555}
	reg := func(fn any, name string) { purego.RegisterLibFunc(fn, lib, name) }
	var setEnv, setVideo, setAudio, setAudioBatch, setPoll, setInput func(uintptr)
	var initFn func()
	for _, f := range []struct {
		fn   any
		name string
	}{
		{&c.fnRun, "retro_run"}, {&c.fnDeinit, "retro_deinit"}, {&c.fnUnloadGame, "retro_unload_game"},
		{&c.fnLoadGame, "retro_load_game"}, {&c.fnGetAV, "retro_get_system_av_info"}, {&c.fnGetSysInfo, "retro_get_system_info"},
		{&c.fnMemSize, "retro_get_memory_size"}, {&c.fnMemData, "retro_get_memory_data"},
		{&setEnv, "retro_set_environment"}, {&setVideo, "retro_set_video_refresh"}, {&setAudio, "retro_set_audio_sample"},
		{&setAudioBatch, "retro_set_audio_sample_batch"}, {&setPoll, "retro_set_input_poll"}, {&setInput, "retro_set_input_state"},
		{&initFn, "retro_init"},
	} {
		reg(f.fn, f.name)
	}
	var si sysInfo
	c.fnGetSysInfo(&si)
	c.Name, c.Version = cstr(si.libraryName), cstr(si.libraryVersion)
	current = c
	setEnv(purego.NewCallback(envCallback))
	setVideo(purego.NewCallback(videoCallback))
	setAudio(purego.NewCallback(audioSampleCallback))
	setAudioBatch(purego.NewCallback(audioBatchCallback))
	setPoll(purego.NewCallback(func() uintptr { return 0 })) // Windows callbacks must return exactly one uintptr
	setInput(purego.NewCallback(inputCallback))
	initFn()
	return c, nil
}

// Load starts the content. The data is passed in memory (cores like Snes9x declare need_fullpath=false)
// and the path is still given so the core can find sibling files (BS-X broadcast data).
func (c *Core) Load(contentPath string) error {
	data, err := os.ReadFile(contentPath)
	if err != nil {
		return err
	}
	p := append([]byte(contentPath), 0)
	c.keep = append(c.keep, p, data)
	gi := gameInfo{path: &p[0], size: uintptr(len(data))}
	if len(data) > 0 {
		gi.data = unsafe.Pointer(&data[0])
	}
	if c.fnLoadGame(&gi)&0xff == 0 {
		return errors.New("the core refused the content (missing/invalid BIOS or ROM?)")
	}
	c.fnGetAV(&c.AV)
	c.loaded = true
	base := strings.TrimSuffix(filepath.Base(contentPath), filepath.Ext(contentPath))
	if c.SaveDir != "" {
		c.srmPth = filepath.Join(c.SaveDir, base+".srm")
		c.loadSRAM()
	}
	return nil
}

// Run executes one frame.
func (c *Core) Run() { c.fnRun() }

// SetAudioSink receives interleaved stereo int16 samples at AV.SampleRate (called from inside Run).
func (c *Core) SetAudioSink(f func([]int16)) { c.audio = f }

// SetButton sets the state of a joypad button on port 0.
func (c *Core) SetButton(id int, down bool) {
	if id >= 0 && id < BtnCount {
		c.mu.Lock()
		c.input[id] = down
		c.mu.Unlock()
	}
}

// Frame returns the latest frame and a counter that changes whenever a new frame was produced.
func (c *Core) Frame() (Frame, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.frame, c.frameSeq
}

// Close saves SRAM and unloads the core.
func (c *Core) Close() {
	if c.loaded {
		c.saveSRAM()
		c.fnUnloadGame()
		c.loaded = false
	}
	c.fnDeinit()
	current = nil
}

func (c *Core) sram() []byte {
	n := c.fnMemSize(memorySaveRAM)
	p := c.fnMemData(memorySaveRAM)
	if n == 0 || p == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
}

func (c *Core) loadSRAM() {
	if mem := c.sram(); mem != nil {
		if b, err := os.ReadFile(c.srmPth); err == nil {
			copy(mem, b)
		}
	}
}

func (c *Core) saveSRAM() {
	mem := c.sram()
	if mem == nil || c.srmPth == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.srmPth), 0o755); err != nil {
		return
	}
	tmp := c.srmPth + ".tmp"
	if os.WriteFile(tmp, mem, 0o644) == nil {
		_ = os.Rename(tmp, c.srmPth)
	}
}

// ---- callbacks (plain functions: libretro has no user data pointer) ----

func (c *Core) cString(s string) uintptr {
	b := append([]byte(s), 0)
	c.keep = append(c.keep, b)
	return uintptr(unsafe.Pointer(&b[0]))
}

func envCallback(cmd uintptr, data uintptr) uintptr {
	c := current
	if c == nil {
		return 0
	}
	switch uint32(cmd) {
	case envGetCanDupe:
		*(*bool)(unsafe.Pointer(data)) = true
		return 1
	case envGetSystemDir:
		*(*uintptr)(unsafe.Pointer(data)) = c.cString(c.SystemDir)
		return 1
	case envGetSaveDir:
		*(*uintptr)(unsafe.Pointer(data)) = c.cString(c.SaveDir)
		return 1
	case envSetPixelFormat:
		f := int(*(*int32)(unsafe.Pointer(data)))
		if f == pixelFormat0RGB1555 || f == pixelFormatXRGB8888 || f == pixelFormatRGB565 {
			c.pixFormat = f
			return 1
		}
		return 0
	case envSetInputDesc, envSetKeyboardCb, envSetControllerInf, envSetSupportNoGame, envSetGeometry, envSetSystemAVInfo,
		envSetPerformance, envSetMessage, envSetRotation, envSetVariables:
		return 1
	case envGetOverscan:
		*(*bool)(unsafe.Pointer(data)) = false
		return 1
	case envGetLanguage:
		*(*uint32)(unsafe.Pointer(data)) = 0
		return 1
	case envGetCoreOptsVer:
		*(*uint32)(unsafe.Pointer(data)) = 0
		return 1
	case envShutdown:
		return 1
	}
	return 0 // unsupported: GET_VARIABLE, log interface, hardware render, ...
}

func videoCallback(data, width, height, pitch uintptr) uintptr {
	c := current
	if c == nil || data == 0 {
		return 0 // duplicated frame
	}
	w, h := int(width), int(height)
	src := unsafe.Slice((*byte)(unsafe.Pointer(data)), int(pitch)*h)
	c.mu.Lock()
	if len(c.frame.Pix) != w*h*4 {
		c.frame.Pix = make([]byte, w*h*4)
	}
	c.frame.W, c.frame.H = w, h
	dst := c.frame.Pix
	switch c.pixFormat {
	case pixelFormatXRGB8888:
		for y := 0; y < h; y++ {
			row := src[y*int(pitch):]
			o := y * w * 4
			for x := 0; x < w; x++ {
				dst[o], dst[o+1], dst[o+2], dst[o+3] = row[x*4+2], row[x*4+1], row[x*4], 255
				o += 4
			}
		}
	case pixelFormatRGB565:
		for y := 0; y < h; y++ {
			row := src[y*int(pitch):]
			o := y * w * 4
			for x := 0; x < w; x++ {
				v := uint16(row[x*2]) | uint16(row[x*2+1])<<8
				r, g, b := byte(v>>11&0x1f), byte(v>>5&0x3f), byte(v&0x1f)
				dst[o], dst[o+1], dst[o+2], dst[o+3] = r<<3|r>>2, g<<2|g>>4, b<<3|b>>2, 255
				o += 4
			}
		}
	default: // 0RGB1555
		for y := 0; y < h; y++ {
			row := src[y*int(pitch):]
			o := y * w * 4
			for x := 0; x < w; x++ {
				v := uint16(row[x*2]) | uint16(row[x*2+1])<<8
				r, g, b := byte(v>>10&0x1f), byte(v>>5&0x1f), byte(v&0x1f)
				dst[o], dst[o+1], dst[o+2], dst[o+3] = r<<3|r>>2, g<<3|g>>2, b<<3|b>>2, 255
				o += 4
			}
		}
	}
	c.frameSeq++
	c.mu.Unlock()
	return 0
}

func audioSampleCallback(l, r uintptr) uintptr {
	if c := current; c != nil && c.audio != nil {
		c.audio([]int16{int16(l), int16(r)})
	}
	return 0
}

func audioBatchCallback(data, frames uintptr) uintptr {
	c := current
	if c == nil || c.audio == nil || data == 0 {
		return frames
	}
	c.audio(unsafe.Slice((*int16)(unsafe.Pointer(data)), int(frames)*2))
	return frames
}

func inputCallback(port, device, index, id uintptr) uintptr {
	c := current
	if c == nil || port != 0 || device != 1 /* JOYPAD */ || id >= BtnCount {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.input[id] {
		return 1
	}
	return 0
}

func cstr(p *byte) string {
	if p == nil {
		return ""
	}
	var b []byte
	for q := unsafe.Pointer(p); *(*byte)(q) != 0; q = unsafe.Add(q, 1) {
		b = append(b, *(*byte)(q))
	}
	return string(b)
}
