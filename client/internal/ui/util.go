package ui

import (
	"image"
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
