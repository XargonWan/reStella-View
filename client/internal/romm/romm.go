// Package romm talks to a RomM server (https://romm.app) to fetch the user's own ROMs and BIOS.
//
// Identity is never taken from the server. RomM's hashes (and the bytes of an archive, which change with the
// compression level) only help to find CANDIDATES; every download is opened, the ROM inside is hashed (after the
// copier header is removed, member by member for ZIP) and it is kept only when that SHA-256 is the one the station
// published. A candidate that does not match is deleted.
package romm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/bios"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

const (
	maxDownload = 64 << 20 // a Satellaview ROM is 0.5-4 MiB; this only stops a runaway reply
	maxJSON     = 16 << 20
)

// Client is a connection to one RomM server with one client API token.
type Client struct {
	Base  string // normalised, no trailing slash
	Token string // "rmm_..."
	HTTP  *http.Client
}

func New(base, token string) (*Client, error) {
	b, err := NormalizeBase(base)
	if err != nil {
		return nil, err
	}
	return &Client{Base: b, Token: token, HTTP: &http.Client{Timeout: 90 * time.Second}}, nil
}

// NormalizeBase accepts "romm.example.org", "192.168.1.5:8080" or a full URL. https is the default. Plain http is
// accepted only for a local server (localhost, private ranges, *.local): a token must not cross the internet in clear.
func NormalizeBase(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("no server address")
	}
	if !strings.Contains(s, "://") {
		if isLocalHost(hostOf("https://" + s)) {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", errors.New("not a server address")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLocalHost(u.Hostname())) {
		return "", errors.New("use https (plain http is only accepted for a server on your own network)")
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host+strings.TrimRight(u.Path, "/"), "/"), nil
}

