// Package mobile is the entry point used by ebitenmobile (Android AAR).
package mobile

import (
	"github.com/hajimehoshi/ebiten/v2/mobile"

	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/platform"
	"github.com/XargonWan/reStella-View/client/internal/ui"
)

// Platform is implemented by the Android activity.
type Platform interface {
	// StorageRoots returns "label|path" lines: internal memory and SD cards.
	StorageRoots() string
	// InstallAPK starts the system installer for a downloaded APK; returns "" or an error text.
	InstallAPK(path string) string
}

// SetPlatform wires the Android services; call it before SetDataDir.
func SetPlatform(p Platform) {
	platform.StorageRoots = p.StorageRoots
	platform.InstallAPK = p.InstallAPK
}

// SetDataDir must be called by the Java side (getFilesDir) before the view is created.
func SetDataDir(dir string) {
	config.SetDataDir(dir)
	mobile.SetGame(ui.NewGame(version, ""))
}

// Version is injected at build time (-ldflags "-X .../mobile.version=v1.2.3").
var version = "android"

// Dummy forces the package to be linked by ebitenmobile.
func Dummy() {}
