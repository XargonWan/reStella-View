// Package resolve matches manifests with local files and prepares content for the core.
package resolve

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"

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
}

type Result struct {
	Status  Status
	Missing []Missing
	Files   []scan.Hit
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
		if h, ok := ix.Lookup(f.SHA256); ok {
			r.Files = append(r.Files, h)
		} else {
			r.Missing = append(r.Missing, Missing{Kind: "rom", Title: m.Title, Region: m.Region, Revision: m.Revision, Name: f.Name, SHA256: f.SHA256, SHA1: f.SHA1, CRC32: f.CRC32})
		}
	}
	if m.Bios != nil {
		if _, err := os.Stat(filepath.Join(systemDir, m.Bios.Name)); err != nil {
			r.Missing = append(r.Missing, Missing{Kind: "bios", Name: m.Bios.Name, Region: m.Region})
		}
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

// Materialize returns a file path the core can read. Zip members go to the cache (basename only, size capped,
// atomic write); original files are never modified.
func Materialize(h scan.Hit) (string, error) {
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
