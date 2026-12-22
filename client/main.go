// restella-client is the standalone reStella View client: emulator viewport in the centre,
// schedule and SoundLink information on the bezels.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/ui"
	"github.com/XargonWan/reStella-View/client/internal/update"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	autostart := flag.String("autostart", "", "start automatically: town | now | content:<catalog id>")
	fullscreen := flag.Bool("fullscreen", false, "start fullscreen")
	check := flag.Bool("check-update", false, "check for a newer release, print the result and exit")
	install := flag.Bool("install-update", false, "install the newer release (Windows exe / AppImage) and exit")
	flag.Parse()
	if *check || *install {
		os.Exit(runUpdate(*install))
	}
	if *showVersion {
		fmt.Println("reStella View client", version)
		return
	}
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("reStella View")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullscreen)
	if err := ebiten.RunGame(ui.NewGame(version, *autostart)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runUpdate(install bool) int {
	in, err := update.Check(version)
	if err != nil {
		fmt.Println("update check failed:", err)
		return 2
	}
	if !in.Newer {
		fmt.Printf("up to date (%s, latest release %s)\n", version, in.Tag)
		return 0
	}
	fmt.Printf("update available: %s -> %s (%s)\n", version, in.Tag, in.PageURL)
	if !install {
		return 0
	}
	if !update.CanSelfInstall() {
		fmt.Println("this install cannot update itself (not an AppImage / Windows exe): download the release manually")
		return 3
	}
	path, err := update.Download(in, nil)
	if err != nil {
		fmt.Println("download failed:", err)
		return 2
	}
	target, err := update.Target()
	if err == nil {
		err = update.ReplaceFile(target, path)
	}
	if err != nil {
		fmt.Println("install failed:", err)
		return 2
	}
	fmt.Println("installed", in.Tag, "into", target)
	return 0
}
