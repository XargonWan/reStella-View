package platform

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// ReadAndroidClipboard is set by the Android shell: it returns the text on the system clipboard ("" when empty).
var ReadAndroidClipboard func() string

// ErrNoClipboard means no clipboard tool could be run on this system.
var ErrNoClipboard = errors.New("no clipboard tool found (install wl-clipboard, xclip or xsel)")

// clipboardTimeout bounds each tool: a hung X selection owner must not keep the paste waiting forever.
const clipboardTimeout = 3 * time.Second

// clipboardCommands lists the commands that print the clipboard text on a system, best first. Nothing is run here (a
// test reads the result). wayland says whether a Wayland session is running (wl-paste only works there).
func clipboardCommands(goos string, wayland bool) [][]string {
	switch goos {
	case "windows":
		return [][]string{{"powershell", "-NoProfile", "-NonInteractive", "-Command", "Get-Clipboard -Raw"}}
	case "darwin":
		return [][]string{{"pbpaste"}}
	case "android", "ios":
		return nil
	}
	var cmds [][]string
	if wayland {
		cmds = append(cmds, []string{"wl-paste", "--no-newline"})
	}
	return append(cmds,
		[]string{"xclip", "-o", "-selection", "clipboard"},
		[]string{"xsel", "-b"})
}

// ReadClipboard returns the text on the system clipboard. It runs an OS tool and may take a moment: call it from a
// goroutine, never from the UI thread.
func ReadClipboard() (string, error) {
	if runtime.GOOS == "android" {
		if ReadAndroidClipboard == nil {
			return "", ErrNoClipboard
		}
		return ReadAndroidClipboard(), nil
	}
	last := ErrNoClipboard
	for _, argv := range clipboardCommands(runtime.GOOS, os.Getenv("WAYLAND_DISPLAY") != "") {
		ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
		out, err := exec.CommandContext(ctx, argv[0], argv[1:]...).Output()
		cancel()
		if err == nil {
			return string(out), nil
		}
		if !errors.Is(err, exec.ErrNotFound) {
			last = err // the tool ran but failed (empty clipboard, no X server): try the next one
		}
	}
	return "", last
}
