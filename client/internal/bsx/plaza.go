package bsx

// Event Plaza expansion: port of launcher/restella_launcher/event_plaza.py (encode_plaza, expansion_packet), itself
// a port of SatellaWave's EventPlaza export (ChannelClass.cs / Program.cs ExportBSX, MIT). The output must stay byte
// identical to SatellaWave: testdata/plaza holds its own export of a synthetic plaza (tools/plaza/make_goldens.py).

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
)

// ErrPlaza reports an Event Plaza that SatellaWave could not export either.
var ErrPlaza = errors.New("invalid Event Plaza")

type plazaTile struct {
	X   string `xml:"x,attr"`
	Y   string `xml:"y,attr"`
	BG1 string `xml:"bg1tile,attr"`
	BG2 string `xml:"bg2tile,attr"`
}

type plazaFrame struct {
	Duration string      `xml:"duration,attr"`
	Tiles    []plazaTile `xml:"tile"`
}

type plazaXML struct {
	XMLName    xml.Name     `xml:"eventplaza"`
	Name       string       `xml:"name,attr"`
	Palette    string       `xml:"palette"`
	Map        string       `xml:"map"`
	Frames     []plazaFrame `xml:"animation>frame"`
	Tiles      string       `xml:"tiles"`
	Tileset    string       `xml:"tileset"`
	Collisions string       `xml:"collisions"`
	Door       string       `xml:"door"`
}

func le16(out []byte, v ...int) []byte {
	for _, x := range v {
		out = binary.LittleEndian.AppendUint16(out, uint16(x))
	}
	return out
}

func sized(out, data []byte) []byte { return append(le16(out, len(data)), data...) }

// EncodePlaza encodes one <eventplaza> element (SatellaWave repository format) as the payload of expansion chunk 1.
// chunkOffset is the absolute directory offset of the payload: SatellaWave pads the animation block by it.
func EncodePlaza(src []byte, chunkOffset int) ([]byte, error) {
	if bytes.Contains(bytes.ToUpper(src), []byte("<!DOCTYPE")) {
		return nil, ErrPlaza
	}
	var p plazaXML
	if err := xml.Unmarshal(src, &p); err != nil {
		return nil, ErrPlaza
	}
	dec := func(s string) ([]byte, error) { return base64.StdEncoding.Strict().DecodeString(s) }
	palette, e1 := dec(p.Palette)
	tiles, e2 := dec(p.Tiles)
	tileset, e3 := dec(p.Tileset)
	collision, e4 := dec(p.Collisions)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return nil, ErrPlaza
	}
	if len(palette) != 48 || len(p.Map) != 112 || len(p.Door) != 28 || strings.Trim(p.Door, "01") != "" {
		return nil, ErrPlaza
	}
	if len(tileset)%8 != 0 || len(collision) < len(tileset)/8 {
		return nil, ErrPlaza
	}
	name := SJIS(p.Name)
	if len(name) > 16 {
		name = name[:16] // SatellaWave copies 16 raw bytes, a cut double-byte character included
	}
	out := append(fixed(name, 16), 0)
	for i := 0; i < 48; i += 3 {
		out = le16(out, int(palette[i])*31/255|int(palette[i+1])*31/255<<5|int(palette[i+2])*31/255<<10)
	}
	for i := 0; i < 28; i++ {
		v, err := strconv.ParseUint(p.Map[i*4:i*4+4], 16, 16)
		if err != nil {
			return nil, ErrPlaza
		}
		if p.Door[i] == '1' {
			v |= 0x8000
		}
		out = le16(out, int(v))
	}
	num := func(s string, base int) (int, error) {
		v, err := strconv.ParseUint(s, base, 16)
		return int(v), err
	}
	var anim []byte
	if len(p.Frames) == 0 {
		anim = []byte{0xff, 0xff}
	} else {
		anim = make([]byte, 4+4*len(p.Frames))
		anim = append(anim, 0xfe, 0xff)
		for i, f := range p.Frames {
			d, err := num(f.Duration, 10)
			if err != nil {
				return nil, ErrPlaza
			}
			binary.LittleEndian.PutUint16(anim[4+4*i:], uint16(len(out)+2+len(anim)))
			binary.LittleEndian.PutUint16(anim[6+4*i:], uint16(d))
			for _, t := range f.Tiles {
				x, ex := num(t.X, 10)
				y, ey := num(t.Y, 10)
				b1, e1 := num(t.BG1, 16)
				b2, e2 := num(t.BG2, 16)
				if ex != nil || ey != nil || e1 != nil || e2 != nil {
					return nil, ErrPlaza
				}
				anim = le16(anim, x, y, b1, b2)
			}
			anim = append(anim, 0x00, 0x80)
		}
	}
	// SatellaWave pads so that the tile data never starts at offset 0x00 or 0x01 of a 256-byte page (BS-X copy bug).
	if pad := (chunkOffset + len(out) + 2 + len(anim) + 2) & 0xff; pad <= 1 {
		anim = append(anim, make([]byte, 2-pad)...)
	}
	out = sized(out, anim)
	out = sized(out, tiles)
	var set []byte
	for i := 0; i+1 < len(tileset); i += 2 {
		v := int(binary.LittleEndian.Uint16(tileset[i:])) &^ 0x2000
		if collision[i/8]&0x20 != 0 { // priority comes from the collision byte of the metatile
			v |= 0x2000
		}
		set = le16(set, v)
	}
	out = sized(out, set)
	out = sized(out, collision)
	var doors []byte
	for i := 0; i < 28; i++ {
		if p.Door[i] == '1' {
			doors = append(doors, byte(6+i%4), byte(13+i/4))
		}
	}
	return sized(out, append(doors, 0xff, 0xff)), nil
}

// expansionPacket is the directory tail: one expansion entry holding the Event Plaza chunk, or a single 0 byte
// when there is no plaza. offset is the directory length before it.
func expansionPacket(plaza []byte, hasFolders bool, offset int) ([]byte, error) {
	if len(plaza) == 0 {
		return []byte{0}, nil
	}
	if !hasFolders {
		return nil, errors.New("directory expansions require at least one folder")
	}
	payload, err := EncodePlaza(plaza, offset+5+3)
	if err != nil {
		return nil, err
	}
	if len(payload) > 0xffff {
		return nil, errors.New("plaza chunk too large")
	}
	body := append([]byte{1}, le16(nil, len(payload))...)
	body = append(append(body, payload...), 0)
	return append([]byte{1, 0, 0, byte(len(body) >> 8), byte(len(body))}, body...), nil
}
