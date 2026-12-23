// Package resolve matches manifests with local files and prepares content for the core.
package resolve

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

type Status int

const (
	Ready Status = iota
	MissingROM
	MissingBIOS
	DownloadRequired
	Unsupported
)

func (s Status) String() string {
	return [...]string{"Ready", "Missing ROM", "Missing BIOS", "Download required", "Unsupported content"}[s]
}

type Missing struct {
	Kind                          string // rom | bios
	Title, Region, Revision, Name string
	SHA256, SHA1, CRC32           string
	// NeedsUpdate: the original this translation is made from is here, but the station publishes a patch this client
	// does not carry (a newer patch than the build). Only a client update can make it; the user has nothing to find.
	NeedsUpdate bool
}

type Result struct {
	Status  Status
	Missing []Missing
	Files   []scan.Hit
	// Companions are the files an MSU-1 pack keeps next to its ROM (the .msu data and the .pcm audio tracks), found by
	// exact name and size in the ROM's folder. Hashing gigabytes at every scan is not an option; the ROM carries the
	// identity. A pack whose companions are not all there still plays, without its music: AudioMissing says how many.
	Companions   []Companion
	AudioMissing []string
	// AudioBad are companions with the right name and size whose hash is NOT the published one (a damaged or other copy).
	// They are not in Companions and are never given to the core. AudioUnverified counts the ones not hashed yet.
	AudioBad        []string
	AudioUnverified int
}

// Companion is one found companion file that may be given to the core.
type Companion struct {
	Name, Path string
	Size       int64
	State      State
}

// Check never says where to get a missing file; it only describes it.
func Check(m station.Manifest, ix *scan.Index, systemDir string) Result {
	if m.LoadMode == "placeholder" || (m.Core.ID != "" && m.Core.ID != "snes9x") || len(m.Files) == 0 && m.Bios == nil {
		return Result{Status: Unsupported}
	}
	var r Result
	for _, f := range m.Files {
		if f.Source != "user_provided" {
			r.Status = DownloadRequired
			continue
		}
		if f.Role == "data" || f.Role == "audio" {
			continue // an MSU-1 companion: looked for beside the ROM below, never in the hash index
		}
		h, ok := ix.Lookup(f.SHA256)
		if !ok {
			h, ok = patchSource(m, f, ix)
		}
		if ok {
			if f.ProgramHeader > 0 || f.ProgramBlocks > 0 {
				p, err := SelectProgram(h, f.ProgramHeader, f.ProgramBlocks)
				if err != nil {
					r.Missing = append(r.Missing, Missing{Kind: "rom", Title: m.Title, Region: m.Region, Revision: m.Revision, Name: f.Name, SHA256: f.SHA256, SHA1: f.SHA1, CRC32: f.CRC32})
					continue
				}
				h = p
			}
			r.Files = append(r.Files, h)
		} else {
			r.Missing = append(r.Missing, Missing{Kind: "rom", Title: m.Title, Region: m.Region, Revision: m.Revision, Name: f.Name, SHA256: f.SHA256, SHA1: f.SHA1, CRC32: f.CRC32,
				NeedsUpdate: patchMissing(m, f, ix)})
		}
	}
	if m.Bios != nil {
		if _, err := os.Stat(filepath.Join(systemDir, m.Bios.Name)); err != nil {
			r.Missing = append(r.Missing, Missing{Kind: "bios", Name: m.Bios.Name, Region: m.Region})
		}
	}
	if len(r.Files) > 0 {
		r.findCompanions(m)
	}
	switch {
	case hasKind(r.Missing, "rom"):
		r.Status = MissingROM
	case hasKind(r.Missing, "bios"):
		r.Status = MissingBIOS
	}
	return r
}

func hasKind(ms []Missing, k string) bool {
	for _, m := range ms {
		if m.Kind == k {
			return true
		}
	}
	return false
}

// SelectProgram gives one programme of a Memory Pack dump (manifest files[].program_header / program_blocks, see
// bsx.SelectProgram) as a file of its own in the cache (cache/content/<sha256>/program-<off>-<blocks>.bs), so the
// town exports it like any single-programme ROM. Size is the programme's. Same rule as launcher resolve.materialize.
func SelectProgram(h scan.Hit, off, blocks int) (scan.Hit, error) {
	if blocks < 0 || blocks > 0xff {
		return h, fmt.Errorf("program_blocks %#x is not a block bitmap", blocks)
	}
	out := filepath.Join(config.Sub("cache"), "content", h.SHA256, fmt.Sprintf("program-%x-%02x.bs", off, blocks))
	if st, err := os.Stat(out); err == nil {
		return scan.Hit{Path: out, SHA256: h.SHA256, SHA1: h.SHA1, CRC32: h.CRC32, Size: int(st.Size())}, nil
	}
	src, err := Materialize(h)
	if err != nil {
		return h, err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return h, err
	}
	if len(data)%1024 == 512 {
		data = data[512:] // copier header: the offset counts in the content, as the hash does
	}
	prog, err := bsx.SelectProgram(data, off, byte(blocks))
	if err != nil {
		return h, err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return h, err
	}
	if err := os.WriteFile(out+".part", prog, 0o644); err != nil {
		return h, err
	}
	if err := os.Rename(out+".part", out); err != nil {
		return h, err
	}
	return scan.Hit{Path: out, SHA256: h.SHA256, SHA1: h.SHA1, CRC32: h.CRC32, Size: len(prog)}, nil
}

