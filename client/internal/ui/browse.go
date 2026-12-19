package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/XargonWan/reStella-View/client/internal/platform"
)

const brRowH = 38.0

type root struct{ Label, Path string }

type pointer struct {
	down, moved bool
	sx, sy, ly  int
}

// browser is an in-app folder picker: the same code runs with mouse, touch, keyboard and gamepad-less setups
// on every platform, and on Android it lists internal memory and SD cards.
type browser struct {
	title, note string
	dir         string // "" = list of roots
	roots       []root
	names       []string
	files       []string // file mode: selectable files in dir
	fileMode    bool
	exts        []string
	sel         int
	scroll      float64
	romCount    int
	onPick      func(path string)
	onFile      func(path string) // file mode: called with the chosen file
	ptr         pointer
}

// browseRoots lists the places to start from.
func browseRoots() []root {
	var out []root
	seen := map[string]bool{}
	add := func(label, p string) {
		if p == "" || seen[p] {
			return
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			seen[p] = true
			out = append(out, root{label, p})
		}
	}
	if platform.StorageRoots != nil {
		for _, line := range strings.Split(platform.StorageRoots(), "\n") {
			if i := strings.Index(line, "|"); i > 0 {
				add(line[:i], line[i+1:])
			}
		}
	}
	if h, err := os.UserHomeDir(); err == nil {
		add("Home", h)
		add("Downloads", filepath.Join(h, "Downloads"))
	}
	switch runtime.GOOS {
	case "windows":
		for c := 'A'; c <= 'Z'; c++ {
			add(string(c)+":", string(c)+":\\")
		}
	case "android":
		add("Internal memory", "/sdcard")
		if ents, err := os.ReadDir("/storage"); err == nil {
			for _, e := range ents {
				if n := e.Name(); n != "emulated" && n != "self" {
					add("SD card "+n, filepath.Join("/storage", n))
				}
			}
		}
	default:
		user := os.Getenv("USER")
		add("Removable media", filepath.Join("/run/media", user))
		add("Removable media", filepath.Join("/media", user))
		add("/mnt", "/mnt")
		add("Computer", "/")
	}
	return out
}

func listDirs(dir string, exts []string) (names, files []string, roms int, err error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, 0, err
	}
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() && !strings.HasPrefix(n, ".") {
			names = append(names, n)
		} else if !e.IsDir() && hasExt(n, exts) {
			files = append(files, n)
		} else if !e.IsDir() && (hasRomExt(n) || strings.HasSuffix(strings.ToLower(n), ".zip")) {
			roms++
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i]) < strings.ToLower(files[j]) })
	return names, files, roms, nil
}

func hasExt(n string, exts []string) bool {
	l := strings.ToLower(n)
	for _, e := range exts {
		if strings.HasSuffix(l, e) {
			return true
		}
	}
	return false
}

func hasRomExt(n string) bool {
	l := strings.ToLower(n)
	for _, e := range []string{".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st"} {
		if strings.HasSuffix(l, e) {
			return true
		}
	}
	return false
}

// openBrowser switches to the folder picker; onPick runs with the chosen absolute path.
func (g *Game) openBrowser(title, start string, onPick func(string)) {
	b := &g.br
	*b = browser{title: title, onPick: onPick, roots: browseRoots()}
	if st, err := os.Stat(start); start != "" && err == nil && st.IsDir() {
		b.enter(start)
	}
	g.prevMode = g.mode
	g.mode = modeBrowse
}

// openFileBrowser lets the user pick one file (any name) with the given extensions.
func (g *Game) openFileBrowser(title, start string, exts []string, onFile func(string)) {
	b := &g.br
	*b = browser{title: title, fileMode: true, exts: exts, roots: browseRoots()}
	b.onFile = func(p string) {
		g.closeBrowser()
		onFile(p)
	}
	if st, err := os.Stat(start); start != "" && err == nil && st.IsDir() {
		b.enter(start)
	}
	g.prevMode = g.mode
	g.mode = modeBrowse
}

