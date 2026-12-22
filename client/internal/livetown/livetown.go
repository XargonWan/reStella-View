// Package livetown replaces the broadcast of a running BS-X town without a reset.
//
// Evidence (client/cmd/liveswap with the real BIOS and the RetroXR snes9x core): the core opens BSX<LCI>-<n>.bin by
// path every time the BIOS asks for a channel, never caching a file, and the BIOS reads the directory again whenever
// the player walks back into the town (leaving the home menu). It takes the new list only when the directory revision
// (Broadcast.ExportID) differs from the one it holds: the same files with the same revision are ignored. Inside the
// home menu the list is not refreshed until the player goes out and back in.
//
// So an update is: build the next generation in a staging folder with the next revision, then swap it in place of the
// folder the core reads, so the core never sees files of two generations. The folder name stays the same because the
// core keeps the path it was loaded from.
package livetown

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/XargonWan/reStella-View/client/internal/bsx"
)

// Marker is the file in a broadcast folder that names its generation.
const Marker = ".generation"

// Generation identifies one exported broadcast.
type Generation struct {
	Revision    byte   `json:"revision"`    // directory revision handed to the BIOS
	Fingerprint string `json:"fingerprint"` // what was exported, revision excluded
	// Files maps the LCI of every programme file (hex) to what it carries, so the next generation never reuses an
	// LCI for different data: a download running across the swap would otherwise mix fragments of two programmes.
	Files map[string]string `json:"files,omitempty"`
}

// programmes lists the programme files of b, includes too.
func programmes(b *bsx.Broadcast) []*bsx.File {
	var out []*bsx.File
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			out = append(out, f)
			for _, c := range f.Includes {
				if c != nil {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

func identity(f *bsx.File) string { return f.Path + "|" + f.Name }

func lciKey(l uint16) string { return fmt.Sprintf("%04X", l) }

func fileMap(b *bsx.Broadcast) map[string]string {
	m := map[string]string{}
	for _, f := range programmes(b) {
		m[lciKey(f.LCI)] = identity(f)
	}
	return m
}

// remap gives a programme a fresh LCI when the running generation used its LCI for something else.
func remap(b *bsx.Broadcast, old map[string]string) {
	used := map[uint16]bool{b.Welcome.LCI: true, b.Town.LCI: true, b.Dir.LCI: true}
	for _, c := range b.Extra {
		used[c.LCI] = true
	}
	for k := range old {
		var v uint16
		if _, err := fmt.Sscanf(k, "%04X", &v); err == nil {
			used[v] = true
		}
	}
	files := programmes(b)
	for _, f := range files {
		used[f.LCI] = true
	}
	for _, f := range files {
		if id, ok := old[lciKey(f.LCI)]; ok && id != identity(f) {
			f.LCI = bsx.NextLCI(used)
			used[f.LCI] = true
		}
	}
}

// carryOver links into staging the fragments of the running generation's programmes the new one no longer offers,
// so a download that started before the swap still finds every fragment of the same data. The new directory does not
// list them; they are dropped at the swap after this one.
func carryOver(dir, staging string, old, next map[string]string) error {
	for k := range old {
		if _, ok := next[k]; ok {
			continue
		}
		parts, _ := filepath.Glob(filepath.Join(dir, "BSX"+k+"-*.bin"))
		for _, p := range parts {
			dst := filepath.Join(staging, filepath.Base(p))
			if _, err := os.Stat(dst); err == nil {
				continue
			}
			if err := os.Link(p, dst); err != nil {
				data, rerr := os.ReadFile(p)
				if rerr != nil {
					return rerr
				}
				if werr := os.WriteFile(dst, data, 0o644); werr != nil {
					return werr
				}
			}
		}
	}
	return nil
}

// Fingerprint hashes what a broadcast offers, ignoring its revision, so that two builds of the same schedule match.
func Fingerprint(b *bsx.Broadcast) string {
	c := *b
	c.ExportID = 0
	j, err := json.Marshal(&c)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(j)
	return hex.EncodeToString(s[:])
}

// Current reads the generation of the broadcast folder dir (zero value if it has none).
func Current(dir string) Generation {
	var g Generation
	if b, err := os.ReadFile(filepath.Join(dir, Marker)); err == nil {
		_ = json.Unmarshal(b, &g)
	}
	return g
}

// Stamp records the generation of a folder exported by other code (town.PrepareBroadcast), so a later Swap knows it.
func Stamp(dir string, b *bsx.Broadcast) error {
	return writeMarker(dir, Generation{Revision: b.ExportID, Fingerprint: Fingerprint(b), Files: fileMap(b)})
}

func writeMarker(dir string, g Generation) error {
	j, _ := json.Marshal(g)
	return os.WriteFile(filepath.Join(dir, Marker), j, 0o644)
}

// Swap exports b as the next generation of the broadcast folder dir. bios is the BS-X BIOS copied as "BS-X Town.sfc"
// (the core already holds it in memory, but a later reset must find it); revisionPath is the rolling revision shared
// with town.PrepareBroadcast. It returns changed=false and leaves everything alone when dir already offers the same
// broadcast. On any error dir is left as it was.
func Swap(b *bsx.Broadcast, dir string, bios []byte, revisionPath string) (Generation, bool, error) {
	cur := Current(dir)
	fp := Fingerprint(b)
	if fp == "" {
		return cur, false, errors.New("cannot fingerprint the broadcast")
	}
	if cur.Fingerprint == fp {
		return cur, false, nil
	}
	rev := cur.Revision
	if prev, err := os.ReadFile(revisionPath); err == nil && len(prev) == 1 {
		rev = prev[0]
	}
	rev++
	if rev == cur.Revision { // never hand the BIOS the revision it already holds, it would ignore the change
		rev++
	}
	b.ExportID = rev
	remap(b, cur.Files)
	next := Generation{Revision: rev, Fingerprint: fp, Files: fileMap(b)}
	staging := dir + ".next"
	_ = os.RemoveAll(staging)
	if _, err := bsx.Export(b, staging); err != nil {
		_ = os.RemoveAll(staging)
		return cur, false, err
	}
	if err := carryOver(dir, staging, cur.Files, next.Files); err != nil {
		_ = os.RemoveAll(staging)
		return cur, false, err
	}
	if err := os.WriteFile(filepath.Join(staging, "BS-X Town.sfc"), bios, 0o644); err != nil {
		_ = os.RemoveAll(staging)
		return cur, false, err
	}
	if err := writeMarker(staging, next); err != nil {
		_ = os.RemoveAll(staging)
		return cur, false, err
	}
	if err := exchange(staging, dir); err != nil {
		_ = os.RemoveAll(staging)
		return cur, false, err
	}
	_ = os.RemoveAll(staging) // now holds the old generation
	if err := os.WriteFile(revisionPath, []byte{rev}, 0o644); err != nil {
		return next, true, err
	}
	return next, true, nil
}

// renameSwap is the portable exchange: old aside, new in, old back if that fails. Between the two renames the folder
// is missing for an instant; the core then finds no file (the BIOS retries), never a mix of two generations.
func renameSwap(staging, dir string) error {
	aside := dir + ".old"
	_ = os.RemoveAll(aside)
	if err := os.Rename(dir, aside); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return os.Rename(staging, dir)
	}
	if err := os.Rename(staging, dir); err != nil {
		_ = os.Rename(aside, dir)
		return err
	}
	return os.Rename(aside, staging)
}
