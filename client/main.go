// restella-client is the standalone reStella View client: emulator viewport in the centre,
// schedule and SoundLink information on the bezels.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/XargonWan/reStella-View/client/internal/ui"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	autostart := flag.String("autostart", "", "start automatically: town | now")
	fullscreen := flag.Bool("fullscreen", false, "start fullscreen")
	flag.Parse()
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
