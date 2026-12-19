// Package mobile is the entry point used by ebitenmobile (Android AAR).
package mobile

import (
	"github.com/hajimehoshi/ebiten/v2/mobile"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/ui"
)

// SetDataDir must be called by the Java side (getFilesDir) before the view is created.
func SetDataDir(dir string) {
	config.SetDataDir(dir)
	mobile.SetGame(ui.NewGame("android", ""))
}

// Dummy forces the package to be linked by ebitenmobile.
func Dummy() {}
