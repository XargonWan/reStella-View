// Package libretro is a minimal libretro frontend host: it loads an unmodified core
// (e.g. Snes9x) through the libretro C ABI and exposes video, audio, input and SRAM.
//
// Only the environment commands needed by SNES cores are answered; everything else is
// refused (returns false), which cores must tolerate.
package libretro

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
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
	// memoryBSXPack is RETRO_MEMORY_SNES_BSX_PACK ((7 << 8) | SAVE_RAM): the BS-X Memory Pack flash,
	// exposed by the RetroXR/snes9x fork only (non-NULL when the BS-X is running).
	memoryBSXPack = 7<<8 | memorySaveRAM
	// gameTypeBSX is RETRO_GAME_TYPE_BSX (subsystem "bsx": BS-X Shell + Memory Pack).
	gameTypeBSX = 0x101 | 0x1000

	// PackSize is the size of a BS-X Memory Pack (8 Mbit flash).
	PackSize = 0x100000

	// packSaveEvery is how often the pack is flushed while running (frames, ~30 s).
	packSaveEvery = 30 * 60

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
	fnLoadSpecial                 func(uint32, *gameInfo, uintptr) uintptr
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
	mouseDX   int
	mouseDY   int
	mouseBtn  [2]bool
	mousePort uint32 // port the mouse is plugged into (SetPortDevice)

	keep   [][]byte // keeps C strings alive
	srmPth string
	loaded bool

	packPth string // Memory Pack file (BS-X subsystem load only)

	// PackRepaired is the backup path of a Memory Pack whose header was unusable and was replaced by a blank one.
	PackRepaired string
	packSaved    []byte // what is on disk, so unchanged packs are not rewritten
	frames       int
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
		{&c.fnLoadGame, "retro_load_game"}, {&c.fnLoadSpecial, "retro_load_game_special"}, {&c.fnGetAV, "retro_get_system_av_info"}, {&c.fnGetSysInfo, "retro_get_system_info"},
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

// LoadBSX starts the BS-X through the "bsx" subsystem: shell + Memory Pack. The pack file (PackSize
// bytes) is created blank (0xFF) when missing; the core then exposes the live flash as memory region
// 0x700, which is restored from the file after the load and saved on Close and periodically. The shell
// must sit in the folder holding the broadcast files (the core takes the content folder from it).
// SRAM (.srm) is kept alongside, so pack and SRAM stay consistent.
func (c *Core) LoadBSX(shellPath, packPath string) error {
	shell, err := os.ReadFile(shellPath)
	if err != nil {
		return err
	}
	pack, err := os.ReadFile(packPath)
	if err == nil && len(pack) == PackSize && !PackUsable(pack) {
		// The pack has no header the BIOS accepts (an interrupted download erased it). The BIOS would stop at
		// "Error 08, Memory pack not correctly inserted" on every start. Keep the old file aside, start blank.
		backup := fmt.Sprintf("%s.corrupt-%d", packPath, time.Now().Unix())
		if os.Rename(packPath, backup) == nil {
			c.PackRepaired = backup
			err = errors.New("pack replaced")
		}
	}
	if err != nil || len(pack) != PackSize {
		pack = blankPack()
		if err := os.MkdirAll(filepath.Dir(packPath), 0o755); err != nil {
			return err
		}
		if err := atomicWrite(packPath, pack); err != nil {
			return err
		}
	}
	sp := append([]byte(shellPath), 0)
	pp := append([]byte(packPath), 0)
	c.keep = append(c.keep, sp, shell, pp, pack)
	infos := make([]gameInfo, 2)
	infos[0] = gameInfo{path: &sp[0], data: unsafe.Pointer(&shell[0]), size: uintptr(len(shell))}
	infos[1] = gameInfo{path: &pp[0], data: unsafe.Pointer(&pack[0]), size: uintptr(len(pack))}
	if c.fnLoadSpecial(gameTypeBSX, &infos[0], 2)&0xff == 0 {
		return errors.New("the core refused the BS-X subsystem load (needs the RetroXR snes9x core)")
	}
	c.fnGetAV(&c.AV)
	c.loaded = true
	base := strings.TrimSuffix(filepath.Base(shellPath), filepath.Ext(shellPath))
	if c.SaveDir != "" {
		c.srmPth = filepath.Join(c.SaveDir, base+".srm")
		c.loadSRAM()
	}
	mem := c.region(memoryBSXPack)
	if mem == nil || len(mem) != len(pack) {
		// A core that takes the subsystem but does not expose the pack (stock Snes9x) also never sets the
		// content folder, so the BS-X finds no broadcast ("no signal"). Unload and let the caller load plainly.
		c.fnUnloadGame()
		c.loaded = false
		c.srmPth = ""
		return ErrNoPack
	}
	copy(mem, pack)
	c.packPth = packPath
	c.packSaved = append([]byte(nil), pack...)
	return nil
}

