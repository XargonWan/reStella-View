package bsx

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type goldenRepo struct {
	Channels []struct {
		Name      string `xml:"name,attr"`
		Directory struct {
			Folders []struct {
				Name    string `xml:"name,attr"`
				Message string `xml:"message,attr"`
				ID      byte   `xml:"id,attr"`
				Mugshot byte   `xml:"mugshot,attr"`
			} `xml:"folder"`
		} `xml:"directory"`
		Message string `xml:"message"`
	} `xml:"channel"`
}

var plazaElement = regexp.MustCompile(`(?s)<eventplaza .*?</eventplaza>`)

// The SatellaWave export of testdata/plaza/<case>/repo.xml (tools/plaza/make_goldens.py), byte for byte.
func TestPlazaMatchesSatellaWave(t *testing.T) {
	for _, c := range []string{"basic", "padded", "still"} {
		t.Run(c, func(t *testing.T) {
			dir := filepath.Join("testdata", "plaza", c)
			src, err := os.ReadFile(filepath.Join(dir, "repo.xml"))
			if err != nil {
				t.Fatal(err)
			}
			var repo goldenRepo
			if err := xml.Unmarshal(src, &repo); err != nil {
				t.Fatal(err)
			}
			fo := repo.Channels[2].Directory.Folders[0]
			b := &Broadcast{
				Welcome: Channel{Service: 0x0101, Program: 0x0004, Name: "Welcome Message", LCI: 0x120, Timeout: 10, Type: TypeMessage}, WelcomeTx: repo.Channels[0].Message,
				Town: Channel{Service: 0x0101, Program: 0x0005, Name: "Town Status", LCI: 0x121, Timeout: 10, Type: TypeTown}, TownApu: 3,
				Dir:     Channel{Service: 0x0101, Program: 0x0006, Name: "Directory", LCI: 0x122, Timeout: 10, Type: TypeDirectory},
				Folders: []*Folder{{Name: fo.Name, Message: fo.Message, ID: fo.ID, Mugshot: fo.Mugshot}},
				Extra:   []Channel{{Service: 0x0101, Program: 0x0008, Name: "Time Channel [BS-X]", Timeout: 10}, {Service: 0x0102, Program: 0x0030, Name: "Time Channel [Game]", Timeout: 10}},
				Plaza:   plazaElement.Find(src),
			}
			out := t.TempDir()
			if _, err := Export(b, out); err != nil {
				t.Fatal(err)
			}
			// Goldens are *.bin.golden: *.bin is blocked in the repo (scripts/check_no_roms.py).
			want, _ := filepath.Glob(filepath.Join(dir, "*.bin.golden"))
			got, _ := filepath.Glob(filepath.Join(out, "*.bin"))
			if len(want) == 0 || len(got) != len(want) {
				t.Fatalf("files: got %d, want %d", len(got), len(want))
			}
			for _, w := range want {
				a, _ := os.ReadFile(w)
				name := strings.TrimSuffix(filepath.Base(w), ".golden")
				g, err := os.ReadFile(filepath.Join(out, name))
				if err != nil || !bytes.Equal(a, g) {
					t.Errorf("%s differs from SatellaWave", name)
				}
			}
		})
	}
}

func TestPlazaRejectsBadInput(t *testing.T) {
	good, err := os.ReadFile(filepath.Join("testdata", "plaza", "plaza.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EncodePlaza(good, 0); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		bytes.Replace(good, []byte("<door>"), []byte("<door>2"), 1),
		bytes.Replace(good, []byte("<map>"), []byte("<map>00"), 1),
		[]byte(`<!DOCTYPE x><eventplaza/>`),
		[]byte(`<folder/>`),
	} {
		if _, err := EncodePlaza(bad, 0); err == nil {
			t.Errorf("accepted %.40q", bad)
		}
	}
	if _, err := expansionPacket(good, false, 0); err == nil {
		t.Error("a plaza with no folder must be refused, like SatellaWave warns")
	}
}