// Materialize returns a file path the core can read. Zip members go to the cache (basename only, size capped,
// atomic write); original files are never modified. A translation hit (PatchSHA256) is made here, in the cache.
func Materialize(h scan.Hit) (string, error) {
	if h.PatchSHA256 != "" {
		return materializePatched(h)
	}
	if h.Member == "" {
		return h.Path, nil
	}
	base := filepath.Base(filepath.FromSlash(h.Member))
	if base == "." || base == ".." || base == string(filepath.Separator) {
		return "", errors.New("unsafe archive member name")
	}
	out := filepath.Join(config.Sub("cache"), "content", h.SHA256, base)
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	z, err := zip.OpenReader(h.Path)
	if err != nil {
		return "", err
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != h.Member {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return "", err
		}
		tmp := out + ".part"
		w, err := os.Create(tmp)
		if err != nil {
			return "", err
		}
		_, cerr := io.Copy(w, io.LimitReader(rc, 16<<20))
		w.Close()
		if cerr != nil {
			os.Remove(tmp)
			return "", cerr
		}
		return out, os.Rename(tmp, out)
	}
	return "", errors.New("archive member not found")
}

// findCompanions looks for the pack's .msu/.pcm files, by exact name and size, in the folder of the found ROM. A ROM
// inside a ZIP has no folder of its own: its companions cannot be beside it.
func (r *Result) findCompanions(m station.Manifest) {
	dir := ""
	if h := r.Files[0]; h.Member == "" {
		dir = filepath.Dir(h.Path)
	}
	for _, f := range m.Files {
		if f.Source != "user_provided" || (f.Role != "data" && f.Role != "audio") {
			continue
		}
		p := filepath.Join(dir, safeBase(f.Name))
		st, err := os.Stat(p)
		if dir == "" || err != nil || st.IsDir() || (f.Size != 0 && st.Size() != f.Size) {
			r.AudioMissing = append(r.AudioMissing, f.Name)
			continue
		}
		c := Companion{Name: f.Name, Path: p, Size: st.Size(), State: Unverified}
		if sum, ok := memoLookup(p, st); ok && f.SHA256 != "" {
			if strings.EqualFold(sum, f.SHA256) {
				c.State = Verified
			} else {
				r.AudioBad = append(r.AudioBad, f.Name)
				continue
			}
		}
		if c.State == Unverified {
			r.AudioUnverified++
		}
		r.Companions = append(r.Companions, c)
	}
}

func safeBase(n string) string { return filepath.Base(filepath.FromSlash(n)) }

// Launchable returns the path to hand to the core. For a plain ROM that is Materialize's answer. For an MSU-1 pack
// whose ROM is not named as the pack names it (a renamed file, or a ZIP member), Snes9x could not find the tracks,
// so a folder is made under the cache with the ROM and every companion linked under the names the pack uses.
func Launchable(m station.Manifest, r Result) (string, error) {
	if len(r.Files) == 0 {
		return "", errors.New("no ROM")
	}
	h := r.Files[0]
	romName := ""
	for _, f := range m.Files {
		if f.Role == "rom" || f.Role == "" {
			romName = safeBase(f.Name)
			break
		}
	}
	inPlace := h.Member == "" && filepath.Base(h.Path) == romName && len(r.AudioBad) == 0
	if len(r.Companions) == 0 && len(r.AudioBad) == 0 || inPlace {
		return Materialize(h)
	}
	rom, err := Materialize(h)
	if err != nil {
		return "", err
	}
	// One folder per ROM and per set of good companions: a track that failed its check is simply not in it.
	key := sha256.New()
	for _, c := range r.Companions {
		key.Write([]byte(c.Name + "\x00"))
	}
	dir := filepath.Join(config.Sub("cache"), "msu", h.SHA256[:16]+"-"+hex.EncodeToString(key.Sum(nil))[:12])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	link := func(src, name string) error {
		dst := filepath.Join(dir, safeBase(name))
		if _, err := os.Lstat(dst); err == nil {
			return nil // already linked
		}
		if err := os.Symlink(src, dst); err == nil {
			return nil
		}
		if err := os.Link(src, dst); err == nil {
			return nil
		}
		return copyFile(src, dst)
	}
	if err := link(rom, romName); err != nil {
		return "", err
	}
	for _, c := range r.Companions {
		if err := link(c.Path, c.Name); err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, romName), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst + ".part")
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst + ".part")
		return err
	}
	out.Close()
	return os.Rename(dst+".part", dst)
}
