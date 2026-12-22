package biospatch

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestApplyIPSRecordsAndRLE(t *testing.T) {
	data := bytes.Repeat([]byte{0xAA}, 16)
	ips := []byte("PATCH")
	ips = append(ips, 0, 0, 2, 0, 3, 'a', 'b', 'c') // 3 bytes at 2
	ips = append(ips, 0, 0, 8, 0, 0, 0, 4, 0x11)    // RLE: 4 x 0x11 at 8
	ips = append(ips, "EOF"...)
	out, err := ApplyIPS(data, ips)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xAA, 0xAA, 'a', 'b', 'c', 0xAA, 0xAA, 0xAA, 0x11, 0x11, 0x11, 0x11, 0xAA, 0xAA, 0xAA, 0xAA}
	if !bytes.Equal(out, want) {
		t.Fatalf("got % x", out)
	}
	if data[2] != 0xAA {
		t.Fatal("input modified in place")
	}
}

func TestApplyIPSRejectsBadPatches(t *testing.T) {
	data := make([]byte, 8)
	for _, ips := range [][]byte{
		[]byte("NOPE00000"),
		[]byte("PATCH\x00\x00\x01\x00\x02a"),     // truncated data
		[]byte("PATCH\x00\x00\x07\x00\x02abEOF"), // past the end
		[]byte("PATCH\x00\x00\x01\x00\x01a"),     // no EOF
	} {
		if _, err := ApplyIPS(data, ips); err == nil {
			t.Fatalf("accepted %q", ips)
		}
	}
}

// The real patch must change only its own text region and never apply to another BIOS.
func TestApplyOnlyToMatchingHash(t *testing.T) {
	other := make([]byte, 0x100000)
	out, ids := Apply(other)
	if len(ids) != 0 || &out[0] != &other[0] {
		t.Fatalf("patched a BIOS with another hash: %v", ids)
	}
}

func TestEmbeddedPatchIsOurTextOnly(t *testing.T) {
	ps, err := Manifest()
	if err != nil || len(ps) == 0 {
		t.Fatal(err)
	}
	for _, p := range ps {
		ips, err := files.ReadFile("patches/" + p.File)
		if err != nil {
			t.Fatal(err)
		}
		if sum(ips) != p.PatchSHA256 {
			t.Fatalf("%s: patch hash differs from the manifest", p.ID)
		}
		if len(ips) > 256 {
			t.Fatalf("%s: %d bytes, a text patch should be tiny", p.ID, len(ips))
		}
		// Every payload byte of every record is printable ASCII or the 0x00 terminator: our English, no BIOS data.
		for i := 5; i+5 <= len(ips)-3; {
			n := int(ips[i+3])<<8 | int(ips[i+4])
			if n == 0 {
				t.Fatalf("%s: RLE record, a text patch has none", p.ID)
			}
			for _, c := range ips[i+5 : i+5+n] {
				if c != 0 && (c < 0x20 || c > 0x7e) {
					t.Fatalf("%s: non-text byte 0x%02x in the payload", p.ID, c)
				}
			}
			i += 5 + n
		}
	}
}

// patches/ must stay identical to the canonical station/bios-patches/.
func TestEmbeddedCopyMatchesStation(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "station", "bios-patches")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Skip("station/bios-patches not present")
	}
	for _, e := range ents {
		want, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		got, err := files.ReadFile("patches/" + e.Name())
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("patches/%s differs from station/bios-patches (copy it over)", e.Name())
		}
	}
}

// With the user's real BIOS (RESTELLA_TEST_BIOS) the patch applies and yields the published result hash.
func TestApplyRealBIOS(t *testing.T) {
	path := os.Getenv("RESTELLA_TEST_BIOS")
	if path == "" {
		t.Skip("set RESTELLA_TEST_BIOS to a BS-X (En) (DRM-Free) dump")
	}
	bios, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	before := append([]byte(nil), bios...)
	out, ids := Apply(bios)
	if len(ids) != 1 || ids[0] != "bsx-en-drmfree-viewnow" {
		t.Fatalf("applied %v", ids)
	}
	if !bytes.Equal(bios, before) {
		t.Fatal("input modified")
	}
	for _, s := range []string{`View it now?\n\n\x04Yes\x12No`, "Hold B to dash a while.\x00", "Keeps your feet fresh.\x00"} {
		if !bytes.Contains(out, []byte(s)) {
			t.Fatalf("English text %q missing", s)
		}
	}
	if bytes.Contains(out[0x44800:0x44A00], []byte{0xF0, 0x43}) {
		t.Fatal("a '?????' item description placeholder is left")
	}
	diff := 0
	for i := range out {
		if out[i] != bios[i] {
			diff++
		}
	}
	if diff > 46+36+36 {
		t.Fatalf("%d bytes changed, budget 118", diff)
	}
}
