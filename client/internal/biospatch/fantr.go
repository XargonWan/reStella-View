package biospatch

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/fanpatch"
)

// Fan translations (patches/fan-translations.json): third-party patches that turn a Japanese BS-X BIOS into an
// English one. The patch is embedded (package fanpatch; kept in station/translation-patches with its licence notice,
// by the user's decision); the download of the author's archive stays only as a fallback, with every hash checked.
// The user's file is never written.

// Translation is one fan-translations.json entry.
type Translation struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	Credit              string `json:"credit"`
	Homepage            string `json:"homepage"`
	Licence             string `json:"licence"`
	URL                 string `json:"url"`
	ArchiveSHA256       string `json:"archive_sha256"`
	Member              string `json:"member"`
	PatchSHA256         string `json:"patch_sha256"`
	SourceName          string `json:"source_name"`
	SourceSHA256        string `json:"source_sha256"`
	OutputSHA256        string `json:"output_sha256"`
	ChecksumFixedSHA256 string `json:"checksum_fixed_sha256"`
}

// Translations lists the fan translations the client knows (tests may replace it).
var Translations = embeddedTranslations

func embeddedTranslations() ([]Translation, error) {
	raw, err := files.ReadFile("patches/fan-translations.json")
	if err != nil {
		return nil, err
	}
	var m struct {
		Translations []Translation `json:"translations"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m.Translations, nil
}

// TranslationFor returns the fan translation whose source is a BIOS with this SHA-256, or nil.
func TranslationFor(sha string) *Translation {
	ts, _ := Translations()
	for i := range ts {
		if ts[i].SourceSHA256 == sha {
			return &ts[i]
		}
	}
	return nil
}

// Fetch downloads url; tests replace it.
var Fetch = func(url string) ([]byte, error) {
	c := &http.Client{Timeout: 30 * time.Second}
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// patchFile returns the verified patch: the copy embedded in the client (station/translation-patches, credited to its
// author), else the cached or downloaded one (fallback for a translation listed before its patch was bundled).
func patchFile(t *Translation, cacheDir string) ([]byte, error) {
	if b, ok := fanpatch.Get(t.PatchSHA256); ok {
		return b, nil
	}
	cached := filepath.Join(cacheDir, "fan-patches", t.PatchSHA256+".bps")
	if b, err := os.ReadFile(cached); err == nil && sum(b) == t.PatchSHA256 {
		return b, nil
	}
	zb, err := Fetch(t.URL)
	if err != nil {
		return nil, fmt.Errorf("download failed: %v", err)
	}
	if sum(zb) != t.ArchiveSHA256 {
		return nil, errors.New("the downloaded patch archive has an unexpected hash")
	}
	zr, err := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != t.Member {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(r, 4<<20))
		r.Close()
		if err != nil {
			return nil, err
		}
		if sum(b) != t.PatchSHA256 {
			return nil, errors.New("the patch inside the archive has an unexpected hash")
		}
		if os.MkdirAll(filepath.Dir(cached), 0o755) == nil {
			tmp := cached + ".tmp"
			if os.WriteFile(tmp, b, 0o644) == nil {
				_ = os.Remove(cached)
				_ = os.Rename(tmp, cached)
			}
		}
		return b, nil
	}
	return nil, fmt.Errorf("%s not found in the archive", t.Member)
}

// FixChecksum returns a copy of a LoROM image with the SNES header checksum (0x7FDC complement, 0x7FDE checksum)
// set to the real 16-bit sum. This is our own computation, no third-party data.
func FixChecksum(rom []byte) []byte {
	out := append([]byte(nil), rom...)
	if len(out) < 0x8000 {
		return out
	}
	copy(out[0x7FDC:], []byte{0xFF, 0xFF, 0, 0})
	var s uint32
	for _, b := range out {
		s += uint32(b)
	}
	binary.LittleEndian.PutUint16(out[0x7FDC:], uint16(s)^0xFFFF)
	binary.LittleEndian.PutUint16(out[0x7FDE:], uint16(s))
	return out
}

// Translate returns the English BIOS made from a Japanese one in memory: the fan translation's BPS patch, then the
// header checksum fix, each step kept only if its output hash is the expected one. Any mismatch or failure returns
// bios unchanged with an error saying why (the caller boots the original and tells the user). bios is never modified.
func Translate(bios []byte, cacheDir string) ([]byte, *Translation, error) {
	t := TranslationFor(sum(bios))
	if t == nil {
		return bios, nil, errors.New("no fan translation is known for this BIOS")
	}
	p, err := patchFile(t, cacheDir)
	if err != nil {
		return bios, t, err
	}
	out, err := ApplyBPS(bios, p)
	if err != nil {
		return bios, t, err
	}
	if sum(out) != t.OutputSHA256 {
		return bios, t, errors.New("the translated BIOS has an unexpected hash")
	}
	if t.ChecksumFixedSHA256 != "" {
		out = FixChecksum(out)
		if sum(out) != t.ChecksumFixedSHA256 {
			return bios, t, errors.New("the translated BIOS has an unexpected hash after the checksum fix")
		}
	}
	return out, t, nil
}

func bpsNum(p []byte, i *int) (uint64, error) {
	var r, s uint64 = 0, 1
	for {
		if *i >= len(p) {
			return 0, errors.New("truncated BPS number")
		}
		x := p[*i]
		*i++
		r += uint64(x&0x7f) * s
		if x&0x80 != 0 {
			return r, nil
		}
		s <<= 7
		r += s
		if s > 1<<56 {
			return 0, errors.New("BPS number too large")
		}
	}
}

// ApplyBPS applies a BPS patch (beat format) and checks its source, target and patch CRC32s.
func ApplyBPS(src, p []byte) ([]byte, error) {
	if len(p) < 4+12 || string(p[:4]) != "BPS1" {
		return nil, errors.New("not a BPS patch")
	}
	foot := len(p) - 12
	if crc32.ChecksumIEEE(p[:len(p)-4]) != binary.LittleEndian.Uint32(p[len(p)-4:]) {
		return nil, errors.New("BPS patch is damaged")
	}
	if crc32.ChecksumIEEE(src) != binary.LittleEndian.Uint32(p[foot:]) {
		return nil, errors.New("BPS patch is for another file")
	}
	i := 4
	ss, err := bpsNum(p, &i)
	if err != nil {
		return nil, err
	}
	ts, err := bpsNum(p, &i)
	if err != nil {
		return nil, err
	}
	ms, err := bpsNum(p, &i)
	if err != nil {
		return nil, err
	}
	if ss != uint64(len(src)) || ts > 64<<20 || uint64(i)+ms > uint64(foot) {
		return nil, errors.New("BPS header does not match")
	}
	i += int(ms)
	out := make([]byte, ts)
	o, srcRel, tgtRel := 0, 0, 0
	for i < foot {
		n, err := bpsNum(p, &i)
		if err != nil {
			return nil, err
		}
		l := int(n>>2) + 1
		if o+l > len(out) {
			return nil, errors.New("BPS writes past the target")
		}
		switch n & 3 {
		case 0: // SourceRead
			if o+l > len(src) {
				return nil, errors.New("BPS reads past the source")
			}
			copy(out[o:], src[o:o+l])
		case 1: // TargetRead
			if i+l > foot {
				return nil, errors.New("truncated BPS data")
			}
			copy(out[o:], p[i:i+l])
			i += l
		default: // SourceCopy / TargetCopy
			d, err := bpsNum(p, &i)
			if err != nil {
				return nil, err
			}
			off := int(d >> 1)
			if d&1 != 0 {
				off = -off
			}
			if n&3 == 2 {
				srcRel += off
				if srcRel < 0 || srcRel+l > len(src) {
					return nil, errors.New("BPS source copy out of range")
				}
				copy(out[o:], src[srcRel:srcRel+l])
				srcRel += l
			} else {
				tgtRel += off
				if tgtRel < 0 || tgtRel >= o {
					return nil, errors.New("BPS target copy out of range")
				}
				for k := 0; k < l; k++ { // may overlap: byte by byte
					out[o+k] = out[tgtRel]
					tgtRel++
				}
			}
		}
		o += l
	}
	if o != len(out) || crc32.ChecksumIEEE(out) != binary.LittleEndian.Uint32(p[foot+4:]) {
		return nil, errors.New("BPS result does not match the patch's target")
	}
	return out, nil
}
