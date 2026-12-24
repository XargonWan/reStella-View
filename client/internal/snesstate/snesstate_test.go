package snesstate

import (
	"fmt"
	"strings"
	"testing"
)

// fakeState builds a savestate with a v14 PPU block holding one 16x16 sprite and one tile in VRAM.
func fakeState(t *testing.T, breakLayout bool) []byte {
	t.Helper()
	ppu := make([]byte, ppuOAMData+544+64)
	vram := make([]byte, 0x10000)
	oam := ppu[ppuOAMData:]
	for n := 0; n < 128; n++ {
		oam[n*4+1] = 0xF0 // parked off screen
		ppu[ppuOBJ+n*ppuOBJSize+3] = 0xF0
	}
	// sprite 0: x=10 y=20 tile 0x12, palette 2, priority 3, h-flip, large (16x16 with size_sel 0)
	copy(oam[0:4], []byte{10, 20, 0x12, 0x40 | 3<<4 | 2<<1})
	oam[512] = 2
	o := ppu[ppuOBJ:]
	o[3] = 20
	o[7] = 0x12
	if breakLayout {
		o[7] = 0x13
	}
	ppu[ppuOBJNameBase] = 0x40             // OBJ base 0x4000
	ppu[ppuCGDATA+2*(128+2*16+1)+1] = 0x1F // sprite palette 2 colour 1 = red
	// tile 0x12, row 0: colour 1 in the leftmost pixel (bitplane 0 bit 7)
	vram[0x4000+0x12*32] = 0x80
	block := func(name string, b []byte) string { return fmt.Sprintf("%s:%06d:", name, len(b)) + string(b) }
	reg := make([]byte, 16)
	reg[regPB], reg[regPC], reg[regPC+1] = 0x80, 0x12, 0x34
	return []byte("#!s9xsnp:0014\n" + block("CPU", make([]byte, 8)) + block("REG", reg) + block("PPU", ppu) + block("VRA", vram) + strings.Repeat("\x00", 40))
}

func TestParseDecodesSpritesAndTiles(t *testing.T) {
	s, err := Parse(fakeState(t, false))
	if err != nil {
		t.Fatal(err)
	}
	if s.PC != 0x801234 || s.OBJBase != 0x4000 {
		t.Fatalf("pc %06X base %04X", s.PC, s.OBJBase)
	}
	sp := s.Sprites()[0]
	if sp.X != 10 || sp.Y != 20 || sp.W != 16 || sp.Tile != 0x12 || sp.Palette != 2 || sp.Priority != 3 || !sp.HFlip || !sp.Visible() {
		t.Fatalf("sprite %+v", sp)
	}
	if got := []int{sp.TileAt(1, 0), sp.TileAt(0, 1), sp.TileAt(1, 1)}; got[0] != 0x13 || got[1] != 0x22 || got[2] != 0x23 {
		t.Fatalf("cells %X", got)
	}
	if s.Sprites()[1].Visible() {
		t.Fatal("parked sprite reported visible")
	}
	if px := s.TilePixels(0x12); px[0] != 1 || px[1] != 0 {
		t.Fatalf("pixels %v", px[:8])
	}
	// h-flipped 16x16: tile 0x12 is drawn in the right half, its pixel 0 at x = 10+8+7
	img := s.Draw()
	if c := img.RGBAAt(25, 20); c.R != 255 || c.A != 255 {
		t.Fatalf("drawn pixel %v", c)
	}
	if c := img.RGBAAt(10, 20); c.A != 0 {
		t.Fatalf("expected transparent at the unflipped spot, got %v", c)
	}
	if b := s.Sheet(-1, 1).Bounds(); b.Dx() != 128 || b.Dy() != 256 {
		t.Fatalf("sheet %v", b)
	}
}

func TestParseRejectsAnotherLayout(t *testing.T) {
	if _, err := Parse(fakeState(t, true)); err == nil {
		t.Fatal("a PPU block whose sprite fields disagree with the OAM must be rejected")
	}
	if _, err := Parse([]byte("not a state")); err == nil {
		t.Fatal("garbage accepted")
	}
}
