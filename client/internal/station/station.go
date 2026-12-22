// Package station downloads and interprets the public station data (schedule, catalog, dialogue).
package station

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/config"
)

const tsFmt = "2006-01-02T15:04:05Z"

type Slot struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	BuildingID int               `json:"building_id"`
	Mugshot    int               `json:"mugshot"`
	Host       string            `json:"host"`
	Greeting   map[string]string `json:"greeting"`
	// Idle replaces the greeting while the building has nothing to receive (rotated every 2 hours, {on_air} = what
	// the other buildings air now). The News Wall uses it in World, where its Japanese magazines are filtered out.
	Idle map[string][]string `json:"idle"`
}

type Character struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Station struct {
	Characters []Character                  `json:"characters"`
	Name       string                       `json:"name"`
	Slogan     string                       `json:"slogan"`
	Slots      []Slot                       `json:"slots"`
	Dialogue   map[string]map[string]string `json:"dialogue"`
	Bios       []BiosInfo                   `json:"bios"`
}

type File struct {
	Role   string `json:"role"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	SHA1   string `json:"sha1"`
	CRC32  string `json:"crc32"`
	Source string `json:"source"`
	// ProgramHeader selects one programme of a combined Memory Pack dump: the byte offset of its BS header in the
	// content (0 = the whole file, as before). Several manifests may share a ROM hash with distinct selectors.
	ProgramHeader int `json:"program_header,omitempty"`
	// ProgramBlocks overrides the programme's 128 KiB blocks (bit i = block i) when the dump's header bitmap is stale.
	ProgramBlocks int `json:"program_blocks,omitempty"`
}

type Manifest struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Region      string `json:"region"`
	Revision    string `json:"revision"`
	Files       []File `json:"files"`
	Bios        *struct {
		Name string `json:"name"`
	} `json:"bios_required"`
	Core struct {
		ID string `json:"id"`
	} `json:"core"`
	LoadMode string `json:"load_mode"`
	Mugshot  *int   `json:"mugshot"`
	Dialogue *struct {
		Character string            `json:"character"`
		Text      map[string]string `json:"text"`
	} `json:"dialogue"`
}

// SoundLink reports whether the programme was a SoundLink game: one whose audio came over the radio channel during its
// broadcast hour. The importer says so in the description ("Originally accompanied by SoundLink audio") and the ROM's
// No-Intro name carries "(BS SoundLink)". Such a game could not be kept in a Memory Pack, so the BS-X home menu must
// not offer it for booking ("At home" off); everything else may be booked from home.
func (m Manifest) SoundLink() bool {
	if strings.Contains(m.Description, "SoundLink") {
		return true
	}
	for _, f := range m.Files {
		if strings.Contains(f.Name, "SoundLink") {
			return true
		}
	}
	return false
}

type SeriesInfo struct {
	ID    string `json:"id"`
	Part  int    `json:"part"`
	Parts int    `json:"parts"`
}

type Entry struct {
	ID         string      `json:"id"`
	StartS     string      `json:"start"`
	EndS       string      `json:"end"`
	Slot       string      `json:"slot"`
	ContentID  string      `json:"content_id"`
	Title      string      `json:"title"`
	Source     string      `json:"source"`
	Say        string      `json:"say"`
	Host       string      `json:"host"`
	EventTitle string      `json:"event_title"`
	Series     *SeriesInfo `json:"series"`
	Start, End time.Time   `json:"-"`
}

type TownState struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Fountain byte   `json:"fountain"`
	Season   byte   `json:"season"`
	NPCs     []int  `json:"npcs"`
}

type schedule struct {
	Town    []TownState `json:"town"`
	Start   string      `json:"start"`
	Entries []Entry     `json:"entries"`
}

// Data is a consistent snapshot of the station for one point in time.
type Data struct {
	Town     []TownState
	Station  Station
	Catalog  map[string]Manifest
	Entries  []Entry
	Offline  bool // served from the cache
	Fallback bool // using the looping fallback schedule
	Now      time.Time
	SlotIDs  []string

	Variant       string    // "world" | "jp"; "" for a station without variants
	VariantReason string    // forced | language | bios | default | legacy
	Variants      []string  // what the station offers
	Climate       string    // northern | southern | tropical: picks the town season (ResolveClimate), never sent anywhere
	Bios          *BiosInfo // the known BIOS found in the system folder (nil = none or unknown hash)
	Plazas        []Plaza   // Event Plaza buildings on air now or within plazaLookahead (plaza/index.json)
}

var httpClient = &http.Client{Timeout: 12 * time.Second}

const maxBytes = 32 << 20

func fetch(base, rel string) ([]byte, error) {
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		return os.ReadFile(filepath.Join(base, rel))
	}
	if strings.HasPrefix(base, "http://") && !strings.Contains(base, "localhost") && !strings.Contains(base, "127.0.0.1") {
		return nil, errors.New("refusing non-HTTPS station URL")
	}
	var last error
	for i := 0; i < 3; i++ {
		resp, err := httpClient.Get(strings.TrimRight(base, "/") + "/" + rel)
		if err == nil {
			b, rerr := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
			resp.Body.Close()
			switch {
			case resp.StatusCode == 404:
				return nil, fmt.Errorf("%s: not found", rel)
			case resp.StatusCode != 200:
				last = fmt.Errorf("%s: HTTP %d", rel, resp.StatusCode)
			case rerr != nil:
				last = rerr
			case len(b) > maxBytes:
				return nil, fmt.Errorf("%s: response too large", rel)
			default:
				return b, nil
			}
		} else {
			last = err
		}
		time.Sleep(time.Duration(i+1) * 400 * time.Millisecond)
	}
	return nil, last
}

// getJSON returns (fellBack, error). With refresh the network comes first, with an atomic cache write, and the cache is
// the fallback; fellBack says the network was tried and failed. Without refresh the cache is read by choice and
// fellBack is false: nothing failed, so nothing is "offline".
func getJSON(base, rel string, v any, refresh bool) (bool, error) {
	cp := filepath.Join(config.Sub("cache"), "api", filepath.FromSlash(rel))
	if refresh {
		if b, err := fetch(base, rel); err == nil && json.Unmarshal(b, v) == nil {
			_ = os.MkdirAll(filepath.Dir(cp), 0o755)
			if os.WriteFile(cp+".tmp", b, 0o644) == nil {
				_ = os.Rename(cp+".tmp", cp)
			}
			return false, nil
		}
	}
	b, err := os.ReadFile(cp)
	if err != nil {
		return refresh, fmt.Errorf("%s unavailable and not cached", rel)
	}
	return refresh, json.Unmarshal(b, v)
}

func isoWeek(t time.Time) string {
	y, w := t.UTC().ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

func parseEntries(es []Entry) []Entry {
	out := es[:0]
	for _, e := range es {
		s, err1 := time.Parse(tsFmt, e.StartS)
		t, err2 := time.Parse(tsFmt, e.EndS)
		if err1 != nil || err2 != nil || !t.After(s) {
			continue
		}
		e.Start, e.End = s, t
		out = append(out, e)
	}
	return out
}

// Load builds a snapshot: catalog, station config and the schedules of the current and next ISO week
// (or the fallback loop when neither exists).
func Load(base string, now time.Time, refresh bool) (*Data, error) {
	return LoadWith(base, now, refresh, Options{})
}

type scheduleIndex struct {
	Default  string                     `json:"default"`
	Variants map[string]json.RawMessage `json:"variants"`
}

// LoadWith is Load with the schedule variant chosen by opt (see ChooseVariant).
func LoadWith(base string, now time.Time, refresh bool, opt Options) (*Data, error) {
	d := &Data{Now: now}
	var cat struct {
		Items []Manifest `json:"items"`
	}
	c1, err := getJSON(base, "catalog.json", &cat, refresh)
	if err != nil {
		return nil, err
	}
	d.Offline = c1
	if c1 {
		// The network just failed (after its retries): the other files go straight to the cache instead of each
		// waiting through its own retries, which took minutes with no connection.
		refresh = false
	}
	d.Catalog = map[string]Manifest{}
	for _, m := range cat.Items {
		d.Catalog[m.ID] = m
	}
	_, _ = getJSON(base, "station.json", &d.Station, refresh)
	d.Bios = DetectBios(opt.SystemDir, d.Station.Bios)
	prefix := "schedules/"
	d.VariantReason = "legacy"
	var ix scheduleIndex
	if _, err := getJSON(base, "schedules/index.json", &ix, refresh); err == nil && len(ix.Variants) > 0 {
		for id := range ix.Variants {
			d.Variants = append(d.Variants, id)
		}
		sort.Strings(d.Variants)
		biosLang := ""
		if d.Bios != nil {
			biosLang = d.Bios.Language
		}
		lang := opt.Lang
		if lang == "" || lang == "en" { // "en" is the config default, not a statement: the environment may say Japanese
			if env := SystemLanguage(); env != "" {
				lang = env
			}
		}
		v, why := ChooseVariant(opt.Setting, lang, biosLang)
		if _, ok := ix.Variants[v]; !ok {
			v, why = ix.Default, "default"
			if _, ok := ix.Variants[v]; !ok {
				v = d.Variants[0]
			}
		}
		d.Variant, d.VariantReason = v, why
		prefix = "schedules/" + v + "/"
	}
	zone := opt.Zone
	if zone == "" {
		zone = LocalZone()
	}
	d.Climate = ResolveClimate(opt.Climate, d.Variant, zone)
	for _, s := range d.Station.Slots {
		d.SlotIDs = append(d.SlotIDs, s.ID)
	}
	if len(d.SlotIDs) == 0 {
		d.SlotIDs = []string{"main"}
	}
	for k := 0; k < 2; k++ {
		var sc schedule
		cached, err := getJSON(base, prefix+isoWeek(now.AddDate(0, 0, 7*k))+".json", &sc, refresh)
		if err == nil {
			d.Entries = append(d.Entries, parseEntries(sc.Entries)...)
			d.Town = append(d.Town, sc.Town...)
			d.Offline = d.Offline || cached
		}
	}
	live := false
	for _, e := range d.Entries {
		if e.End.After(now) {
			live = true
		}
	}
	if !live {
		if err := d.loadFallback(base, prefix, refresh); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(d.Entries, func(i, j int) bool { return d.Entries[i].Start.Before(d.Entries[j].Start) })
	d.loadPlazas(base, refresh)
	return d, nil
}

func (d *Data) loadFallback(base, prefix string, refresh bool) error {
	var sc schedule
	if _, err := getJSON(base, prefix+"fallback.json", &sc, refresh); err != nil {
		return err
	}
	anchor, err := time.Parse(tsFmt, sc.Start)
	if err != nil {
		return err
	}
	loop := 7 * 24 * time.Hour
	baseT := anchor.Add(d.Now.Sub(anchor) / loop * loop)
	es := parseEntries(sc.Entries)
	d.Entries = nil
	d.Town = nil
	for k := 0; k < 2; k++ {
		for _, state := range sc.Town {
			a, e1 := time.Parse(tsFmt, state.Start)
			z, e2 := time.Parse(tsFmt, state.End)
			if e1 != nil || e2 != nil {
				continue
			}
			a = baseT.Add(a.Sub(anchor) + time.Duration(k)*loop)
			z = baseT.Add(z.Sub(anchor) + time.Duration(k)*loop)
			state.Start, state.End = a.Format(tsFmt), z.Format(tsFmt)
			state.Fountain = byte(a.Month())
			d.Town = append(d.Town, state)
		}
	}
	for k := 0; k < 2; k++ {
		for _, e := range es {
			e.Start = baseT.Add(e.Start.Sub(anchor) + time.Duration(k)*loop)
			e.End = baseT.Add(e.End.Sub(anchor) + time.Duration(k)*loop)
			e.ID = e.Start.Format("20060102T1504") + "-" + e.Slot + "-" + e.ContentID
			d.Entries = append(d.Entries, e)
		}
	}
	d.Fallback = true
	return nil
}

func (d *Data) SlotName(id string) string {
	for _, s := range d.Station.Slots {
		if s.ID == id {
			return s.Name
		}
	}
	return id
}

func (d *Data) SlotOf(e Entry) string {
	if e.Slot != "" {
		return e.Slot
	}
	return d.SlotIDs[0]
}

// Current returns the entry on air in the slot (or nil).
func (d *Data) Current(slot string, at time.Time) *Entry {
	for i := range d.Entries {
		e := &d.Entries[i]
		if d.SlotOf(*e) == slot && !e.Start.After(at) && at.Before(e.End) {
			return e
		}
	}
	return nil
}

// Upcoming lists the next n entries after at, optionally for one slot ("" = all).
func (d *Data) Upcoming(at time.Time, n int, slot string) []Entry {
	var out []Entry
	for _, e := range d.Entries {
		if e.Start.After(at) && (slot == "" || d.SlotOf(e) == slot) {
			out = append(out, e)
			if len(out) == n {
				break
			}
		}
	}
	return out
}

// CharacterName returns the display name of a character id (falls back to the id).
func (d *Data) CharacterName(id string) string {
	for _, c := range d.Station.Characters {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

// CurrentTown is the town status on air now. The season is always chosen here, on the client, from the player's
// climate (the published one is global): Japan by the JST month, the others by the local month.
func (d *Data) CurrentTown() TownState {
	month := d.Now.In(time.Local).Month()
	if d.Variant == "jp" {
		month = d.Now.In(time.FixedZone("JST", 9*3600)).Month()
	}
	for _, s := range d.Town {
		a, e1 := time.Parse(tsFmt, s.Start)
		z, e2 := time.Parse(tsFmt, s.End)
		if e1 == nil && e2 == nil && !d.Now.Before(a) && d.Now.Before(z) {
			s.Season = SeasonFor(month, d.Climate)
			return s
		}
	}
	m := int(d.Now.UTC().Month())
	return TownState{Fountain: byte(m), Season: SeasonFor(month, d.Climate), NPCs: []int{1, 6}}
}
