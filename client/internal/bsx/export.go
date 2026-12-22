// Package bsx writes BS-X satellite stream files (BSXxxxx-n.bin) the way SatellaWave's "Export BS-X" does,
// so the BS-X town (running in an unmodified Libretro core) lists the schedule.
//
// Port of the relevant subset of LuigiBlood/sat_wave (MIT): welcome message, town status, directory
// (folders + download files, shop items, include files), the Event Plaza expansion and the channel map.
// Not ported: script expansions (the bytecode is undocumented), patches.
package bsx

import (
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
)

const (
	TypeNone = iota
	TypeMessage
	TypeTown
	TypeDirectory
	TypePatch
	TypeFile
	TypeData
)

var sjisEnc = encoding.ReplaceUnsupported(japanese.ShiftJIS.NewEncoder())

// SJIS converts UTF-8 text to Shift-JIS bytes with CR newlines (what BS-X expects).
func SJIS(s string) []byte {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\r"), "\n", "\r")
	b, err := sjisEnc.Bytes([]byte(s))
	if err != nil {
		return []byte(s)
	}
	return b
}

// Cut shortens s so that its Shift-JIS encoding is at most n bytes.
// Destination is the download destination for a broadcast ROM of size bytes, as SatellaWave picks it by default:
// 3 (Memory Pack free space) up to 512 KiB, 2 (whole Memory Pack) above. Never 1 (PSRAM): with Snes9x (stock and the
// RetroXR fork) every PSRAM download fails on "view now" with Error 09, native Arkanoid and F-Zero included
// (real BIOS via client/cmd/probe, wiki PSRAM-downloads.md).
func Destination(size int) byte {
	if size <= 0x80000 {
		return 3
	}
	return 2
}

func Cut(s string, n int) string {
	out := ""
	for _, r := range s {
		if len(SJIS(out+string(r))) > n {
			break
		}
		out += string(r)
	}
	return out
}

// Dialogue wraps Latin words and Japanese glyphs before encoding. CR costs one byte. Leading spaces of a paragraph
// (ASCII or full-width, e.g. a Margin indent) are kept and count toward the line width.
func Dialogue(s string, limit int) string {
	return wrap(s, limit, "", true, LineWidth)
}

// Text box geometry of the BS-X BIOS in Shift-JIS cells (one cell per byte), measured with the real BIOS (English
// DRM-free dump) by client/cmd/probe -ruler/-ruler-desc/-ruler-name screenshots:
//   - LineWidth: a building's folder message, in the door box on the town map (Enter/Leave) and in the Transfer
//     Device box: 32 columns, BoxLines lines and NO paging (the rest is never shown); a person's dialogue box is as
//     wide but pages with A. The BIOS word-wraps this box itself.
//   - DescWidth: a file description, in the box beside the mugshot inside a building: 25 columns, hard-wrapped
//     mid-word by the BIOS, BoxLines lines a page (A pages, but A on the last page answers the receive prompt, so the
//     town keeps a description to one page).
//   - NameWidth: the folder name label at the top of a building's inside screen: 20 columns, drawn from the left
//     border with no padding.
const (
	LineWidth = 32
	DescWidth = 25
	NameWidth = 20
	BoxLines  = 3
)

// MarginIndent is the indent Margin puts before every line: a full-width space for text with Japanese glyphs, else
// one ASCII space. The BIOS text boxes have no inner padding, so the indent detaches the text from the border.
func MarginIndent(s string) string {
	if wide(s) {
		return "\u3000"
	}
	return " "
}

func wide(s string) bool {
	for _, r := range s {
		if len(SJIS(string(r))) > 1 {
			return true
		}
	}
	return false
}

// Margin wraps s like Dialogue at LineWidth and starts every line with MarginIndent(s), within limit Shift-JIS bytes.
func Margin(s string, limit int) string {
	return MarginBox(s, limit, LineWidth, 0)
}

