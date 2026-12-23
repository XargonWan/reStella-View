// Package biospatch applies the project's small IPS patches to the user's own BS-X BIOS, in memory only.
//
// A patch is applied only when the BIOS's SHA-256 equals the manifest's target_sha256 and the result equals
// result_sha256; any other file is returned unchanged. The user's file on disk is never written: callers patch the
// bytes they copy as the content to boot. Each patch holds only text written by this project (docs/wiki/BIOS-patches.md).
// The canonical files are station/bios-patches/; patches/ is a copy kept identical by a test.
package biospatch

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

//go:embed patches/patches.json patches/fan-translations.json patches/*.ips
var files embed.FS

// Patch is one manifest entry.
type Patch struct {
	ID           string `json:"id"`
	File         string `json:"file"`
	TargetName   string `json:"target_name"`
	TargetSHA256 string `json:"target_sha256"`
	ResultSHA256 string `json:"result_sha256"`
	PatchSHA256  string `json:"patch_sha256"`
	Description  string `json:"description"`
}

// Manifest lists the embedded patches.
func Manifest() ([]Patch, error) {
	raw, err := files.ReadFile("patches/patches.json")
	if err != nil {
		return nil, err
	}
	var m struct {
		Patches []Patch `json:"patches"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m.Patches, nil
}

// ApplyIPS returns a patched copy of data. It supports the plain IPS format (records and RLE records, optional
// truncation size after EOF) and refuses records that would grow the file.
func ApplyIPS(data, ips []byte) ([]byte, error) {
	if len(ips) < 8 || string(ips[:5]) != "PATCH" {
		return nil, errors.New("not an IPS patch")
	}
	out := append([]byte(nil), data...)
	i := 5
	for {
		if i+3 > len(ips) {
			return nil, errors.New("IPS patch ends without EOF")
		}
		if string(ips[i:i+3]) == "EOF" {
			i += 3
			break
		}
		if i+5 > len(ips) {
			return nil, errors.New("truncated IPS record")
		}
		off := int(ips[i])<<16 | int(ips[i+1])<<8 | int(ips[i+2])
		n := int(ips[i+3])<<8 | int(ips[i+4])
		i += 5
		var chunk []byte
		if n == 0 { // RLE: 2-byte count, 1 byte value
			if i+3 > len(ips) {
				return nil, errors.New("truncated IPS RLE record")
			}
			cnt := int(ips[i])<<8 | int(ips[i+1])
			chunk = make([]byte, cnt)
			for k := range chunk {
				chunk[k] = ips[i+2]
			}
			i += 3
		} else {
			if i+n > len(ips) {
				return nil, errors.New("truncated IPS record data")
			}
			chunk = ips[i : i+n]
			i += n
		}
		if off+len(chunk) > len(out) {
			return nil, fmt.Errorf("IPS record at 0x%X runs past the end of the file", off)
		}
		copy(out[off:], chunk)
	}
	if len(ips) == i+3 { // truncation extension
		size := int(ips[i])<<16 | int(ips[i+1])<<8 | int(ips[i+2])
		if size <= len(out) {
			out = out[:size]
		}
	}
	return out, nil
}

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// SHA256 is the hex SHA-256 of b.
func SHA256(b []byte) string { return sum(b) }

// Apply patches bios with every embedded patch whose target hash matches. It returns the bytes to boot (bios itself
// when nothing applies, never modified in place) and the ids applied.
func Apply(bios []byte) ([]byte, []string) {
	ps, err := Manifest()
	if err != nil {
		return bios, nil
	}
	cur, applied := bios, []string(nil)
	for _, p := range ps {
		if sum(cur) != p.TargetSHA256 {
			continue
		}
		ips, err := files.ReadFile("patches/" + p.File)
		if err != nil || sum(ips) != p.PatchSHA256 {
			continue
		}
		out, err := ApplyIPS(cur, ips)
		if err != nil || sum(out) != p.ResultSHA256 {
			continue
		}
		cur, applied = out, append(applied, p.ID)
	}
	return cur, applied
}