func hostOf(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func isLocalHost(h string) bool {
	h = strings.ToLower(h)
	if h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

var (
	pairRe = regexp.MustCompile(`(?i)[?&]code=([A-Za-z0-9-]+)`)
	bareRe = regexp.MustCompile(`^[A-Za-z0-9-]{4,32}$`)
)

// ParsePairing reads what a user types or pastes: a bare code ("12345678", "MXWT-SDZE") or RomM's pairing link
// ("192.168.0.5:8080/pair?code=MXWT-SDZE"). base is "" for a bare code. The code is returned exactly as written
// (dash included): it is the string RomM itself put in the link.
func ParsePairing(s string) (base, code string) {
	s = strings.TrimSpace(s)
	if m := pairRe.FindStringSubmatch(s); m != nil {
		host := s[:strings.Index(s, "?")]
		host = strings.TrimSuffix(strings.TrimSuffix(host, "/"), "/pair")
		return host, m[1]
	}
	if bareRe.MatchString(s) {
		return "", s
	}
	return "", ""
}

func (c *Client) do(method, path string, auth bool, body []byte) (*http.Response, error) {
	return c.doWith(c.HTTP, method, path, auth, body)
}

func (c *Client) doWith(hc *http.Client, method, path string, auth bool, body []byte) (*http.Response, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, c.Base+path, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth && c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return hc.Do(req)
}

func describe(code int, what string) error {
	switch code {
	case 401:
		return fmt.Errorf("%s: RomM does not accept this token (401). Pair again", what)
	case 403:
		return fmt.Errorf("%s: this token has no permission for it (403)", what)
	case 404:
		return fmt.Errorf("%s: not found (404)", what)
	}
	return fmt.Errorf("%s: HTTP %d", what, code)
}

func (c *Client) getJSON(path string, v any) error {
	resp, err := c.do("GET", path, true, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return describe(resp.StatusCode, "request")
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxJSON)).Decode(v)
}

// Pair trades a pairing code, generated in RomM's web UI (Client API Tokens, Pair device), for a client token.
// The code is the credential (single use, valid 5 minutes), so this call is unauthenticated.
func (c *Client) Pair(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", errors.New("no pairing code")
	}
	b, _ := json.Marshal(map[string]string{"code": code})
	resp, err := c.do("POST", "/api/client-tokens/exchange", false, b)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200, 201:
	case 400, 404, 410:
		return "", errors.New("this code is not valid any more (codes work once, for 5 minutes): generate a new one")
	default:
		return "", describe(resp.StatusCode, "pairing")
	}
	var out struct {
		RawToken string `json:"raw_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSON)).Decode(&out); err != nil || out.RawToken == "" {
		return "", errors.New("the server returned no token")
	}
	c.Token = out.RawToken
	return out.RawToken, nil
}

// Check says whether the stored token still works (a cheap authenticated call).
func (c *Client) Check() error {
	var v any
	return c.getJSON("/api/roms?limit=1&with_char_index=false&with_rom_id_index=false", &v)
}

// Candidate is a file on the server that MIGHT be the wanted one. Nothing about it is trusted.
type Candidate struct {
	ID     int
	FSName string
}

// FindROM lists candidates for a manifest file: the server's own hash match first (RomM's sha1_hash lookup), then
// its text search on the title. Either may be wrong, or an archive of another compression; FetchROM verifies the content.
func (c *Client) FindROM(f station.File, title string) ([]Candidate, error) {
	var out []Candidate
	seen := map[int]bool{}
	add := func(id int, name string) {
		if id > 0 && name != "" && !seen[id] {
			seen[id] = true
			out = append(out, Candidate{ID: id, FSName: name})
		}
	}
	if f.SHA1 != "" {
		var r struct {
			ID     int    `json:"id"`
			FSName string `json:"fs_name"`
		}
		if err := c.getJSON("/api/roms/by-hash?sha1_hash="+url.QueryEscape(strings.ToLower(f.SHA1)), &r); err == nil {
			add(r.ID, r.FSName)
		}
	}
	var page struct {
		Items []struct {
			ID     int    `json:"id"`
			FSName string `json:"fs_name"`
		} `json:"items"`
	}
	q := "/api/roms?limit=8&order_by=name&order_dir=asc&with_files=false&with_char_index=false&with_rom_id_index=false&search_term=" + url.QueryEscape(title)
	if err := c.getJSON(q, &page); err != nil && len(out) == 0 {
		return nil, err
	}
	for _, it := range page.Items {
		add(it.ID, it.FSName)
	}
	return out, nil
}

// download streams a RomM content URL to a temp file in dir (capped, never trusted) and returns its path.
func (c *Client) download(path, dir, name string) (string, error) {
	return c.downloadMax(c.HTTP, path, dir, name, maxDownload)
}

// downloadMax is download with its own client and size cap: a MSU-1 audio track is hundreds of megabytes, which the
// 90-second request timeout of the API client would cut off on a slow link.
func (c *Client) downloadMax(hc *http.Client, path, dir, name string, limit int64) (string, error) {
	resp, err := c.doWith(hc, "GET", path, true, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", describe(resp.StatusCode, "download")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".romm-*"+filepath.Ext(name))
	if err != nil {
		return "", err
	}
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, limit+1))
	tmp.Close()
	if err != nil || n > limit {
		os.Remove(tmp.Name())
		if err == nil {
			err = errors.New("the file is larger than any Satellaview ROM")
		}
		return "", err
	}
	return tmp.Name(), nil
}

// Contains reports whether the file at path holds a ROM whose content SHA-256 is want. ZIP members are
// decompressed and hashed and a 512-byte copier header is ignored: neither the compression level nor the
// container matters.
func Contains(path, want string) bool {
	want = strings.ToLower(want)
	for _, h := range scan.HashFile(path) {
		if h.SHA256 == want {
			return true
		}
	}
	return false
}

// FetchROM downloads candidates for one manifest file until one VERIFIES, and keeps that file in destDir under its
// server name. A candidate that is not the wanted dump is deleted and the next is tried.
func (c *Client) FetchROM(f station.File, title, destDir string) (string, error) {
	cands, err := c.FindROM(f, title)
	if err != nil {
		return "", err
	}
	if len(cands) == 0 {
		return "", errors.New("RomM does not have it")
	}
	rejected := 0
	for _, cd := range cands {
		tmp, err := c.download(fmt.Sprintf("/api/roms/%d/content/%s", cd.ID, url.PathEscape(cd.FSName)), destDir, cd.FSName)
		if err != nil {
			continue
		}
		if !Contains(tmp, f.SHA256) {
			os.Remove(tmp)
			rejected++
			continue
		}
		dst := filepath.Join(destDir, safeName(cd.FSName))
		if err := os.Rename(tmp, dst); err != nil {
			os.Remove(tmp)
			return "", err
		}
		return dst, nil
	}
	if rejected > 0 {
		return "", fmt.Errorf("RomM has %d file(s) that could match, but none is the expected dump (the content hash differs)", rejected)
	}
	return "", errors.New("could not download it from RomM")
}

func safeName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	if n == "." || n == "/" || n == "" {
		return "rom"
	}
	return n
}

type firmwareRow struct {
	ID       int    `json:"id"`
	FileName string `json:"file_name"`
	SHA1     string `json:"sha1_hash"`
	Missing  bool   `json:"missing_from_fs"`
}

// FetchBios looks through RomM's firmware list for a BS-X BIOS, downloads the best candidate and installs it as
// <systemDir>/BS-X.bin ONLY when its content SHA-256 is in the station's table (so its language is known).
// prefer is "ja" or "en": the language tried first. Returns the table row that was installed.
func (c *Client) FetchBios(known []station.BiosInfo, prefer, systemDir string) (*station.BiosInfo, error) {
	var rows []firmwareRow
	if err := c.getJSON("/api/firmware", &rows); err != nil {
		return nil, err
	}
	bySHA1 := map[string]int{}
	for i, r := range rows {
		if !r.Missing && r.SHA1 != "" {
			bySHA1[strings.ToLower(r.SHA1)] = i
		}
	}
	// Candidates in preference order: rows whose server-side hash is a known BIOS, then rows named like one.
	var order []firmwareRow
	taken := map[int]bool{}
	for _, lang := range []string{prefer, other(prefer)} {
		for _, k := range known {
			if k.Language != lang || k.SHA1 == "" {
				continue
			}
			if i, ok := bySHA1[strings.ToLower(k.SHA1)]; ok && !taken[i] {
				taken[i] = true
				order = append(order, rows[i])
			}
		}
	}
	for i, r := range rows {
		if !taken[i] && !r.Missing && strings.Contains(strings.ToLower(r.FileName), "bs-x") {
			order = append(order, r)
		}
	}
	if len(order) == 0 {
		return nil, errors.New("RomM holds no BS-X BIOS")
	}
	dir := os.TempDir()
	for _, r := range order {
		tmp, err := c.download(fmt.Sprintf("/api/firmware/%d/content/%s", r.ID, url.PathEscape(r.FileName)), dir, r.FileName)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(tmp)
		os.Remove(tmp)
		if err != nil || bios.Check(data) != nil {
			continue
		}
		found := station.KnownBios(data, known)
		if found == nil {
			continue // looks like a BS-X BIOS but the station does not know the hash: not installed, language unknown
		}
		src := filepath.Join(dir, ".romm-bios.tmp")
		if err := os.WriteFile(src, data, 0o600); err != nil {
			return nil, err
		}
		_, err = bios.Install(src, systemDir)
		os.Remove(src)
		if err != nil {
			return nil, err
		}
		return found, nil
	}
	return nil, errors.New("RomM has BS-X files, but none is a dump the station recognises")
}

func other(l string) string {
	if l == "ja" {
		return "en"
	}
	return "ja"
}