// MarginBox is Margin for a box width columns wide that shows lines lines (0 = no line limit, the box pages). Text
// that would overflow the last line is cut at the last whole word that fits and ends with an ellipsis, never broken
// mid-word.
func MarginBox(s string, limit, width, lines int) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	ind := MarginIndent(s)
	out := wrap(s, limit, ind, false, width)
	ls := strings.Split(out, "\n")
	if lines <= 0 || len(ls) <= lines {
		return out
	}
	ls = ls[:lines]
	last := strings.TrimPrefix(ls[lines-1], ind)
	last = shorten(last, func(v string) bool { return len(SJIS(ind+v)) <= width }, true)
	ls[lines-1] = ind + last
	return strings.Join(ls, "\n")
}

// Fits reports whether MarginBox would show all of s in a box width columns wide and lines lines high.
func Fits(s string, width, lines int) bool {
	if strings.TrimSpace(s) == "" {
		return true
	}
	out := wrap(s, 1<<20, MarginIndent(s), false, width)
	if strings.Count(out, "\n") >= lines || squeeze(out) != squeeze(s) {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if len(SJIS(line)) > width {
			return false // a Latin word longer than the box, glued to Japanese text
		}
	}
	return true
}

func squeeze(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\u3000' || r == '\n' || r == '\r' || r == '\t' }), "")
}

// Elide shortens v from the end, a whole word at a time (a glyph at a time for Japanese), and appends an ellipsis
// ("..." or the full-width "\u2026" for Japanese) until ok accepts it. v itself is returned when ok accepts it, ""
// when nothing does.
func Elide(v string, ok func(string) bool) string {
	if ok(v) {
		return v
	}
	return shorten(v, ok, false)
}

// shorten is Elide without the unchanged v; whole also tries all of v with the ellipsis first.
func shorten(v string, ok func(string) bool, whole bool) string {
	ell := "..."
	if wide(v) {
		ell = "\u2026"
	}
	if whole && ok(v+ell) {
		return v + ell
	}
	for v != "" {
		if i := strings.LastIndex(v, " "); i > 0 && !wide(v[i:]) {
			v = v[:i]
		} else {
			r := []rune(v)
			v = string(r[:len(r)-1])
		}
		v = strings.TrimRight(v, " ,:;-\u3000\u3001")
		if v != "" && ok(v+ell) {
			return v + ell
		}
	}
	return ""
}

// CenterName pads a folder name with leading spaces so it sits in the middle of the NameWidth label (the BIOS draws
// it from the left border).
func CenterName(name string) string {
	n := len(SJIS(name))
	if n >= NameWidth-1 {
		return name
	}
	return strings.Repeat(" ", (NameWidth-n)/2) + name
}

// wrap breaks s at width cells. indent starts every line; with keepLeading each paragraph's own leading
// whitespace is its indent instead.
func wrap(s string, limit int, indent string, keepLeading bool, width int) string {
	out, line := "", ""
	fresh := true // only the indent so far on this line
	add := func(token string, space bool) bool {
		sep := ""
		if !fresh {
			if gap := map[bool]int{true: 1}[space]; len(SJIS(line))+len(SJIS(token))+gap > width {
				sep = "\n" + indent
			} else if space {
				sep = " "
			}
		}
		if len(SJIS(out+sep+token)) > limit {
			return false
		}
		out += sep + token
		if strings.HasPrefix(sep, "\n") {
			line = indent + token
		} else {
			line += sep + token
		}
		fresh = false
		return true
	}
	for i, paragraph := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"), "\n") {
		if i > 0 {
			if len(SJIS(out))+1 > limit {
				break
			}
			out += "\n"
		}
		if keepLeading {
			indent = paragraph[:len(paragraph)-len(strings.TrimLeft(paragraph, " \u3000"))]
		}
		start := indent
		if strings.TrimSpace(paragraph) == "" {
			start = ""
		}
		if len(SJIS(out+start)) > limit {
			break
		}
		out += start
		line, fresh = start, true
		for _, word := range strings.Fields(paragraph) {
			token := ""
			space := true
			for _, ch := range word {
				if len(SJIS(string(ch))) > 1 {
					if token != "" {
						if !add(token, space) {
							return out
						}
						token = ""
						space = false
					}
					if !add(string(ch), space) {
						return out
					}
					space = false
				} else {
					token += string(ch)
				}
			}
			if token != "" {
				if len(SJIS(token)) > width || !add(token, space) {
					return out
				}
			}
		}
	}
	return out
}

