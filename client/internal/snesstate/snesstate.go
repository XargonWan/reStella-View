// Package snesstate reads the parts of a Snes9x savestate ("#!s9xsnp" blocks) that translation tooling
// needs and the libretro memory API does not expose: the sprite table (OAM), the palette (CGRAM), the
// OBJ settings and the CPU registers. It also renders sprites from VRAM, so text drawn as sprites can be
// located (cmd/probe -oam).
package snesstate

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"strconv"
)

// Offsets of the fields inside the "PPU" block of snapshot version 14 (snapshot.cpp SnapPPU: every
// field is written big-endian with its C size, in table order).
const (
	ppuCGDATA      = 64   // uint16[256]
	ppuOBJ         = 576  // 128 x SOBJ {HPos i16, VPos u16, HFlip, VFlip, Name u16, Priority, Palette, Size}
	ppuOBJSize     = 11   // bytes per SOBJ
	ppuOBJNameBase = 1987 // uint16, VRAM byte address
	ppuOBJNameSel  = 1989 // uint16, extra byte gap of the second table
	ppuOBJSizeSel  = 1991 // uint8, OBSEL size bits
	ppuOAMData     = 2003 // uint8[544]
	regPB, regPC   = 0, 14
	ppuBGMode      = 58 // uint8 (after VMA 10 bytes, WRAM u32, BG[4])
	ppuBG          = 14 // 4 x {SCBase u16, HOffset u16, VOffset u16, BGSize u8, NameBase u16, SCSize u16}
	ppuBGSize      = 11
)

// BG is one background layer's settings (VRAM byte addresses).
type BG struct {
	MapBase, CharBase, MapSize, HOffset, VOffset int
	Tile16                                       bool
}

// State is the decoded subset of a savestate.
type State struct {
	Version    int
	OAM        []byte // 544 bytes: 128 x 4 low table + 32 high table
	CGRAM      [256]uint16
	VRAM       []byte // 64 KiB
	OBJBase    int    // VRAM byte address of sprite tile 0
	OBJGap     int    // OBSEL name-select bytes (second table starts at OBJBase + 0x2000 + OBJGap)
	OBJSizeSel int
	PC         uint32 // PBPC when the state was taken
	BGMode     int
	BGs        [4]BG
}

// Blocks splits a savestate into its named blocks.
func Blocks(b []byte) (int, map[string][]byte, error) {
	nl := bytes.IndexByte(b, '\n')
	if !bytes.HasPrefix(b, []byte("#!s9xsnp:")) || nl < 0 {
		return 0, nil, errors.New("not a Snes9x savestate")
	}
	ver, err := strconv.Atoi(string(b[len("#!s9xsnp:"):nl]))
	if err != nil {
		return 0, nil, fmt.Errorf("savestate version: %w", err)
	}
	out := map[string][]byte{}
	for p := nl + 1; p+11 <= len(b); {
		name, sz := string(b[p:p+3]), 0
		if string(b[p+4:p+10]) == "------" {
			return 0, nil, errors.New("packed block size not supported")
		}
		sz, err = strconv.Atoi(string(b[p+4 : p+10]))
		if err != nil || p+11+sz > len(b) {
			break // trailing padding (libretro pads to retro_serialize_size)
		}
		out[name] = b[p+11 : p+11+sz]
		p += 11 + sz
	}
	return ver, out, nil
}

// Parse decodes OAM, palette, VRAM, OBJ settings and PC. It checks the OAM offset against the decoded
// sprite fields Snes9x also stores, so a layout change in a future core fails loudly instead of giving
// wrong sprites.
func Parse(b []byte) (*State, error) {
	ver, bl, err := Blocks(b)
	if err != nil {
		return nil, err
	}
	ppu := bl["PPU"]
	if len(ppu) < ppuOAMData+544 {
		return nil, errors.New("savestate has no usable PPU block")
	}
	s := &State{Version: ver, OAM: append([]byte(nil), ppu[ppuOAMData:ppuOAMData+544]...), VRAM: bl["VRA"]}
	for i := range s.CGRAM {
		s.CGRAM[i] = uint16(ppu[ppuCGDATA+2*i])<<8 | uint16(ppu[ppuCGDATA+2*i+1])
	}
	s.OBJBase = int(ppu[ppuOBJNameBase])<<8 | int(ppu[ppuOBJNameBase+1])
	s.OBJGap = int(ppu[ppuOBJNameSel])<<8 | int(ppu[ppuOBJNameSel+1])
	s.OBJSizeSel = int(ppu[ppuOBJSizeSel] & 7)
	s.BGMode = int(ppu[ppuBGMode] & 7)
	for i := range s.BGs {
		o := ppu[ppuBG+i*ppuBGSize:]
		w := func(k int) int { return int(o[k])<<8 | int(o[k+1]) }
		s.BGs[i] = BG{MapBase: 2 * w(0), HOffset: w(2), VOffset: w(4), Tile16: o[6] != 0, CharBase: 2 * w(7), MapSize: w(9)}
	}
	for n := 0; n < 128; n++ {
		o := ppu[ppuOBJ+n*ppuOBJSize:]
		vpos := int(o[2])<<8 | int(o[3])
		name := int(o[6])<<8 | int(o[7])
		if vpos != int(s.OAM[n*4+1]) || name != int(s.OAM[n*4+2])|int(s.OAM[n*4+3]&1)<<8 {
			return nil, fmt.Errorf("PPU block layout differs from snapshot v14 (sprite %d)", n)
		}
	}
	if r := bl["REG"]; len(r) >= regPC+2 {
		s.PC = uint32(r[regPB])<<16 | uint32(r[regPC])<<8 | uint32(r[regPC+1])
	}
	return s, nil
}