// ErrNoPack means the core does not expose the BS-X Memory Pack (it is not the RetroXR snes9x build).
var ErrNoPack = errors.New("this core does not expose the BS-X Memory Pack: install the RetroXR snes9x core")

// blankPack is erased flash (0xFF) PLUS a valid BS header at the LoROM offset. Plain 0xFF is not enough:
// Snes9x only treats the second content as a Memory Pack (Settings.BS) when is_bsx() accepts its header,
// and a 0xFF bank byte is not valid. Values as formatted by RetroXR (measured from real packs).
func blankPack() []byte {
	const hdr = 0x7FC0
	b := make([]byte, PackSize)
	for i := range b {
		b[i] = 0xFF
	}
	title := []byte("MEMORY PACK")
	for i := 0; i < 16; i++ {
		b[hdr+i] = ' '
		if i < len(title) {
			b[hdr+i] = title[i]
		}
	}
	b[hdr+0x10] = 0xFF // block allocation
	b[hdr+0x15] = 0x80 // map mode
	b[hdr+0x16] = 0xFF // type
	b[hdr+0x17] = 0xFF // rom size
	b[hdr+0x18] = 0x20 // bank
	b[hdr+0x1A] = 0x33 // fixed value
	return b
}

// PackUsable reports whether the BIOS will accept pack as an inserted Memory Pack: Snes9x (bsx.c is_bsx) needs a valid
// BS header at the LoROM (0x7FC0) or HiROM (0xFFC0) offset. A pack whose header block was erased and never rewritten
// (a download cut short) fails this and makes the BS-X stop at Error 08 at every start.
func PackUsable(pack []byte) bool {
	if len(pack) != PackSize {
		return false
	}
	return isBSXHeader(pack[0x7FC0:]) || isBSXHeader(pack[0xFFC0:])
}

func isBSXHeader(p []byte) bool {
	validBank := func(b byte) bool { return b == 32 || b == 33 || b == 48 || b == 49 }
	if !((p[26] == 0x33 || p[26] == 0xFF) && (p[21] == 0 || p[21]&131 == 128) && validBank(p[24])) {
		return false
	}
	m := p[22] // as the C code: int arithmetic, so a size nibble of 0 passes too
	return (m == 0xFF && p[23] == 0xFF) || (m&0xF == 0 && int(m>>4)-1 < 12)
}

// HasPack reports whether the Memory Pack is being persisted (fork core, subsystem load).
func (c *Core) HasPack() bool { return c.packPth != "" }

// Run executes one frame; the Memory Pack is flushed every ~30 s when it changed.
func (c *Core) Run() {
	c.fnRun()
	if c.packPth != "" {
		if c.frames++; c.frames >= packSaveEvery {
			c.frames = 0
			c.saveSRAM() // keep SRAM and pack in step, or the BS-X reports a corrupted pack
			c.savePack()
		}
	}
}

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
		c.savePack()
		c.fnUnloadGame()
		c.loaded = false
	}
	c.fnDeinit()
	current = nil
}

func (c *Core) region(id uint32) []byte {
	n := c.fnMemSize(id)
	p := c.fnMemData(id)
	if n == 0 || p == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
}

// Region exposes a libretro memory region (2 = system RAM, 3 = video RAM) for developer tools such as cmd/probe.
func (c *Core) Region(id uint32) []byte { return c.region(id) }

func (c *Core) sram() []byte { return c.region(memorySaveRAM) }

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
	_ = atomicWrite(c.srmPth, mem)
}

func (c *Core) savePack() {
	mem := c.region(memoryBSXPack)
	if mem == nil || c.packPth == "" || bytes.Equal(mem, c.packSaved) {
		return
	}
	if atomicWrite(c.packPth, mem) == nil {
		c.packSaved = append(c.packSaved[:0], mem...)
	}
}

// atomicWrite writes tmp then renames. Windows rename never overwrites, so the destination goes first.
func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		_ = os.Remove(path)
	}
	return os.Rename(tmp, path)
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
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if device == DeviceMouse && port == uintptr(c.mousePort) {
		return c.mouseState(id)
	}
	if port != 0 || device != DeviceJoypad || id >= BtnCount {
		return 0
	}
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