type Channel struct {
	Service, Program uint16
	Name             string
	LCI              uint16
	Timeout          uint16
	Type             int
}

func (c Channel) Number() string {
	return fmt.Sprintf("%d.%d.%d.%d", c.Service>>8, c.Service&0xff, c.Program>>8, c.Program&0xff)
}

type File struct {
	Channel
	ID               byte
	Desc, Path       string
	Autostart, Dest  byte
	Month, Day       byte
	StartH, StartM   byte
	EndH, EndM       byte
	AtHome, Streamed bool
	Includes         []*File
	Marker           *Marker `json:",omitempty"` // Extended Broadcast selection marker: content generated, Path unused
}

// content is the file's data as broadcast in directory revision rev.
func (f *File) content(rev byte) ([]byte, error) {
	if f.Marker != nil {
		return MarkerROM(rev, f.Marker.Token, f.Marker.Colour), nil
	}
	return os.ReadFile(f.Path)
}

type Item struct {
	ID                byte
	Name, Desc, Usage string
	Price             uint64
	OneUse            bool
}

func itemEntry(i Item) ([]byte, error) {
	if i.Price > 999999999999 {
		return nil, fmt.Errorf("item price exceeds 12 digits")
	}
	c := []byte{i.ID, 0}
	c = append(c, fixed(SJIS(Cut(i.Name, 20)), 20)...)
	c = append(c, 0, 0x79)
	c = append(c, fixed(SJIS(Cut(strings.NewReplacer("\r", " ", "\n", " ").Replace(i.Desc), 36)), 36)...)
	c = append(c, 0)
	c = append(c, fixed(SJIS(Dialogue(i.Usage, 70)), 70)...)
	c = append(c, 0)
	c = append(c, []byte(fmt.Sprintf("%012d", i.Price))...)
	if i.OneUse {
		c = append(c, 0)
	} else {
		c = append(c, 1)
	}
	return append(c, make([]byte, 26)...), nil
}

type Folder struct {
	Name, Message string
	Type          byte // 0 building, 1 NPC
	ID            byte
	Mugshot       byte
	Purpose       byte
	Files         []*File
	Items         []Item
}

type Broadcast struct {
	ExportID     byte // shared revision of town status and directory
	Welcome      Channel
	WelcomeTx    string
	Town         Channel
	TownApu      byte
	TownRadio    byte
	TownNPC      [64]bool
	TownFountain byte
	TownSeason   byte
	Dir          Channel
	Folders      []*Folder
	Extra        []Channel // time channels
	Plaza        []byte    // optional Event Plaza: one SatellaWave <eventplaza> element (see EncodePlaza)
}

var ErrTooBig = errors.New("broadcast too big for the BS-X directory")

// NextLCI is SatellaWave's Program.GetNextLCI().
func NextLCI(used map[uint16]bool) uint16 {
	n := uint32(0x0120)
	for used[uint16(n)] || n == 0x0124 {
		n = (n & 0x1f) | (n >> 3)
		n++
		n = (n | ((n & 0x3e0) << 3) | 0x0020) & 0xffff
	}
	return uint16(n)
}

