// Package ui is the standalone client: the emulator viewport in the middle, schedule and SoundLink
// information on the bezels at both sides.
package ui

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/corefind"
	"github.com/XargonWan/reStella-View/client/internal/libretro"
	"github.com/XargonWan/reStella-View/client/internal/livetown"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
	"github.com/XargonWan/reStella-View/client/internal/town"
	"github.com/XargonWan/reStella-View/client/internal/update"
)

//go:embed assets/*.png
var assets embed.FS

type mode int

const (
	modeMenu mode = iota
	modeRunning
	modeBrowse
)

type button struct {
	r      rect
	action func()
	clip   rect // when w > 0 the button only reacts to taps inside this area (scrolling content)
}

// Game implements ebiten.Game.
type Game struct {
	cfg Config

	verifying atomic.Bool // a hashing pass over MSU-1 companions is running
	mu        sync.Mutex  // guards the fields below that background goroutines write
	data      *station.Data
	ix        *scan.Index
	busy      string // what the background worker is doing ("" = idle)
	message   string
	messageT  time.Time
	coreSHA   string
	coreBusy  bool // the core is being (re)installed in the background

	mode                mode
	menuPtr             pointer
	menuScroll, menuMax float64
	curClip             rect
	prevMode            mode
	br                  browser

	upd        *update.Info // latest release (Newer tells whether it applies)
	updChecked bool
	updPopup   bool // raised by the automatic check, see popup.go
	prompt     *textPrompt
	restartNow bool
	sel        int // selected slot index
	tab        tab // Home | Settings | Library
	playing    struct {
		title, slot string
		entry       station.Entry
		hasEntry    bool
		content     string // what the core was given, so Reset can start it again
		town        bool   // it is the BS-X town (Reset rebuilds the broadcast from the current schedule)
		returnTown  bool   // a standalone game started from a town marker: leaving it goes back to the town
	}
	townB        *bsx.Broadcast // the town generation the BS-X holds now (extended.go checks markers against it)
	bridgeOff    bool           // the core cannot carry the Extended Broadcast bridge: no markers in town
	offered      []offeredRow   // what the BS-X was handed when the town last started
	offeredAt    time.Time
	offeredKey   string
	liveBusy     bool                 // live.go: a broadcast update is being exported
	liveTried    string               // live.go: schedule key of the last live update started (not retried on failure)
	townMu       sync.Mutex           // one writer of the town folder at a time (enterTown vs a live update)
	afterRefresh func()               // test hook: called when a refresh has finished
	resetArmed   time.Time            // first press of Reset; the second within resetConfirm restarts
	cardChecks   map[string]cardCheck // draw.go: resolve.Check per content, reused for cardCheckTTL

	core     *libretro.Core
	ring     *ring
	player   *audio.Player
	frameImg *ebiten.Image
	frameSeq uint64
	frameW   int
	frameH   int

	logo, stella *ebiten.Image
	buttons      []button
	touch        bool
	lastRefresh  time.Time
	autostart    string
	started      time.Time
	version      string

	shotFrames int  // debug.go
	shotDone   bool // debug.go
}

// Config is the part of the settings the UI needs.
type Config = config.Config

