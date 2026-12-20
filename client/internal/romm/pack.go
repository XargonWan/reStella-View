package romm

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

// maxPackFile bounds one file of an MSU-1 pack (the largest known track is about 570 MB).
const maxPackFile = 2 << 30

type remoteFile struct {
	ID       int    `json:"id"`
	FileName string `json:"file_name"`
	Size     int64  `json:"file_size_bytes"`
	SHA1     string `json:"sha1_hash"`
	Missing  bool   `json:"missing_from_fs"`
}

type remoteROM struct {
	ID    int          `json:"id"`
	Files []remoteFile `json:"files"`
}

// PackResult says what FetchPack left in Dir.
type PackResult struct {
	Dir     string
	Fetched int      // files downloaded and verified now
	Have    int      // files that were already there, right size
	Missing []string // companions RomM does not have, or whose copy did not match the published hash
}

// FetchPack downloads an MSU-1 pack (the ROM and its .msu/.pcm companions) into destDir/<id>/, each file under the
// name the manifest gives it, which is the name Snes9x looks for. The files come from the one RomM entry that holds
// the ROM, one file at a time (a RomM entry with several files would otherwise be served as one big zip). Each file is
// verified against the published hash before it is kept; a mismatch is deleted and reported, never kept.
//
// A RomM entry that holds only the ROM gives the ROM and reports every companion as missing: the game then plays
// without its music, which is said in the Library tab.
func (c *Client) FetchPack(m station.Manifest, destDir string) (PackResult, error) {
	var romFile station.File
	var comps []station.File
	for _, f := range m.Files {
		switch f.Role {
		case "data", "audio":
			comps = append(comps, f)
		default:
			if romFile.Name == "" {
				romFile = f
			}
		}
	}
	res := PackResult{Dir: filepath.Join(destDir, safeName(m.ID))}
	if romFile.Name == "" {
		return res, errors.New("the manifest has no ROM")
	}
	cands, err := c.FindROM(romFile, m.Title)
	if err != nil {
		return res, err
	}
	if len(cands) == 0 {
		return res, errors.New("RomM does not have it")
	}
	if err := os.MkdirAll(res.Dir, 0o755); err != nil {
		return res, err
	}
	long := *c.HTTP
	long.Timeout = 0
	for _, cd := range cands {
		var rr remoteROM
		if c.getJSON(fmt.Sprintf("/api/roms/%d", cd.ID), &rr) != nil {
			continue
		}
		romRemote := find(rr.Files, romFile, true)
		if romRemote == nil {
			continue
		}
		res.Fetched, res.Have, res.Missing = 0, 0, nil
		if err := c.packFile(&long, cd.ID, *romRemote, romFile, res.Dir, &res, true); err != nil {
			return res, err
		}
		for _, f := range comps {
			rf := find(rr.Files, f, false)
			if rf == nil {
				res.Missing = append(res.Missing, f.Name)
				continue
			}
			if err := c.packFile(&long, cd.ID, *rf, f, res.Dir, &res, false); err != nil {
				res.Missing = append(res.Missing, f.Name)
			}
		}
		return res, nil
	}
	// No candidate lists the ROM as a file of its own (a single ROM, maybe zipped): take it as a plain ROM.
	if _, err := c.FetchROM(romFile, m.Title, res.Dir); err != nil {
		return res, err
	}
	res.Fetched = 1
	for _, f := range comps {
		res.Missing = append(res.Missing, f.Name)
	}
	return res, nil
}

// find picks the RomM file that is the manifest file: same name (any case) and, for a companion, same size.
// The ROM may differ in size by a copier header, so it also matches by SHA-1.
func find(files []remoteFile, f station.File, isROM bool) *remoteFile {
	for i := range files {
		rf := &files[i]
		if rf.Missing {
			continue
		}
		if isROM {
			if strings.EqualFold(safeName(rf.FileName), safeName(f.Name)) || (f.SHA1 != "" && strings.EqualFold(rf.SHA1, f.SHA1)) {
				return rf
			}
			continue
		}
		if strings.EqualFold(safeName(rf.FileName), safeName(f.Name)) && (f.Size == 0 || rf.Size == f.Size) {
			return rf
		}
	}
	return nil
}

func (c *Client) packFile(hc *http.Client, romID int, rf remoteFile, f station.File, dir string, res *PackResult, isROM bool) error {
	dst := filepath.Join(dir, safeName(f.Name))
	if st, err := os.Stat(dst); err == nil && !st.IsDir() {
		if isROM && Contains(dst, f.SHA256) || !isROM && matchesFile(dst, f) {
			res.Have++
			return nil
		}
	}
	limit := int64(maxPackFile)
	if isROM {
		limit = maxDownload
	}
	tmp, err := c.downloadMax(hc, fmt.Sprintf("/api/roms/%d/content/%s?file_ids=%d", romID, url.PathEscape(rf.FileName), rf.ID), dir, f.Name, limit)
	if err != nil {
		return err
	}
	ok := false
	if isROM {
		ok = Contains(tmp, f.SHA256)
	} else {
		ok = matchesFile(tmp, f)
	}
	if !ok {
		os.Remove(tmp)
		return errors.New("its content is not the published one")
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	res.Fetched++
	return nil
}

// matchesFile: exact size and SHA-256 of a companion, streamed.
func matchesFile(path string, f station.File) bool {
	st, err := os.Stat(path)
	if err != nil || (f.Size != 0 && st.Size() != f.Size) {
		return false
	}
	if f.SHA256 == "" {
		return false // a file nobody can check is not kept
	}
	in, err := os.Open(path)
	if err != nil {
		return false
	}
	defer in.Close()
	h := sha256.New()
	if _, err := io.Copy(h, in); err != nil {
		return false
	}
	return strings.EqualFold(hex.EncodeToString(h.Sum(nil)), f.SHA256)
}