func findBSHeader(data []byte) int {
	for i := 0; i < len(data)/0x20000; i++ {
		for _, base := range []int{0x7fb0, 0xffb0} {
			off := base + i*0x20000
			if off+48 > len(data) {
				continue
			}
			h := data[off : off+48]
			if h[0x2c]^h[0x2e] == 0xff && h[0x2d]^h[0x2f] == 0xff && (h[0x2a] == 0x33 || h[0x2a] == 0xff) {
				return off
			}
		}
	}
	return -1
}

// programBlocks returns the program's own 128 KiB blocks of a Memory Pack dump in pack order, or nil to keep the
// linear read. A dump of a whole pack that held several programmes keeps each one in the blocks the BIOS allocated,
// listed by the header bitmap at 0x7FD0 (Tamori no Picross 8-13: 0x87 = blocks 0, 1, 2, 7; blocks 3-6 are another
// programme). Reading the size linearly from the header block sends a foreign block and the BIOS refuses the program
// at launch (Error 09). Only a non-contiguous bitmap whose lowest block holds the header and whose blocks all lie in
// the file is gathered: a contiguous one is the linear read already, and extracted files keep their old bitmap.
// Same rule as launcher bsx_export.program_blocks.
func programBlocks(data []byte, off int) []byte {
	h := data[off : off+48]
	bm := h[0x20]
	if bm == 0 || h[0x21] != 0 || h[0x22] != 0 || h[0x23] != 0 {
		return nil
	}
	var blocks []int
	for i := 0; i < 8; i++ {
		if bm>>i&1 == 1 {
			blocks = append(blocks, i)
		}
	}
	if blocks[len(blocks)-1]-blocks[0]+1 == len(blocks) {
		return nil
	}
	if blocks[0] != off>>17 || (blocks[len(blocks)-1]+1)*0x20000 > len(data) {
		return nil
	}
	out := make([]byte, 0, len(blocks)*0x20000)
	for _, i := range blocks {
		out = append(out, data[i*0x20000:(i+1)*0x20000]...)
	}
	return out
}

// SelectProgram returns one programme of a Memory Pack dump as its own file: the 128 KiB blocks of mask (bit i =
// block i), or of the header bitmap when mask is 0, in pack order. off is the programme's BS header (0 = the first
// one the header scan finds). A combined dump (Tamori no Picross 8-13 + Bakushow Mondai, header at 0x67FB0, bitmap
// 0x78) carries a second programme the scan never reaches; manifests select it with files[].program_header. Some
// dumps keep a stale bitmap (Gekkan Coin Toss: 0x21 on a full 1 MiB programme, Error 09 unless all 8 blocks are
// sent); files[].program_blocks overrides it, and the copy's bitmap then names its blocks contiguously, so the
// exporter sends them all. The lowest block must hold the header. Same rule as launcher bsx_export.select_program.
func SelectProgram(data []byte, off int, mask byte) ([]byte, error) {
	if off == 0 {
		if off = findBSHeader(data); off == -1 {
			return nil, errors.New("no BS header in the file")
		}
	}
	if off < 0 || off+48 > len(data) {
		return nil, fmt.Errorf("program header %#x lies outside the %#x-byte file", off, len(data))
	}
	h := data[off : off+48]
	if h[0x2c]^h[0x2e] != 0xff || h[0x2d]^h[0x2f] != 0xff || (h[0x2a] != 0x33 && h[0x2a] != 0xff) {
		return nil, fmt.Errorf("no BS header at %#x", off)
	}
	bm := mask
	if bm == 0 {
		bm = h[0x20]
		if bm == 0 || h[0x21] != 0 || h[0x22] != 0 || h[0x23] != 0 {
			return nil, fmt.Errorf("BS header at %#x has no block bitmap", off)
		}
	}
	var out []byte
	first := -1
	for i := 0; i < 8; i++ {
		if bm>>i&1 == 0 {
			continue
		}
		if first == -1 {
			first = i
		}
		if (i+1)*0x20000 > len(data) {
			return nil, fmt.Errorf("program block %d lies beyond the file", i)
		}
		out = append(out, data[i*0x20000:(i+1)*0x20000]...)
	}
	if first != off>>17 {
		return nil, fmt.Errorf("BS header at %#x is not in the first program block %d", off, first)
	}
	if mask != 0 {
		rel := off - first*0x20000
		out[rel+0x20] = byte(1<<bits.OnesCount8(mask) - 1)
		out[rel+0x21], out[rel+0x22], out[rel+0x23] = 0, 0, 0
	}
	return out, nil
}

