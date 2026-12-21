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

// urlOverride lets tests point Install at a local server.
var urlOverride string

// DownloadURL is the RetroXR/snes9x release asset for this platform ("" if unknown).
func DownloadURL() string {
	if urlOverride != "" {
		return urlOverride
	}
	if a := assetName(); a != "" {
		return releaseBase + a
	}
	return ""
}

// sourceMark is written beside the core Install downloads. Only a core carrying it is taken from the app
// folder, so a stock Snes9x left there by an older version (no Memory Pack) is ignored and reinstalled.
const sourceMark = "retroxr-snes9x"

// Find returns the core to use: the one the user configured explicitly (config core_path / RESTELLA_CORE),
// else the RetroXR/snes9x build installed in the app's cores folder. Stock Snes9x cores found in
// RetroArch/RetroDECK/system folders are deliberately NOT used: they cannot keep the BS-X Memory Pack and
// give "no signal" on a subsystem load. (Revisit once the fix is merged upstream.)
func Find(configured string) string {
	if st, err := os.Stat(configured); configured != "" && err == nil && !st.IsDir() {
		return configured
	}
	p := filepath.Join(config.DataDir(), "cores", coreFileName())
	if st, err := os.Stat(p); err == nil && !st.IsDir() {
		if b, err := os.ReadFile(p + ".source"); err == nil && strings.HasPrefix(strings.TrimSpace(string(b)), sourceMark) {
			return p
		}
	}
	return ""
}

// Ensure keeps the app-folder core right without the user doing anything: a core that is missing, is not the
// RetroXR build (no mark), or was installed by another app version (post-update: the build may have changed)
// is deleted and downloaded again. Dev builds (unparseable version) only fill a missing/unmarked core.
// It reports whether it (re)installed.
func Ensure(appVersion string, release bool) (bool, error) {
	p := filepath.Join(config.DataDir(), "cores", coreFileName())
	mark, _ := os.ReadFile(p + ".source")
	_, statErr := os.Stat(p)
	want := sourceMark + " " + appVersion
	ok := statErr == nil && strings.HasPrefix(strings.TrimSpace(string(mark)), sourceMark)
	if ok && (!release || strings.TrimSpace(string(mark)) == want) {
		return false, nil
	}
	_ = os.Remove(p)
	_ = os.Remove(p + ".source")
	_, _, err := Install(appVersion)
	return err == nil, err
}

// Install downloads the core from the RetroXR/snes9x release into the app folder (user-initiated).
// It returns the path and the SHA-256 of the installed library so the user can see exactly what was installed.
func Install(appVersion string) (path, sum string, err error) {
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
	if err := os.WriteFile(path+".source", []byte(sourceMark+" "+appVersion+"\n"), 0o644); err != nil {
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
