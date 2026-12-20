package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"os"
	"path/filepath"
	"strconv"
)

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func osSep() rune { return filepath.Separator }

func itoa(n int) string { return strconv.Itoa(n) }

func imageRect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// cursorPos and touchPos return pointer positions in layout units (the canvas is uiScale times larger).
func cursorPos() (int, int) {
	x, y := ebiten.CursorPosition()
	return int(float64(x) / uiScale), int(float64(y) / uiScale)
}

func touchPos(id ebiten.TouchID) (int, int) {
	x, y := ebiten.TouchPosition(id)
	return int(float64(x) / uiScale), int(float64(y) / uiScale)
}

var osStat = os.Stat