// SaveChannelFile writes data split in 32 KiB fragments BSX<LCI>-<n>.bin.
func SaveChannelFile(data []byte, lci uint16, dir string) ([]string, error) {
	n := (len(data) + 32767) / 32768
	if n == 0 {
		n = 1
	}
	var out []string
	for i := 0; i < n; i++ {
		end := (i + 1) * 32768
		if end > len(data) {
			end = len(data)
		}
		chunk := data[i*32768 : end]
		size := len(chunk) + 5
		off := i * 32768
		b := []byte{0, byte(i), byte(size >> 16), byte(size >> 8), byte(size), 1, byte(n), byte(off >> 16), byte(off >> 8), byte(off)}
		b = append(b, chunk...)
		p := filepath.Join(dir, fmt.Sprintf("BSX%04X-%d.bin", lci, i))
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return out, err
		}
		out = append(out, p)
	}
	return out, nil
}

func fixed(b []byte, n int) []byte {
	out := make([]byte, n)
	copy(out, b)
	return out
}

func fileEntry(f *File, size int) []byte {
	c := []byte{f.ID, 0}
	c = append(c, fixed(SJIS(f.Name), 20)...)
	c = append(c, 0)
	d := SJIS(Dialogue(f.Desc, 254))
	c = append(c, byte(len(d)+1))
	c = append(c, d...)
	c = append(c, 0)
	c = append(c, byte(f.Service>>8), byte(f.Service), byte(f.Program>>8), byte(f.Program))
	c = append(c, byte(size>>16), byte(size>>8), byte(size), 0, 0, 0)
	var fl byte
	if !f.AtHome {
		fl |= 1 << 2
	}
	if f.Streamed {
		fl |= 1 << 3
	}
	c = append(c, fl, 0, f.Autostart|f.Dest<<2, 0, 0)
	c = append(c, f.Month<<4, f.Day<<3)
	c = append(c, f.StartH<<3|f.StartM>>3, f.StartM<<5|f.EndH, f.EndM<<2)
	c = append(c, 0, 0, 0, 0, 0, 0)
	return c
}

func linkInclude(entry []byte, next *File) {
	copy(entry[len(entry)-6:], []byte{byte(next.Service >> 8), byte(next.Service), byte(next.Program >> 8), byte(next.Program)})
}

