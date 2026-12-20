package ui

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/platform"
	"github.com/XargonWan/reStella-View/client/internal/update"
)

func updCan() bool { return update.CanSelfInstall() }

// checkUpdate asks GitHub; manual checks report the result, automatic ones stay quiet unless an update exists.
func (g *Game) checkUpdate(manual bool) {
	in, err := update.Check(g.version)
	g.mu.Lock()
	defer g.mu.Unlock()
	g.updChecked = true
	switch {
	case err != nil:
		if manual {
			g.message, g.messageT = "Update check failed: "+err.Error(), time.Now()
		}
	case in.Newer:
		g.upd = in
		g.updPopup = !manual // an automatic check at startup asks; a manual one already shows its result in the menu
		g.message, g.messageT = "Update "+in.Tag+" is available", time.Now()
	default:
		g.upd = in
		if manual {
			g.message, g.messageT = "You are up to date ("+g.version+")", time.Now()
		}
	}
}

func (g *Game) startCheck() {
	go g.checkUpdate(true)
}

// updateNow is the one-click update: if a newer release is already known install it, otherwise check first and
// install what is found. Desktop: download, verify SHA-256, replace the program and restart. Android: hand the
// verified APK to the system installer.
func (g *Game) updateNow() {
	g.mu.Lock()
	in, busy := g.upd, g.busy
	g.mu.Unlock()
	if busy != "" {
		return
	}
	if in != nil && in.Newer {
		g.updDismissed()
		g.installUpdate()
		return
	}
	g.mu.Lock()
	g.busy = "checking for updates"
	g.mu.Unlock()
	go func() {
		g.checkUpdate(true)
		g.mu.Lock()
		g.busy = ""
		found := g.upd != nil && g.upd.Newer
		g.mu.Unlock()
		if found {
			g.installUpdate()
		}
	}()
}

// updDismissed closes the startup popup: the user acted on the update another way.
func (g *Game) updDismissed() { g.dismissUpdatePopup() }

func (g *Game) updateAvailable() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.upd != nil && g.upd.Newer
}

// installUpdate downloads, verifies and installs (desktop: replace and restart; Android: system installer).
func (g *Game) installUpdate() {
	g.mu.Lock()
	in := g.upd
	if in == nil || !in.Newer || g.busy != "" {
		g.mu.Unlock()
		return
	}
	if !update.CanSelfInstall() {
		g.mu.Unlock()
		openURL(in.PageURL)
		g.say("Opened the release page: download the new version there")
		return
	}
	g.busy = "downloading " + in.Tag
	g.mu.Unlock()
	go func() {
		last := time.Time{}
		path, err := update.Download(in, func(done, total int64) {
			if time.Since(last) < 200*time.Millisecond {
				return
			}
			last = time.Now()
			g.mu.Lock()
			if total > 0 {
				g.busy = fmt.Sprintf("downloading %s %d%%", in.Tag, done*100/total)
			}
			g.mu.Unlock()
		})
		if err == nil {
			if runtime.GOOS == "android" {
				if msg := platform.InstallAPK(path); msg != "" {
					err = fmt.Errorf("%s", msg)
				}
			} else {
				var target string
				if target, err = update.Target(); err == nil {
					err = update.ReplaceFile(target, path)
				}
			}
		}
		g.mu.Lock()
		g.busy = ""
		if err != nil {
			g.message, g.messageT = "Update failed: "+err.Error(), time.Now()
		} else if runtime.GOOS == "android" {
			g.message, g.messageT = "Confirm the installation in the Android dialog", time.Now()
		} else {
			g.restartNow = true
		}
		g.mu.Unlock()
	}()
}

// relaunch starts the freshly installed build and exits.
func relaunch() {
	t, err := update.Target()
	if err != nil {
		return
	}
	cmd := exec.Command(t, os.Args[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if cmd.Start() == nil {
		os.Exit(0)
	}
}

func openURL(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
