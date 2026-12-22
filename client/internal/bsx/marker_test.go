package bsx

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestMarkerROMIsAValidBSFileCarryingItsSignature(t *testing.T) {
	token := MarkerToken("tr_test", 1)
	rom := MarkerROM(5, token, 0x5000)
	if len(rom) != 0x80000 {
		t.Fatalf("size %#x", len(rom))
	}
	if off := findBSHeader(rom); off != 0x7FB0 {
		t.Fatalf("BS header at %#x", off)
	}
	var sum uint16
	for i, b := range rom {
		if i < 0x7FB0 || i >= 0x7FE0 {
			sum += uint16(b)
		}
	}
	if binary.LittleEndian.Uint16(rom[0x7FDE:]) != sum || binary.LittleEndian.Uint16(rom[0x7FDC:]) != ^sum {
		t.Fatal("checksum")
	}
	if rom[0x7FFC] != 0x00 || rom[0x7FFD] != 0x80 || rom[0x7FEC] != 0x00 || rom[0x7FED] != 0x80 {
		t.Fatal("entry vectors must point at $8000")
	}
	sig := MarkerSignature(5, token)
	if len(sig) != 16 || string(rom[0x100:0x110]) != string(sig) {
		t.Fatalf("signature % x", rom[0x100:0x110])
	}
	// The program copies exactly 16 bytes ($8100 -> $7F:F000): CPX #16.
	if rom[65] != 0xE0 || rom[66] != 16 {
		t.Fatal("copy length")
	}
	// Golden value for other clients (RetroXR) porting the generator byte for byte.
	h := sha256.Sum256(rom)
	if got := hex.EncodeToString(h[:]); got != markerGolden {
		t.Fatalf("marker ROM sha256 %s, want %s", got, markerGolden)
	}
}

// markerGolden is sha256(MarkerROM(5, MarkerToken("tr_test", 1), 0x5000)).
const markerGolden = "061b9f063324af57ea64f6044de0acde3530fa7ec94d2d90dd385b461f8ea046"

func TestReadMarkerRejectsDamagedSignatures(t *testing.T) {
	token := MarkerToken("x", 7)
	wram := make([]byte, 0x20000)
	if _, _, ok := ReadMarker(wram); ok {
		t.Fatal("empty WRAM")
	}
	copy(wram[MarkerWRAM:], MarkerSignature(9, token))
	rev, got, ok := ReadMarker(wram)
	if !ok || rev != 9 || got != token {
		t.Fatalf("roundtrip: %v %d %x", ok, rev, got)
	}
	wram[MarkerWRAM+8] ^= 1
	if _, _, ok := ReadMarker(wram); ok {
		t.Fatal("a damaged signature must not count")
	}
	if _, _, ok := ReadMarker(wram[:MarkerWRAM+8]); ok {
		t.Fatal("short WRAM")
	}
	if MarkerToken("x", 7) == MarkerToken("x", 8) || MarkerToken("x", 7) == MarkerToken("y", 7) {
		t.Fatal("tokens must differ per content and airing")
	}
}
