// Package fanpatch holds the third-party English translation patches the clients apply to the user's own dumps and
// BIOS (station/translation-patches, docs/wiki/Translation-patches.md). Only the patches a manifest or the BIOS
// translation refers to are embedded, named <sha256>.bps; a test keeps each identical to its station original. The
// appliers (biospatch.ApplyBPS / ApplyIPS) are used by the callers: this package only hands out verified bytes, so
// biospatch can depend on it.
package fanpatch

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"strings"
)

//go:embed patches/*.bps
var files embed.FS

// Get returns the embedded patch whose SHA-256 is sha, checked again on read.
func Get(sha string) ([]byte, bool) {
	sha = strings.ToLower(sha)
	for _, ext := range []string{".bps", ".ips"} {
		b, err := fs.ReadFile(files, "patches/"+sha+ext)
		if err != nil {
			continue
		}
		s := sha256.Sum256(b)
		if hex.EncodeToString(s[:]) == sha {
			return b, true
		}
	}
	return nil, false
}

// Has reports whether the patch is embedded (cheap enough for a status check on every frame).
func Has(sha string) bool {
	for _, ext := range []string{".bps", ".ips"} {
		if _, err := fs.Stat(files, "patches/"+strings.ToLower(sha)+ext); err == nil {
			return true
		}
	}
	return false
}