func (b *browser) enter(dir string) {
	names, files, roms, err := listDirs(dir, b.exts)
	b.note = ""
	if err != nil {
		b.note = "Cannot open this folder (no permission?)"
		return
	}
	b.dir, b.names, b.files, b.romCount, b.sel, b.scroll = dir, names, files, roms, 0, 0
}

func (b *browser) up() {
	if b.dir == "" {
		return
	}
	parent := filepath.Dir(b.dir)
	for _, r := range b.roots {
		if r.Path == b.dir {
			parent = "" // already at a root: go back to the list
		}
	}
	if parent == b.dir || parent == "." {
		parent = ""
	}
	if parent == "" {
		b.dir, b.names, b.files, b.romCount, b.sel, b.scroll, b.note = "", nil, nil, 0, 0, 0, ""
		return
	}
	b.enter(parent)
}

func (b *browser) rows() int {
	if b.dir == "" {
		return len(b.roots)
	}
	return len(b.names) + len(b.files)
}

func (b *browser) open(i int) {
	if b.dir == "" {
		if i >= 0 && i < len(b.roots) {
			b.enter(b.roots[i].Path)
		}
		return
	}
	if i >= 0 && i < len(b.names) {
		b.enter(filepath.Join(b.dir, b.names[i]))
	} else if i >= len(b.names) && i < b.rows() && b.onFile != nil {
		b.onFile(filepath.Join(b.dir, b.files[i-len(b.names)]))
	}
}

func (b *browser) clampScroll() {
	max := float64(b.rows())*brRowH - brListH
	if max < 0 {
		max = 0
	}
	if b.scroll > max {
		b.scroll = max
	}
	if b.scroll < 0 {
		b.scroll = 0
	}
}

func (b *browser) ensureVisible() {
	top, bot := float64(b.sel)*brRowH, float64(b.sel+1)*brRowH
	if top < b.scroll {
		b.scroll = top
	}
	if bot > b.scroll+brListH {
		b.scroll = bot - brListH
	}
	b.clampScroll()
}

func (g *Game) closeBrowser() {
	g.mode = g.prevMode
	if g.mode == modeBrowse {
		g.mode = modeMenu
	}
}

func (g *Game) readPointer() (x, y int, down bool) {
	if ids := ebiten.AppendTouchIDs(nil); len(ids) > 0 {
		g.touch = true
		x, y = ebiten.TouchPosition(ids[0])
		return x, y, true
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y = ebiten.CursorPosition()
		return x, y, true
	}
	return 0, 0, false
}

func (g *Game) updateBrowse() {
	b := &g.br
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.closeBrowser()
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && b.sel < b.rows()-1:
		b.sel++
		b.ensureVisible()
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && b.sel > 0:
		b.sel--
		b.ensureVisible()
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		b.open(b.sel)
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace), inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		b.up()
	case inpututil.IsKeyJustPressed(ebiten.KeyF):
		g.browsePick()
		return
	}
	b.clampScroll()
	if x, y, ok := g.dragScroll(&b.ptr, brListY, brListY+brListH, &b.scroll); ok {
		g.browseClick(x, y)
	}
	b.clampScroll()
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (g *Game) browsePick() {
	b := &g.br
	if b.dir == "" || b.fileMode {
		return
	}
	pick, dir := b.onPick, b.dir
	g.closeBrowser()
	if pick != nil {
		pick(dir)
	}
}

func (g *Game) browseClick(x, y int) {
	b := &g.br
	switch {
	case brCancel.contains(x, y):
		g.closeBrowser()
	case brUp.contains(x, y):
		b.up()
	case brUse.contains(x, y):
		g.browsePick()
	case float64(y) >= brListY && float64(y) < brListY+brListH && float64(x) >= vpX+16 && float64(x) < vpX+vpW-16:
		i := int((float64(y) - brListY + b.scroll) / brRowH)
		if i >= 0 && i < b.rows() {
			b.sel = i
			b.open(i)
		}
	}
}
