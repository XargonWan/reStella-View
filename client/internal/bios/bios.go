// Package bios recognises and installs the user's own BS-X BIOS dump (never distributed by this project).
package bios

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	size     = 0x100000 // 1 MiB
	headerAt = 0x7fc0   // LoROM internal header: game title
	name     = "Satellaview BS-X"
)

// FileName is the name the core looks for in the system folder.
const FileName = "BS-X.bin"

// Check reports whether data looks like a BS-X BIOS (any file name, optional 512-byte copier header).
func Check(data []byte) error {
	if len(data)%1024 == 512 {
		data = data[512:]
	}
	if len(data) != size {
		return fmt.Errorf("a BS-X BIOS is 1 MiB, this file is %d bytes", len(data))
	}
	if !bytes.HasPrefix(data[headerAt:], []byte(name)) {
		return errors.New("this file does not have the \"Satellaview BS-X\" header")
	}
	return nil
}

// Install validates src and copies it (without any copier header) to <systemDir>/BS-X.bin. src is never modified.
func Install(src, systemDir string) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, size+513))
	if err != nil {
		return "", err
	}
	if err := Check(data); err != nil {
		return "", err
	}
	if len(data)%1024 == 512 {
		data = data[512:]
	}
	if err := os.MkdirAll(systemDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(systemDir, FileName)
	if err := os.WriteFile(out+".tmp", data, 0o644); err != nil {
		return "", err
	}
	return out, os.Rename(out+".tmp", out)
}