// Export writes the whole broadcast into dir and returns the number of files written.
func Export(b *Broadcast, dir string) (int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	written := 0
	count := func(p []string, err error) error { written += len(p); return err }
	var fileIDs []byte
	var chains [][]*File
	includeCount := 0
	folderCount := len(b.Folders)
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			for _, child := range f.Includes {
				if child == nil || len(child.Includes) > 0 {
					return written, errors.New("invalid nested include chain")
				}
			}
			if len(f.Includes) > 0 {
				chains = append(chains, f.Includes)
				includeCount += len(f.Includes)
			}
		}
	}
	if includeCount > 0 {
		folderCount++
	}
	if includeCount > 255 || folderCount > 255 {
		return written, errors.New("too many include files or folders")
	}
	// directory
	d := []byte{b.ExportID, byte(folderCount), 0, 0, 0}
	for _, fo := range b.Folders {
		if (fo.Purpose == 1 && len(fo.Files) > 0) || (fo.Purpose != 1 && len(fo.Items) > 0) {
			return written, fmt.Errorf("folder %q mixes shop and download entries", fo.Name)
		}
		if len(fo.Files)+len(fo.Items) >= 256 {
			return written, fmt.Errorf("folder %q has more than 255 files", fo.Name)
		}
		d = append(d, 0, byte(len(fo.Files)+len(fo.Items)))
		d = append(d, fixed(SJIS(fo.Name), 20)...)
		d = append(d, 0)
		msg := SJIS(Dialogue(fo.Message, 254))
		d = append(d, byte(len(msg)+1))
		d = append(d, msg...)
		d = append(d, 0, fo.Purpose|fo.Type<<1, fo.ID, 0, 0, fo.Mugshot, 0, 0, 0)
		for _, item := range fo.Items {
			entry, err := itemEntry(item)
			if err != nil {
				return written, err
			}
			d = append(d, entry...)
		}
		for _, f := range fo.Files {
			raw, err := f.content(b.ExportID)
			if err != nil {
				return written, err
			}
			off := findBSHeader(raw)
			size := len(raw)
			check := 2
			if off != -1 {
				h := raw[off : off+48]
				if off&0xffff == 0x7fb0 {
					check = 0
				} else {
					check = 1
				}
				if h[0x20] != 0 && h[0x21] == 0 && h[0x22] == 0 && h[0x23] == 0 {
					size = 0x20000 * bits.OnesCount8(h[0x20])
				}
			}
			limits := map[byte]int{1: 0x80000, 2: 0x100000, 3: 0x80000}
			if lim, ok := limits[f.Dest]; ok && size > lim {
				return written, fmt.Errorf("file %q (%#x bytes) does not fit destination %d", f.Name, size, f.Dest)
			}
			start := 0
			if off != -1 {
				start = off & 0xff0000
				if g := programBlocks(raw, off); g != nil {
					raw, start = g, 0
				}
			}
			arr := make([]byte, size)
			if start < len(raw) {
				copy(arr, raw[start:])
			}
			if check < 2 && f.Dest >= 1 { // flash/PSRAM friendly header
				o := 0x7fd0 | 0x8000*check
				if o+11 <= len(arr) {
					copy(arr[o:o+4], []byte{0xff, 0xff, 0xff, 0xff})
					if arr[o+5] == 0x80 && arr[o+4] == 0 {
						arr[o+4] = 1
					}
					arr[o+6], arr[o+7], arr[o+10] = 0xff, 0xff, 0xff
				}
			}
			if err := count(SaveChannelFile(arr, f.LCI, dir)); err != nil {
				return written, err
			}
			fileIDs = append(fileIDs, f.ID)
			entry := fileEntry(f, size)
			if len(f.Includes) > 0 {
				linkInclude(entry, f.Includes[0])
			}
			d = append(d, entry...)
		}
	}
	if includeCount > 0 {
		d = append(d, 0, byte(includeCount))
		d = append(d, fixed([]byte("Include"), 20)...)
		d = append(d, 0, 14)
		d = append(d, []byte("Include Files")...)
		d = append(d, 0, 4, 0x15, 0, 0, 16, 0, 0, 0)
		for _, chain := range chains {
			for i, f := range chain {
				raw, err := os.ReadFile(f.Path)
				if err != nil {
					return written, err
				}
				limits := map[byte]int{1: 0x80000, 2: 0x100000, 3: 0x80000}
				if lim, ok := limits[f.Dest]; (ok && len(raw) > lim) || len(raw) > 0xffffff {
					return written, errors.New("include file exceeds destination capacity")
				}
				if err := count(SaveChannelFile(raw, f.LCI, dir)); err != nil {
					return written, err
				}
				entry := fileEntry(f, len(raw))
				entry[0] = 1
				if i+1 < len(chain) {
					linkInclude(entry, chain[i+1])
				}
				d = append(d, entry...)
			}
		}
	}
	tail, err := expansionPacket(b.Plaza, len(b.Folders) > 0, len(d))
	if err != nil {
		return written, err
	}
	d = append(d, tail...)
	if len(d) > 0x4000 {
		return written, ErrTooBig
	}
	if err := count(SaveChannelFile(d, b.Dir.LCI, dir)); err != nil {
		return written, err
	}
	// welcome message
	if err := count(SaveChannelFile(append(SJIS(Dialogue(b.WelcomeTx, 99)), 0), b.Welcome.LCI, dir)); err != nil {
		return written, err
	}
	// town status (id 0, no NPC flags)
	t := []byte{0, b.ExportID, b.ExportID, 0, 0, 0, 0, b.TownRadio<<6 | b.TownApu<<4, 0}
	for x := 0; x < 8; x++ {
		var flag byte
		for y := 0; y < 8; y++ {
			if b.TownNPC[x*8+y] {
				flag |= 1 << y
			}
		}
		t = append(t, flag)
	}
	var setup uint16
	if b.TownFountain > 0 && b.TownFountain <= 12 {
		setup |= 1 << (b.TownFountain - 1)
	}
	if b.TownSeason > 0 && b.TownSeason <= 4 {
		setup |= 1 << (b.TownSeason + 11)
	}
	t = append(t, byte(setup), byte(setup>>8), 0, 0, 0, 0, byte(len(fileIDs)))
	t = append(t, fileIDs...)
	if len(t) > 256 {
		return written, errors.New("town status > 256 bytes (too many files)")
	}
	if err := count(SaveChannelFile(t, b.Town.LCI, dir)); err != nil {
		return written, err
	}
	// channel map BSX0124-0.bin
	var order []Channel
	var autos []byte
	add := func(c Channel, a byte) { order = append(order, c); autos = append(autos, a) }
	add(b.Welcome, 0)
	add(b.Town, 0)
	// Per folder: its shop items, then its files (includes first), like SatellaWave. An item is listed as a file
	// channel 1.3.0.0, LCI 0000, autostart/destination 0 (SatellaWave's shop item defaults).
	for _, fo := range b.Folders {
		for range fo.Items {
			add(Channel{Service: 0x0103, Timeout: 10, Type: TypeFile}, 0)
		}
		for _, f := range fo.Files {
			for _, inc := range f.Includes {
				add(inc.Channel, inc.Autostart|inc.Dest<<2)
			}
			add(f.Channel, f.Autostart|f.Dest<<2)
		}
	}
	add(b.Dir, 0)
	for _, c := range b.Extra {
		add(c, 0)
	}
	var services []uint16
	for _, c := range order {
		seen := false
		for _, s := range services {
			seen = seen || s == c.Service
		}
		if !seen {
			services = append(services, c.Service)
		}
	}
	m := []byte{'S', 'F', 0, 0, 0, 0, byte(len(services))}
	var sum byte
	for _, x := range m {
		sum += x
	}
	m = append(m, sum)
	for _, svc := range services {
		n := 0
		for _, c := range order {
			if c.Service == svc {
				n++
			}
		}
		m = append(m, byte(svc>>8), byte(svc), byte(n))
		for i, c := range order {
			if c.Service == svc {
				m = append(m, byte(c.Type), byte(c.Program>>8), byte(c.Program), 0, 0, 0, 0, 0, byte(c.Timeout>>8), byte(c.Timeout), autos[i], byte(c.LCI), byte(c.LCI>>8))
			}
		}
	}
	if len(m) > 1485 {
		return written, errors.New("channel map too big")
	}
	full := append([]byte{0, 0, byte(len(m) >> 16), byte(len(m) >> 8), byte(len(m))}, m...)
	p := filepath.Join(dir, "BSX0124-0.bin")
	if err := os.WriteFile(p, full, 0o644); err != nil {
		return written, err
	}
	return written + 1, nil
}
