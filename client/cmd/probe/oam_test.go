package main

import (
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/snesstate"
)

func TestOAMTextListsVisibleSpritesWithTheirCells(t *testing.T) {
	s := &snesstate.State{OAM: make([]byte, 544), VRAM: make([]byte, 0x10000)}
	for n := 0; n < 128; n++ {
		s.OAM[n*4+1] = 0xF0
	}
	copy(s.OAM, []byte{40, 50, 0x2A, 0x0C}) // palette 6
	s.OAM[512] = 2                          // large = 16x16 at size_sel 0
	txt := oamText(s)
	if !strings.Contains(txt, "0\t40\t50\t16\t16\t02A\t6\t0\t-\t02A 02B | 03A 03B") || strings.Count(txt, "\n") != 4 || !strings.Contains(txt, "bg1 map 0000 char 0000") {
		t.Fatalf("%q", txt)
	}
}
