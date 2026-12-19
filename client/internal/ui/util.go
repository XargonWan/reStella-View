package ui

import (
	"os"
	"path/filepath"
)

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func osSep() rune { return filepath.Separator }
