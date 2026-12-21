// Package corefind locates (or installs, on request) the Snes9x Libretro core.
// The core is NOT bundled with reStella View: Snes9x has its own license (non-commercial use),
// so users either point to a core they already have or install it from the RetroXR/snes9x releases.
package corefind

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
)

func coreFileName() string {
	switch runtime.GOOS {
	case "windows":
		return "snes9x_libretro.dll"
	case "darwin":
		return "snes9x_libretro.dylib"
	case "android":
		return "snes9x_libretro_android.so"
	}
	return "snes9x_libretro.so"
}

// releaseBase is the RetroXR/snes9x fork (branch retroxr): the only Snes9x build that persists the
// BS-X Memory Pack (memory region 0x700) and takes the "bsx" subsystem (shell + pack).
const releaseBase = "https://github.com/RetroXR/snes9x/releases/latest/download/"

// assetName is the zipped release asset for this platform ("" if the fork publishes none).
func assetName() string {
	switch {
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return "snes9x_libretro.so.zip"
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return "snes9x_libretro.dll.zip"
	case runtime.GOOS == "android" && runtime.GOARCH == "arm64":
		return "snes9x_libretro_android.so.zip"
	case runtime.GOOS == "darwin" && runtime.GOARCH == "arm64":
		return "snes9x_libretro_arm64.dylib.zip"
	case runtime.GOOS == "darwin" && runtime.GOARCH == "amd64":
		return "snes9x_libretro_x86_64.dylib.zip"
	}
	return ""
}

// DownloadURL is the RetroXR/snes9x release asset for this platform ("" if unknown).
func DownloadURL() string {
	if a := assetName(); a != "" {
		return releaseBase + a
	}
	return ""
}

// Find returns the first usable core: configured path, the app's cores folder, then well-known RetroArch folders.
func Find(configured string) string {
	cands := []string{configured, filepath.Join(config.DataDir(), "cores", coreFileName())}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "linux":
		cands = append(cands,
			filepath.Join(home, ".config/retroarch/cores/snes9x_libretro.so"),
			filepath.Join(home, "retrodeck/cores/snes9x_libretro.so"),
			"/usr/lib64/libretro/snes9x_libretro.so", "/usr/lib/libretro/snes9x_libretro.so", "/usr/lib/x86_64-linux-gnu/libretro/snes9x_libretro.so")
	case "windows":
		if a := os.Getenv("APPDATA"); a != "" {
			cands = append(cands, filepath.Join(a, "RetroArch", "cores", "snes9x_libretro.dll"))
		}
		cands = append(cands, `C:\RetroArch-Win64\cores\snes9x_libretro.dll`)
	}
	for _, c := range cands {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// Install downloads the core from the RetroXR/snes9x release into the app folder (user-initiated).
// It returns the path and the SHA-256 of the installed library so the user can see exactly what was installed.
func Install() (path, sum string, err error) {
	url := DownloadURL()
	if url == "" {
		return "", "", fmt.Errorf("no official core build for %s/%s: point to a core you already have", runtime.GOOS, runtime.GOARCH)
	}
	cl := &http.Client{Timeout: 90 * time.Second}
	resp, err := cl.Get(url)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	zb, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return "", "", err
	}
	zr, err := zip.NewReader(bytesReaderAt(zb), int64(len(zb)))
	if err != nil {
		return "", "", err
	}
	var data []byte
	inner := strings.TrimSuffix(assetName(), ".zip") // e.g. snes9x_libretro_arm64.dylib
	for _, f := range zr.File {
		if b := filepath.Base(f.Name); b == coreFileName() || b == inner {
			rc, err := f.Open()
			if err != nil {
				return "", "", err
			}
			data, err = io.ReadAll(io.LimitReader(rc, 64<<20))
			rc.Close()
			if err != nil {
				return "", "", err
			}
		}
	}
	if len(data) == 0 {
		return "", "", errors.New("the archive does not contain the expected core file")
	}
	dir := filepath.Join(config.DataDir(), "cores")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	path = filepath.Join(dir, coreFileName())
	if err := os.WriteFile(path+".tmp", data, 0o755); err != nil {
		return "", "", err
	}
	if runtime.GOOS == "windows" {
		_ = os.Remove(path) // rename does not overwrite on Windows
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return "", "", err
	}
	h := sha256.Sum256(data)
	return path, hex.EncodeToString(h[:]), nil
}

type bytesReaderAt []byte

func (b bytesReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
