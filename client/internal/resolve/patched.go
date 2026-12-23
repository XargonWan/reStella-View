package resolve

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/XargonWan/reStella-View/client/internal/biospatch"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/fanpatch"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

// Translations made from the user's own dump (manifest `patches`, docs/wiki/Translation-patches.md): when the
// translated ROM itself is not in the index but the Japanese original is, and the client carries the patch, the
// programme counts as found. Check stays cheap (it runs every frame): it only looks up hashes and stats the cache.
// Materialize then applies the patch to a copy of the original, keeps the result only if its SHA-256 is the
// published one, and caches it as cache/content/<result sha256>/translated.sfc. The user's file is never written.

// Patch lookup, replaced by tests (the embedded patches need real ROMs).
var (
	patchKnown = fanpatch.Has
	patchBytes = fanpatch.Get
)

func patchedPath(result string) string {
	return filepath.Join(config.Sub("cache"), "content", result, "translated.sfc")
}

// patchSource finds a manifest ROM file through its patch: the already made copy in the cache, else the original.
func patchSource(m station.Manifest, f station.File, ix *scan.Index) (scan.Hit, bool) {
	for _, p := range m.Patches {
		if p.ResultSHA256 != f.SHA256 || !patchKnown(p.SHA256) || (p.Format != "bps" && p.Format != "ips") {
			continue
		}
		if st, err := os.Stat(patchedPath(f.SHA256)); err == nil && !st.IsDir() {
			return scan.Hit{Path: patchedPath(f.SHA256), SHA256: f.SHA256, SHA1: f.SHA1, CRC32: f.CRC32, Size: int(st.Size())}, true
		}
		if src, ok := ix.Lookup(p.AppliesToSHA256); ok {
			return scan.Hit{Path: src.Path, Member: src.Member, SHA256: f.SHA256, SHA1: f.SHA1, CRC32: f.CRC32,
				Size: int(f.Size), PatchSHA256: p.SHA256, PatchFormat: p.Format, SourceSHA256: src.SHA256}, true
		}
	}
	return scan.Hit{}, false
}

// patchMissing: a patch for this file applies to a dump the user has, but this client does not carry it.
func patchMissing(m station.Manifest, f station.File, ix *scan.Index) bool {
	for _, p := range m.Patches {
		if p.ResultSHA256 != f.SHA256 || patchKnown(p.SHA256) {
			continue
		}
		if _, ok := ix.Lookup(p.AppliesToSHA256); ok {
			return true
		}
	}
	return false
}

func materializePatched(h scan.Hit) (string, error) {
	out := patchedPath(h.SHA256)
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	src, err := Materialize(scan.Hit{Path: h.Path, Member: h.Member, SHA256: h.SourceSHA256})
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	data = scan.Normalize(data)
	if biospatch.SHA256(data) != h.SourceSHA256 {
		return "", errors.New("the original ROM changed since it was scanned")
	}
	p, ok := patchBytes(h.PatchSHA256)
	if !ok {
		return "", errors.New("translation patch not available in this client")
	}
	var res []byte
	if h.PatchFormat == "ips" {
		res, err = biospatch.ApplyIPS(data, p)
	} else {
		res, err = biospatch.ApplyBPS(data, p)
	}
	if err != nil {
		return "", err
	}
	if biospatch.SHA256(res) != h.SHA256 {
		return "", errors.New("the translated ROM has an unexpected hash")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(out+".part", res, 0o644); err != nil {
		return "", err
	}
	return out, os.Rename(out+".part", out)
}