func loadImg(name string) *ebiten.Image {
	b, err := assets.ReadFile("assets/" + name)
	if err != nil {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return ebiten.NewImageFromImage(im)
}

// NewGame creates the client. autostart can be "", "town" or "now".
func NewGame(version, autostart string) *Game {
	g := &Game{cfg: config.Load(), ring: &ring{}, autostart: autostart, version: version, started: time.Now()}
	g.ix = scan.NewIndex(filepath.Join(config.Sub("cache"), "scan.json"))
	resolve.SetMemoPath(filepath.Join(config.Sub("cache"), "companion-hashes.json"))
	g.logo, g.stella = loadImg("logo.png"), loadImg("stella.png")
	g.touch = runtime.GOOS == "android" || runtime.GOOS == "ios" || os.Getenv("RESTELLA_TOUCH") != ""
	g.tab = debugTab()
	g.debugFakeUpdate()
	g.debugPrompt()
	g.refresh(true)
	g.ensureCore()
	update.CleanupOld()
	if !g.cfg.NoUpdateCheck {
		if update.Parseable(version) {
			go g.checkUpdate(false)
		}
	}
	return g
}

func (g *Game) say(format string, a ...any) {
	g.mu.Lock()
	g.message, g.messageT = fmt.Sprintf(format, a...), time.Now()
	g.mu.Unlock()
}

// refresh downloads the schedule (optionally) and rescans local files in the background. It reports whether it
// started: while the app is busy with something else it does nothing and says false.
func (g *Game) refresh(network bool) bool {
	g.mu.Lock()
	if g.busy != "" {
		g.mu.Unlock()
		return false
	}
	g.busy = "updating"
	g.mu.Unlock()
	go func() {
		now := time.Now().UTC()
		d, err := station.LoadWith(g.cfg.BaseURL, now, network, station.Options{Setting: g.cfg.ScheduleVariant, Climate: g.cfg.Climate, Lang: g.cfg.Lang, SystemDir: g.systemDir(), BIOSTranslation: g.cfg.BIOSTranslation})
		if err == nil {
			g.ix.Scan(g.cfg.EffectiveRomDirs())
		}
		g.mu.Lock()
		g.busy = ""
		g.lastRefresh = time.Now()
		switch {
		case err != nil && g.data != nil:
			g.data.Offline = true // keep what was loaded: an error never empties the town
		case err != nil:
			g.message, g.messageT = "Schedule unavailable: "+err.Error(), time.Now()
		default:
			if !network && g.data != nil {
				d.Offline = g.data.Offline // a reload that did not use the network says nothing new about it
			}
			if keepPrevious(g.data, d) {
				g.data.Offline = true
			} else {
				g.data = d
			}
		}
		g.mu.Unlock()
		if err == nil {
			g.verifyCompanions()
		}
		if g.afterRefresh != nil {
			g.afterRefresh()
		}
	}()
	return true
}

// keepPrevious: an offline load (from the cache, or a partial network set with no snapshot) that has fewer programmes
// on air now than what is already loaded must not replace it: the town is rebuilt from the last good state, never
// from a load that lost entries to a failure.
func keepPrevious(prev, next *station.Data) bool {
	if prev == nil || next == nil || !next.Offline {
		return false
	}
	return onAir(next, next.Now) < onAir(prev, next.Now)
}

func onAir(d *station.Data, at time.Time) int {
	n := 0
	for _, e := range d.Entries {
		if !e.Start.After(at) && at.Before(e.End) {
			if _, ok := d.Catalog[e.ContentID]; ok {
				n++
			}
		}
	}
	return n
}

const (
	refreshEvery = 5 * time.Minute
	retryOffline = 20 * time.Second
)

// needsRefresh: every few minutes, and soon again while the last load could not reach the station (the network is
// often not up yet when the app starts or wakes), instead of showing the cached schedule as "offline" for minutes.
func (g *Game) needsRefresh(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	// Any running game refreshes too (schedule and metadata only): a standalone game used to freeze the panels and
	// keep "offline" on screen for the whole session.
	if g.busy != "" || (g.mode != modeMenu && g.mode != modeRunning) {
		return false
	}
	wait := refreshEvery
	if g.data != nil && g.data.Offline {
		wait = retryOffline
	}
	return now.Sub(g.lastRefresh) > wait
}

// refreshWhenIdle reloads the schedule as soon as the app is not busy. A setting that changes what is loaded (the
// schedule variant) must not be lost because the app was updating or checking files when it was changed.
func (g *Game) refreshWhenIdle(network bool) {
	go func() {
		for i := 0; i < 600; i++ { // up to a minute
			if g.refresh(network) {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
}

func (g *Game) snapshot() *station.Data {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.data == nil {
		return nil
	}
	d := *g.data
	d.Now = time.Now().UTC()
	return &d
}

func (g *Game) systemDir() string { return g.cfg.EffectiveSystemDir() }

// ---- actions ----

func (g *Game) tuneIn(slot string) {
	d := g.snapshot()
	if d == nil {
		g.say("No schedule yet")
		return
	}
	e := d.Current(slot, d.Now)
	if e == nil {
		g.say("Nothing on air in this building")
		return
	}
	m, ok := d.Catalog[e.ContentID]
	if !ok {
		g.say("Unknown content")
		return
	}
	r := resolve.Check(m, g.ix, g.systemDir())
	if r.Status != resolve.Ready || len(r.Files) == 0 {
		g.say("%s - see the details on the left", r.Status)
		return
	}
	if m.LoadMode != "rom" {
		// BS data is received through the BS-X: started on its own it only shows the BIOS title.
		g.say("%s arrives through BS-X: press PLAY", e.Title)
		return
	}
	path, err := resolve.Launchable(m, r)
	if err != nil {
		g.say("Cannot prepare content: %v", err)
		return
	}
	if n := len(r.AudioMissing); n > 0 {
		g.say("Playing without its MSU-1 music: %d file(s) missing next to the ROM", n)
	}
	g.startCore(path, e.Title, slot, e)
}

// broadcastKey tracks the active schedule independently of the network refresh interval.
func broadcastKey(d *station.Data) string {
	if d == nil {
		return ""
	}
	var key strings.Builder
	fmt.Fprintf(&key, "%q;", d.Variant)
	for _, slot := range d.SlotIDs {
		if e := d.Current(slot, d.Now); e != nil {
			fmt.Fprintf(&key, "%q:%q:%d:%d;", slot, e.ContentID, e.Start.Unix(), e.End.Unix())
		}
	}
	return key.String()
}

func (g *Game) enterTown() {
	d := g.snapshot()
	if d == nil {
		g.say("No schedule yet")
		return
	}
	g.townMu.Lock()
	path, b, err := town.PrepareBroadcastWith(d, g.ix, g.systemDir(), g.cfg.Lang, g.townOptions())
	if err == nil {
		err = livetown.Stamp(filepath.Dir(path), b) // live updates compare against this generation
	}
	g.townMu.Unlock()
	if err != nil {
		g.say("%v", err)
		return
	}
	g.mu.Lock()
	g.offered, g.offeredAt = offeredRows(b), time.Now()
	g.offeredKey, g.liveTried = broadcastKey(d), ""
	g.townB = b
	g.mu.Unlock()
	g.startCore(path, townTitle, "", nil)
	if g.core != nil && g.playing.town && !g.bridgeOff && town.HasMarkers(b) && !bridgeCapable(g.core) {
		// Found out at boot, before anything runs: this core cannot report a selection, so the town is built again
		// without markers and standalone games stay on their building cards.
		g.bridgeOff = true
		g.stopCore()
		g.enterTown()
	}
}

const (
	townTitle    = "BS-X Town"
	resetConfirm = 3 * time.Second
)

// resetPress is the Reset button being pressed at now. A restart loses what the game has not saved, and a phone tap is
// easy to get wrong, so the first press only arms it ("Sure?") and the second, within resetConfirm, restarts.
func (g *Game) resetPress(now time.Time) bool {
	if !g.resetArmed.IsZero() && now.Sub(g.resetArmed) <= resetConfirm {
		g.resetArmed = time.Time{}
		return true
	}
	g.resetArmed = now
	return false
}

func (g *Game) resetIsArmed() bool {
	return !g.resetArmed.IsZero() && time.Since(g.resetArmed) <= resetConfirm
}

// resetCore restarts what is running. The core is closed first (the battery is written), then BS-X is built again from
// the current schedule, so a restart also refreshes what the broadcast offers; a stand-alone game starts again as it was.
func (g *Game) resetCore() {
	p := g.playing
	g.stopCore()
	if p.town {
		g.enterTown()
		return
	}
	var e *station.Entry
	if p.hasEntry {
		en := p.entry
		e = &en
	}
	g.startCore(p.content, p.title, p.slot, e)
	g.playing.returnTown = p.returnTown
}

func (g *Game) startCore(content, title, slot string, e *station.Entry) {
	corePath := corefind.Find(g.cfg.CorePath)
	if corePath == "" {
		g.ensureCore()
		g.say("Preparing the emulator core, try again in a moment")
		return
	}
	c, err := libretro.Open(corePath, g.systemDir(), config.Sub("saves"))
	if err != nil {
		g.say("%v", err)
		return
	}
	g.ring.setRate(32040)
	c.SetAudioSink(g.ring.push)
	noPack := false
	if title == townTitle {
		// BS-X: shell + persistent Memory Pack through the "bsx" subsystem (RetroXR snes9x core).
		pack := strings.TrimSuffix(content, filepath.Ext(content)) + ".bs"
		pack = filepath.Join(config.Sub("saves"), filepath.Base(pack))
		err = c.LoadBSX(content, pack)
		if err != nil {
			// A core without the subsystem (stock build): plain load, no pack persistence.
			err = c.Load(content)
			noPack = true
		}
	} else {
		err = c.Load(content)
	}
	if err != nil {
		c.Close()
		g.say("%v", err)
		return
	}
	g.ring.setRate(c.AV.SampleRate)
	if g.player == nil {
		p, err := audioContext().NewPlayer(g.ring)
		if err == nil {
			p.SetBufferSize(60 * time.Millisecond)
			g.player = p
		}
	}
	if g.player != nil {
		g.player.Play()
	}
	g.core = c
	g.mode = modeRunning
	g.playing.title, g.playing.slot, g.playing.hasEntry = title, slot, e != nil
	g.playing.content, g.playing.town = content, title == townTitle
	g.playing.returnTown = false
	g.resetArmed = time.Time{}
	if e != nil {
		g.playing.entry = *e
	}
	g.frameSeq = 0
	if noPack {
		g.say("Running: %s (this core cannot keep the Memory Pack)", title)
		return
	}
	if c.PackRepaired != "" {
		g.say("Running: %s. The Memory Pack was damaged (an interrupted download) and was replaced; the old one is kept as %s", title, filepath.Base(c.PackRepaired))
		return
	}
	g.say("Running: %s", title)
}

func (g *Game) stopCore() {
	if g.core != nil {
		g.core.Close()
		g.core = nil
	}
	if g.player != nil {
		g.player.Pause()
	}
	g.mode = modeMenu
}

func (g *Game) coreIsBusy() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.coreBusy
}

// ensureCore runs at every start, silently: it installs the RetroXR snes9x core when it is missing and
// replaces it after an app update (see corefind.Ensure). Nothing is shown unless it fails.
func (g *Game) ensureCore() {
	g.mu.Lock()
	if g.coreBusy {
		g.mu.Unlock()
		return
	}
	g.coreBusy = true
	g.mu.Unlock()
	go func() {
		_, err := corefind.Ensure(g.version, update.Parseable(g.version))
		g.mu.Lock()
		g.coreBusy = false
		if err != nil {
			g.message, g.messageT = "Emulator core download failed (will retry at next start): "+err.Error(), time.Now()
		}
		g.mu.Unlock()
	}()
}

func (g *Game) openDataFolder() {
	dir := config.DataDir()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	case "linux":
		cmd = exec.Command("xdg-open", dir)
	default:
		g.say("Data folder: %s", dir)
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	if err := cmd.Start(); err != nil {
		g.say("Data folder: %s", dir)
	}
}

// ---- ebiten ----

func (g *Game) Update() error {
	defer perfUpdate(time.Now())
	if g.shotDone {
		return ebiten.Termination
	}
	g.arrange()
	if g.restartNow {
		g.stopCore()
		relaunch()
	}
	if g.mode == modeBrowse {
		g.updateBrowse()
		return nil
	}
	if g.autostart != "" && time.Since(g.started) > 2*time.Second {
		if d := g.snapshot(); d != nil {
			a := g.autostart
			g.autostart = ""
			if a == "town" {
				g.enterTown()
			} else if id, ok := strings.CutPrefix(a, "content:"); ok {
				g.launchExtended(id) // a standalone game by catalog id, as if chosen in town (debug/testing)
			} else {
				g.tuneIn(d.SlotIDs[g.sel%len(d.SlotIDs)])
			}
		}
	}
	if g.needsRefresh(time.Now()) {
		g.refresh(true)
	}
	if g.mode == modeRunning && g.core != nil {
		g.checkLive()
		g.pollGameInput()
		g.core.Run()
		g.checkSelection()
		if g.core != nil && (inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.runningClick()) {
			g.leaveGame()
		}
		return nil
	}
	g.updateMenu()
	return nil
}

func (g *Game) pressed() (int, int, bool) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := cursorPos()
		return x, y, true
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		x, y := touchPos(id)
		g.touch = true
		return x, y, true
	}
	return 0, 0, false
}

// runningClick handles a press while a game runs: Reset arms, then restarts on the second press (the restart replaces
// the core, so nothing else may touch it afterwards); Menu asks to leave. It reports whether to leave.
func (g *Game) runningClick() bool {
	x, y, ok := g.pressed()
	if !ok {
		return false
	}
	return g.clickRunning(x, y, time.Now())
}

func (g *Game) clickRunning(x, y int, now time.Time) (leave bool) {
	switch {
	case g.resetBtn().contains(x, y):
		if g.resetPress(now) {
			g.resetCore()
		}
	case g.townBtnShown() && g.townBtn().contains(x, y):
		g.backToTown()
	case g.menuBtn().contains(x, y):
		return true
	}
	return false
}

// townBtnShown: a standalone game is running, so "back to the town" is its own button (Reset restarts the game,
// like the console's reset; the town Reset rebuilds the broadcast).
func (g *Game) townBtnShown() bool { return g.mode == modeRunning && !g.playing.town }

// backToTown closes the running game (Close saves its SRAM) and enters a town rebuilt from the current schedule.
func (g *Game) backToTown() {
	g.stopCore()
	g.enterTown()
}

func (g *Game) updateMenu() {
	if g.prompt != nil {
		g.updatePrompt()
		return
	}
	if g.updatePopupActive() {
		g.updateUpdatePopup()
		return
	}
	d := g.snapshot()
	n := 1
	if d != nil {
		n = len(d.SlotIDs)
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
		g.sel = (g.sel + 1) % n
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
		g.sel = (g.sel + n - 1) % n
	}
	if d != nil && (inpututil.IsKeyJustPressed(ebiten.KeyEnter)) {
		g.tuneIn(d.SlotIDs[g.sel%n])
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		g.enterTown()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyU) {
		g.refresh(true)
	}
	var x, y int
	var ok bool
	if compact {
		// scrolling column: taps are recognised on release so that dragging can scroll
		x, y, ok = g.dragScroll(&g.menuPtr, vpY, vpY+vpH, &g.menuScroll)
		g.clampMenuScroll()
	} else {
		x, y, ok = g.pressed()
	}
	if ok {
		for _, b := range g.buttons {
			if b.r.contains(x, y) && (b.clip.w == 0 || b.clip.contains(x, y)) {
				b.action()
				break
			}
		}
	}
}

func (g *Game) clampMenuScroll() {
	if max := g.menuMax - vpH; g.menuScroll > max {
		g.menuScroll = max
	}
	if g.menuScroll < 0 {
		g.menuScroll = 0
	}
}

func (g *Game) addBtn(r rect, fn func()) {
	g.buttons = append(g.buttons, button{r: r, action: fn, clip: g.curClip})
}

// dragScroll turns mouse/touch gestures that start inside [y0,y1) into scrolling and reports a tap on release.
func (g *Game) dragScroll(p *pointer, y0, y1 float64, scroll *float64) (tx, ty int, tapped bool) {
	if _, wy := ebiten.Wheel(); wy != 0 {
		*scroll -= wy * 70
	}
	x, y, down := g.readPointer()
	switch {
	case down && !p.down:
		*p = pointer{down: true, sx: x, sy: y, ly: y}
	case down:
		if abs(y-p.sy) > 12 {
			p.moved = true
		}
		if p.moved && float64(p.sy) >= y0 && float64(p.sy) < y1 {
			*scroll -= float64(y - p.ly)
		}
		p.ly = y
	case p.down:
		p.down = false
		if !p.moved {
			return p.sx, p.sy, true
		}
	}
	return 0, 0, false
}

func (g *Game) pollGameInput() {
	keys := map[ebiten.Key]int{
		ebiten.KeyArrowUp: libretro.BtnUp, ebiten.KeyArrowDown: libretro.BtnDown, ebiten.KeyArrowLeft: libretro.BtnLeft, ebiten.KeyArrowRight: libretro.BtnRight,
		ebiten.KeyZ: libretro.BtnB, ebiten.KeyX: libretro.BtnA, ebiten.KeyA: libretro.BtnY, ebiten.KeyS: libretro.BtnX,
		ebiten.KeyQ: libretro.BtnL, ebiten.KeyW: libretro.BtnR, ebiten.KeyEnter: libretro.BtnStart, ebiten.KeyShiftRight: libretro.BtnSelect, ebiten.KeyBackspace: libretro.BtnSelect,
	}
	var st [libretro.BtnCount]bool
	for k, b := range keys {
		if ebiten.IsKeyPressed(k) {
			st[b] = true
		}
	}
	pads := map[ebiten.StandardGamepadButton]int{
		ebiten.StandardGamepadButtonRightBottom: libretro.BtnB, ebiten.StandardGamepadButtonRightRight: libretro.BtnA,
		ebiten.StandardGamepadButtonRightLeft: libretro.BtnY, ebiten.StandardGamepadButtonRightTop: libretro.BtnX,
		ebiten.StandardGamepadButtonFrontTopLeft: libretro.BtnL, ebiten.StandardGamepadButtonFrontTopRight: libretro.BtnR,
		ebiten.StandardGamepadButtonCenterRight: libretro.BtnStart, ebiten.StandardGamepadButtonCenterLeft: libretro.BtnSelect,
		ebiten.StandardGamepadButtonLeftTop: libretro.BtnUp, ebiten.StandardGamepadButtonLeftBottom: libretro.BtnDown,
		ebiten.StandardGamepadButtonLeftLeft: libretro.BtnLeft, ebiten.StandardGamepadButtonLeftRight: libretro.BtnRight,
	}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		for pb, b := range pads {
			if ebiten.IsStandardGamepadButtonPressed(id, pb) {
				st[b] = true
			}
		}
	}
	for _, id := range ebiten.AppendTouchIDs(nil) {
		x, y := touchPos(id)
		g.touch = true
		if !g.touchPadVisible() {
			continue
		}
		for _, tb := range touchButtons() {
			if tb.r.contains(x, y) {
				st[tb.id] = true
			}
		}
	}
	for b := 0; b < libretro.BtnCount; b++ {
		g.core.SetButton(b, st[b])
	}
}
