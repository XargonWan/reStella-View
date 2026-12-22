package ui

import (
	"strings"
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
)

type fakeCore struct {
	pack bool
	wram []byte
}

func (f fakeCore) HasPack() bool           { return f.pack }
func (f fakeCore) Region(id uint32) []byte { return map[uint32][]byte{memorySystemRAM: f.wram}[id] }

func TestBridgeNeedsThePackAndWRAM(t *testing.T) {
	wram := make([]byte, 0x20000)
	for _, tc := range []struct {
		c    fakeCore
		want bool
	}{
		{fakeCore{true, wram}, true},
		{fakeCore{false, wram}, false},                 // stock core: no bsx subsystem, plain load
		{fakeCore{true, nil}, false},                   // WRAM not exposed
		{fakeCore{true, wram[:bsx.MarkerWRAM]}, false}, // too small to hold the signature
	} {
		if got := bridgeCapable(tc.c); got != tc.want {
			t.Errorf("%v/%d: got %v", tc.c.pack, len(tc.c.wram), got)
		}
	}
	g := &Game{}
	if !g.townOptions().Extended {
		t.Fatal("markers are offered until the core is found unable")
	}
	g.bridgeOff = true
	if g.townOptions().Extended {
		t.Fatal("no markers once the core cannot carry the bridge")
	}
}

// Leaving a game started from a town marker goes back to the town (here: no schedule, so enterTown says so);
// leaving any other game just stops it.
func TestLeavingAnExtendedGameReturnsToTown(t *testing.T) {
	g := &Game{}
	g.leaveGame()
	if g.message != "" {
		t.Fatalf("a plain game must not go to town: %q", g.message)
	}
	g.playing.returnTown = true
	g.leaveGame()
	if !strings.Contains(g.message, "No schedule") {
		t.Fatalf("leaving an extended game must try to enter the town, got %q", g.message)
	}
}
