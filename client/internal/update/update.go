// Package update checks GitHub Releases for a newer client and installs it.
//
// Integrity: the download is verified against SHA256SUMS.txt published in the same release, over HTTPS.
// That detects corrupted downloads; it is not a signature (a compromised release would carry matching sums).
package update

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/platform"
)

// APIURL is the "latest release" endpoint (a variable so tests can point it at a local server).
var APIURL = "https://api.github.com/repos/XargonWan/reStella-View/releases/latest"

const allowedPrefix = "https://github.com/XargonWan/reStella-View/releases/"

var allowAny bool // tests only

type Info struct {
	Tag      string
	Newer    bool
	PageURL  string
	Notes    string
	AssetURL string
	Asset    string
	Size     int64
	SumsURL  string
}

// AssetName is the release file for this platform ("" if none is published).
func AssetName() string {
	switch {
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return "restella-view-windows-x64.exe"
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return "restella-view-linux-x86_64.AppImage"
	case runtime.GOOS == "android" && runtime.GOARCH == "arm64":
		return "restella-view-android-arm64.apk"
	}
	return ""
}

// CanSelfInstall: Windows exe, a running AppImage, or Android (through the system installer).
func CanSelfInstall() bool {
	switch runtime.GOOS {
	case "windows":
		return true
	case "linux":
		return os.Getenv("APPIMAGE") != ""
	case "android":
		return platform.InstallAPK != nil
	}
	return false
}

// parse turns "v1.2.3" (or "1.2") into numbers; ok=false for dev/branch names.
func parse(v string) (n [3]int, ok bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" || v[0] < '0' || v[0] > '9' {
		return n, false
	}
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	for i, p := range strings.Split(v, ".") {
		if i > 2 {
			break
		}
		x, err := strconv.Atoi(p)
		if err != nil {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// Parseable reports whether v looks like a release version (not dev/branch builds).
func Parseable(v string) bool { _, ok := parse(v); return ok }

// Newer reports whether latest is strictly newer than current. Unparseable current versions are never "older".
func Newer(current, latest string) bool {
	c, ok1 := parse(current)
	l, ok2 := parse(latest)
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

var client = &http.Client{Timeout: 20 * time.Second}

func get(u string) (*http.Response, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "reStella-View-client")
	req.Header.Set("Accept", "application/vnd.github+json")
	// optional token (CI, heavy users) to avoid the anonymous rate limit; only ever sent to the GitHub API host
	if tok := os.Getenv("RESTELLA_GITHUB_TOKEN"); tok != "" && strings.HasPrefix(u, "https://api.github.com/") {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return client.Do(req)
}

// Check asks GitHub for the latest release.
func Check(current string) (*Info, error) {
	resp, err := get(APIURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("update check: HTTP %d", resp.StatusCode)
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		URL    string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rel); err != nil {
		return nil, err
	}
	in := &Info{Tag: rel.Tag, PageURL: rel.URL, Notes: rel.Body, Newer: Newer(current, rel.Tag)}
	want := AssetName()
	for _, a := range rel.Assets {
		switch a.Name {
		case want:
			in.Asset, in.AssetURL, in.Size = a.Name, a.URL, a.Size
		case "SHA256SUMS.txt":
			in.SumsURL = a.URL
		}
	}
	return in, nil
}

// ParseSums reads "<sha256>  <name>" lines.
func ParseSums(r io.Reader) map[string]string {
	m := map[string]string{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && len(f[0]) == 64 {
			m[strings.TrimPrefix(f[1], "*")] = strings.ToLower(f[0])
		}
	}
	return m
}

func checkURL(u string) error {
	if allowAny {
		return nil
	}
	if !strings.HasPrefix(u, allowedPrefix) {
		return errors.New("refusing to download from outside the project's GitHub releases")
	}
	if _, err := url.Parse(u); err != nil {
		return err
	}
	return nil
}

// Download fetches the asset into the cache, verifies its SHA-256 and returns the file path.
func Download(in *Info, progress func(done, total int64)) (string, error) {
	if in.AssetURL == "" || in.SumsURL == "" {
		return "", errors.New("this release has no build (or no checksums) for this platform")
	}
	if err := checkURL(in.AssetURL); err != nil {
		return "", err
	}
	if err := checkURL(in.SumsURL); err != nil {
		return "", err
	}
	sr, err := get(in.SumsURL)
	if err != nil {
		return "", err
	}
	sums := ParseSums(io.LimitReader(sr.Body, 1<<20))
	sr.Body.Close()
	want, ok := sums[in.Asset]
	if !ok {
		return "", errors.New("no checksum published for " + in.Asset)
	}
	dir := filepath.Join(config.Sub("cache"), "update")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(dir, in.Asset)
	dl := &http.Client{} // no overall timeout: the asset is large; headers still time out via the transport
	req, _ := http.NewRequest("GET", in.AssetURL, nil)
	req.Header.Set("User-Agent", "reStella-View-client")
	resp, err := dl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(out + ".part")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	total := resp.ContentLength
	var done int64
	buf := make([]byte, 64<<10)
	const maxSize = 200 << 20
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			done += int64(n)
			if done > maxSize {
				f.Close()
				return "", errors.New("download too large")
			}
			h.Write(buf[:n])
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return "", werr
			}
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", rerr
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(out + ".part")
		return "", errors.New("checksum mismatch: the download is corrupted, nothing was installed")
	}
	return out, os.Rename(out+".part", out)
}

// Target is the file a desktop install replaces.
func Target() (string, error) {
	if a := os.Getenv("APPIMAGE"); a != "" {
		return a, nil
	}
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

// ReplaceFile swaps target with newFile, keeping the old one as target+".old" (a running Windows exe can be renamed).
func ReplaceFile(target, newFile string) error {
	st, err := os.Stat(target)
	if err != nil {
		return err
	}
	staged := target + ".new"
	src, err := os.Open(newFile)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(staged, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm()|0o100)
	if err != nil {
		return fmt.Errorf("cannot write next to the app (%w): download the new version manually", err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(staged)
		return err
	}
	if err := dst.Close(); err != nil {
		os.Remove(staged)
		return err
	}
	old := target + ".old"
	_ = os.Remove(old)
	if err := os.Rename(target, old); err != nil {
		os.Remove(staged)
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		_ = os.Rename(old, target) // roll back
		return err
	}
	return nil
}

// CleanupOld removes the leftover from a previous update.
func CleanupOld() {
	if t, err := Target(); err == nil {
		_ = os.Remove(t + ".old")
	}
}
