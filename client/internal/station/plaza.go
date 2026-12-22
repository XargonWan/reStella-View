package station

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
)

// Plaza is one entry of api/v1/plaza/index.json: a reconstructed Event Plaza building shown only while its event
// is on air. XML holds the downloaded file once its SHA-256 matched; it stays nil otherwise.
type Plaza struct {
	ID            string `json:"id"`
	EventID       string `json:"event_id"`
	Title         string `json:"title"`
	StartS        string `json:"start"`
	EndS          string `json:"end"`
	SHA256        string `json:"sha256"`
	URL           string `json:"url"`
	Reconstructed bool   `json:"reconstructed"`
	Credit        string `json:"credit"`
	// Organiser lines (airing plazas): Message while on air, {next} = Next; Construction in the 2 days before
	// RunStart ({next} = RunStart), After for one day after RunEnd. Keys en/ja.
	Message                map[string]string `json:"message"`
	NextS                  string            `json:"next"`
	RunStartS              string            `json:"run_start"`
	RunEndS                string            `json:"run_end"`
	Construction           map[string]string `json:"construction"`
	After                  map[string]string `json:"after"`
	Start, End             time.Time
	Next, RunStart, RunEnd time.Time
	XML                    []byte
}

// AfterRun is how long the after-run line stays after a run's last airing; ConstructionLead how early the
// construction line shows before its first airing.
const (
	AfterRun         = 24 * time.Hour
	ConstructionLead = 48 * time.Hour
)

var plazaURL = regexp.MustCompile(`^plaza/[a-z0-9][a-z0-9_]{1,63}\.xml$`)

// plazaLookahead: plazas starting within this time are fetched now, so a later rebuild (Reset) works offline.
const plazaLookahead = 8 * 24 * time.Hour

// loadPlazas reads the plaza index (optional: older stations have none) and fetches the plazas on air now or soon.
// A file whose hash does not match is dropped, never shown.
func (d *Data) loadPlazas(base string, refresh bool) {
	var ix struct {
		Plazas []Plaza `json:"plazas"`
	}
	if _, err := getJSON(base, "plaza/index.json", &ix, refresh); err != nil {
		return
	}
	for _, p := range ix.Plazas {
		s, err1 := time.Parse(tsFmt, p.StartS)
		e, err2 := time.Parse(tsFmt, p.EndS)
		if err1 != nil || err2 != nil || !e.After(s) || !plazaURL.MatchString(p.URL) || !p.Reconstructed {
			continue
		}
		p.Start, p.End = s, e
		p.Next, _ = time.Parse(tsFmt, p.NextS)
		p.RunStart, _ = time.Parse(tsFmt, p.RunStartS)
		p.RunEnd, _ = time.Parse(tsFmt, p.RunEndS)
		// A window already over is kept only while its run's after-run line still shows.
		if (!e.After(d.Now) && !p.RunEnd.Add(AfterRun).After(d.Now)) || s.After(d.Now.Add(plazaLookahead)) {
			continue
		}
		p.XML = getVerified(base, p.URL, p.SHA256, refresh)
		d.Plazas = append(d.Plazas, p)
	}
}

// getVerified returns the file only if its SHA-256 is want: from the network (refresh) or the cache.
func getVerified(base, rel, want string, refresh bool) []byte {
	cp := filepath.Join(config.Sub("cache"), "api", filepath.FromSlash(rel))
	ok := func(b []byte) bool { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) == want }
	if b, err := os.ReadFile(cp); err == nil && ok(b) {
		return b
	}
	if !refresh {
		return nil
	}
	b, err := fetch(base, rel)
	if err != nil || !ok(b) {
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(cp), 0o755)
	if os.WriteFile(cp+".tmp", b, 0o644) == nil {
		_ = os.Rename(cp+".tmp", cp)
	}
	return b
}

// PlazaOnAir is the verified plaza whose window holds t, or nil. Outside every window nothing is shown.
func (d *Data) PlazaOnAir(t time.Time) *Plaza {
	for i := range d.Plazas {
		p := &d.Plazas[i]
		if p.XML != nil && !p.Start.After(t) && t.Before(p.End) {
			return p
		}
	}
	return nil
}
