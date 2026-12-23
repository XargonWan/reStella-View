// Package scan finds ROMs by content hash, entirely locally. Nothing is ever sent anywhere.
package scan

import (
	"archive/zip"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	maxROM     = 16 << 20 // decompression-bomb / junk guard
	maxMembers = 64
)

var romExts = []string{".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st"}

type Hit struct {
	Path   string `json:"path"`
	Member string `json:"member"` // "" for plain files
	SHA256 string `json:"sha256"`
	SHA1   string `json:"sha1"`
	CRC32  string `json:"crc32"`
	Size   int    `json:"size"`
	// A translation made from the user's dump (resolve.Check): Path/Member are the SOURCE file (hash SourceSHA256),
	// SHA256 is the published result, and Materialize applies the embedded patch PatchSHA256 before handing it out.
	PatchSHA256  string `json:"patch_sha256,omitempty"`
	PatchFormat  string `json:"patch_format,omitempty"`
	SourceSHA256 string `json:"source_sha256,omitempty"`
}

type cacheRow struct {
	MTime int64 `json:"mtime"`
	Size  int64 `json:"size"`
	Hits  []Hit `json:"hits"`
}

// Index maps SHA-256 to a local file.
type Index struct {
	mu     sync.RWMutex
	byHash map[string]Hit
	cache  map[string]cacheRow
	path   string
}

func NewIndex(cachePath string) *Index {
	ix := &Index{byHash: map[string]Hit{}, cache: map[string]cacheRow{}, path: cachePath}
	if b, err := os.ReadFile(cachePath); err == nil {
		_ = json.Unmarshal(b, &ix.cache)
	}
	return ix
}

// Normalize strips a 512-byte copier header so hashes do not depend on it.
func Normalize(b []byte) []byte {
	if len(b)%1024 == 512 {
		return b[512:]
	}
	return b
}

func digest(b []byte) (sha, sh1, crc string, size int) {
	n := Normalize(b)
	a := sha256.Sum256(n)
	s := sha1.Sum(n)
	return hex.EncodeToString(a[:]), hex.EncodeToString(s[:]), fmt.Sprintf("%08x", crc32.ChecksumIEEE(n)), len(n)
}

func hasExt(name string, exts []string) bool {
	l := strings.ToLower(name)
	for _, e := range exts {
		if strings.HasSuffix(l, e) {
			return true
		}
	}
	return false
}

// HashFile returns what is INSIDE a ROM file or a ZIP (member by member, decompressed, copier header removed).
// This content hash is the only proof of identity: the bytes of an archive change with the compression level.
func HashFile(path string) []Hit { return hashFile(path) }

func hashFile(path string) []Hit {
	var hits []Hit
	low := strings.ToLower(path)
	switch {
	case hasExt(low, romExts):
		st, err := os.Stat(path)
		if err != nil || st.Size() > maxROM {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		sh, s1, cr, n := digest(b)
		hits = append(hits, Hit{Path: path, SHA256: sh, SHA1: s1, CRC32: cr, Size: n})
	case strings.HasSuffix(low, ".zip"):
		z, err := zip.OpenReader(path)
		if err != nil {
			return nil
		}
		defer z.Close()
		for i, f := range z.File {
			if i >= maxMembers {
				break
			}
			if !hasExt(f.Name, romExts) || f.UncompressedSize64 == 0 || f.UncompressedSize64 > maxROM {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			b, err := io.ReadAll(io.LimitReader(rc, maxROM+1)) // real size, not the declared one
			rc.Close()
			if err != nil || len(b) > maxROM {
				continue
			}
			sh, s1, cr, n := digest(b)
			hits = append(hits, Hit{Path: path, Member: f.Name, SHA256: sh, SHA1: s1, CRC32: cr, Size: n})
		}
	}
	return hits
}

// Scan walks the directories (recursively, name independent, incremental via the cache).
func (ix *Index) Scan(dirs []string) (files, hashed int) {
	seen := map[string]bool{}
	for _, d := range dirs {
		if _, err := os.Stat(d); err != nil {
			// The folder is not there right now (an external drive not mounted yet, a share timing out): keep what
			// was found in it last time instead of forgetting every ROM in it, which emptied the town.
			prefix := filepath.Clean(d) + string(filepath.Separator)
			for p := range ix.cache {
				if strings.HasPrefix(p, prefix) {
					seen[p] = true
				}
			}
			continue
		}
		_ = filepath.WalkDir(d, func(p string, de fs.DirEntry, err error) error {
			if err != nil || de.IsDir() || !(hasExt(p, romExts) || strings.HasSuffix(strings.ToLower(p), ".zip")) {
				return nil
			}
			st, err := de.Info()
			if err != nil {
				return nil
			}
			files++
			seen[p] = true
			row, ok := ix.cache[p]
			if !ok || row.MTime != st.ModTime().UnixNano() || row.Size != st.Size() {
				row = cacheRow{MTime: st.ModTime().UnixNano(), Size: st.Size(), Hits: hashFile(p)}
				ix.cache[p] = row
				hashed++
			}
			return nil
		})
	}
	ix.mu.Lock()
	ix.byHash = map[string]Hit{}
	for p, row := range ix.cache {
		if !seen[p] {
			continue
		}
		for _, h := range row.Hits {
			if _, dup := ix.byHash[h.SHA256]; !dup {
				ix.byHash[h.SHA256] = h
			}
		}
	}
	ix.mu.Unlock()
	if ix.path != "" {
		_ = os.MkdirAll(filepath.Dir(ix.path), 0o755)
		if b, err := json.Marshal(ix.cache); err == nil && os.WriteFile(ix.path+".tmp", b, 0o644) == nil {
			_ = os.Rename(ix.path+".tmp", ix.path)
		}
	}
	return
}

func (ix *Index) Lookup(sha256 string) (Hit, bool) {
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	h, ok := ix.byHash[sha256]
	return h, ok
}

func (ix *Index) Count() int {
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	return len(ix.byHash)
}