// sizes are the OBSEL small/large sprite sizes (width, height).
var sizes = [8][2][2]int{
	{{8, 8}, {16, 16}}, {{8, 8}, {32, 32}}, {{8, 8}, {64, 64}}, {{16, 16}, {32, 32}},
	{{16, 16}, {64, 64}}, {{32, 32}, {64, 64}}, {{16, 32}, {32, 64}}, {{16, 32}, {32, 32}},
}

// Sprite is one OAM entry.
type Sprite struct {
	Index, X, Y, W, H   int
	Tile                int // 9-bit name (0-511)
	Palette, Priority   int
	HFlip, VFlip, Large bool
}

// Sprites decodes the 128 OAM entries.
func (s *State) Sprites() []Sprite {
	out := make([]Sprite, 128)
	for n := range out {
		lo := s.OAM[n*4 : n*4+4]
		hi := s.OAM[512+n/4] >> (2 * (n % 4))
		x := int(lo[0]) | int(hi&1)<<8
		if x >= 256 {
			x -= 512
		}
		large := hi&2 != 0
		sz := sizes[s.OBJSizeSel][0]
		if large {
			sz = sizes[s.OBJSizeSel][1]
		}
		out[n] = Sprite{Index: n, X: x, Y: int(lo[1]), W: sz[0], H: sz[1], Tile: int(lo[2]) | int(lo[3]&1)<<8,
			Palette: int(lo[3]>>1) & 7, Priority: int(lo[3]>>4) & 3, HFlip: lo[3]&0x40 != 0, VFlip: lo[3]&0x80 != 0, Large: large}
	}
	return out
}

// Visible reports whether a sprite can show on a 224-line screen (Y wraps at 256).
func (sp Sprite) Visible() bool {
	return sp.X > -sp.W && sp.X < 256 && (sp.Y < 224 || sp.Y+sp.H > 256)
}

// TileAt is the 9-bit tile of cell (cx, cy) of a sprite (rows/columns wrap inside a 16x16 table).
func (sp Sprite) TileAt(cx, cy int) int {
	return sp.Tile&0x100 | (sp.Tile+cx)&0x0F | (sp.Tile&0xF0+cy<<4)&0xF0
}

// tileAddr is the VRAM byte address of a 9-bit sprite tile.
func (s *State) tileAddr(t int) int {
	a := s.OBJBase + (t&0xFF)*32
	if t&0x100 != 0 {
		a += 0x2000 + s.OBJGap
	}
	return a & 0xFFFF
}

// TilePixels returns the 8x8 colour indices (0-15) of a sprite tile.
func (s *State) TilePixels(t int) [64]byte {
	var px [64]byte
	a := s.tileAddr(t)
	for y := 0; y < 8; y++ {
		p0, p1 := s.VRAM[(a+2*y)&0xFFFF], s.VRAM[(a+2*y+1)&0xFFFF]
		p2, p3 := s.VRAM[(a+16+2*y)&0xFFFF], s.VRAM[(a+16+2*y+1)&0xFFFF]
		for x := 0; x < 8; x++ {
			bit := uint(7 - x)
			px[y*8+x] = (p0>>bit)&1 | (p1>>bit)&1<<1 | (p2>>bit)&1<<2 | (p3>>bit)&1<<3
		}
	}
	return px
}

// RGB converts a BGR555 colour.
func RGB(c uint16) color.RGBA {
	e := func(v uint16) uint8 { return uint8(v<<3 | v>>2) }
	return color.RGBA{e(c & 31), e(c >> 5 & 31), e(c >> 10 & 31), 255}
}

func (s *State) objColor(pal int, ci byte) color.RGBA {
	if pal < 0 { // grey ramp, for sheets
		v := ci * 17
		return color.RGBA{v, v, v, 255}
	}
	return RGB(s.CGRAM[128+pal*16+int(ci)])
}

// Sheet renders all 512 sprite tiles as a 16x32 grid (tile t at column t%16, row t/16), each cell
// scale x scale pixels, in the given sprite palette (0-7) or grey when pal < 0. Index 0 stays black.
func (s *State) Sheet(pal, scale int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 16*8*scale, 32*8*scale))
	for t := 0; t < 512; t++ {
		px := s.TilePixels(t)
		ox, oy := t%16*8*scale, t/16*8*scale
		for i, ci := range px {
			c := color.RGBA{0, 0, 0, 255}
			if ci != 0 {
				c = s.objColor(pal, ci)
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(ox+i%8*scale+dx, oy+i/8*scale+dy, c)
				}
			}
		}
	}
	return img
}

// Draw renders the visible sprites on a transparent 256x224 canvas, lowest OAM index on top (SNES order).
func (s *State) Draw() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 256, 224))
	sp := s.Sprites()
	for n := len(sp) - 1; n >= 0; n-- {
		o := sp[n]
		if !o.Visible() {
			continue
		}
		for cy := 0; cy < o.H/8; cy++ {
			for cx := 0; cx < o.W/8; cx++ {
				tx, ty := cx, cy
				if o.HFlip {
					tx = o.W/8 - 1 - cx
				}
				if o.VFlip {
					ty = o.H/8 - 1 - cy
				}
				px := s.TilePixels(o.TileAt(tx, ty))
				for i, ci := range px {
					if ci == 0 {
						continue
					}
					x, y := i%8, i/8
					if o.HFlip {
						x = 7 - x
					}
					if o.VFlip {
						y = 7 - y
					}
					X, Y := o.X+cx*8+x, (o.Y+cy*8+y)&0xFF
					if X >= 0 && X < 256 && Y < 224 {
						img.SetRGBA(X, Y, s.objColor(o.Palette, ci))
					}
				}
			}
		}
	}
	return img
}
