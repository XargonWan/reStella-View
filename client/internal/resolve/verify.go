package resolve

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// State is how far a companion file (MSU-1 .msu data or .pcm audio) is proven to be the published one.
type State int

const (
	// Unverified: right name and size, hash not computed yet. It plays; the background pass will settle it.
	Unverified State = iota
	// Verified: its SHA-256 is the published one.
	Verified
	// Bad: its SHA-256 is NOT the published one. It is never handed to the core.
	Bad
)

// A companion can be gigabytes, so a check never hashes in the frame loop: Check only LOOKS UP hashes computed
// before, keyed by path, size and modification time (any of the three changing means the file is read again).
type memoEntry struct {
	Size   int64  `json:"size"`
	Mtime  int64  `json:"mtime"`
	SHA256 string `json:"sha256"`
}

var memo = struct {
	sync.Mutex
	path string
	m    map[string]memoEntry
}{m: map[string]memoEntry{}}

// SetMemoPath says where computed hashes are kept between runs ("" = in memory only) and loads them.
func SetMemoPath(p string) {
	memo.Lock()
	defer memo.Unlock()
	memo.path, memo.m = p, map[string]memoEntry{}
	if p == "" {
		return
	}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &memo.m)
	}
}

func memoLookup(path string, st os.FileInfo) (string, bool) {
	memo.Lock()
	defer memo.Unlock()
	e, ok := memo.m[path]
	if !ok || e.Size != st.Size() || e.Mtime != st.ModTime().UnixNano() {
		return "", false
	}
	return e.SHA256, true
}

func memoStore(path string, st os.FileInfo, sum string) {
	memo.Lock()
	defer memo.Unlock()
	memo.m[path] = memoEntry{Size: st.Size(), Mtime: st.ModTime().UnixNano(), SHA256: sum}
	if memo.path == "" {
		return
	}
	if b, err := json.Marshal(memo.m); err == nil {
		_ = os.MkdirAll(filepath.Dir(memo.path), 0o755)
		tmp := memo.path + ".part"
		if os.WriteFile(tmp, b, 0o600) == nil {
			_ = os.Rename(tmp, memo.path)
		}
	}
}

// HashCompanion returns the SHA-256 of a file, streamed (never held in memory), and remembers it.
func HashCompanion(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	memoStore(path, st, sum)
	return sum, nil
}

// VerifyCompanions hashes the companions of r that are still Unverified and returns how many it read. It is the slow
// part: call it from a goroutine, then Check again to see the new states.
func VerifyCompanions(r Result) int {
	n := 0
	for _, c := range r.Companions {
		if c.State == Unverified {
			if _, err := HashCompanion(c.Path); err == nil {
				n++
			}
		}
	}
	return n
}
