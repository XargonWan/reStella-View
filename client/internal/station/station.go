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
	// Short is the building's short name per language for the {on_air} pointer ("Try X at the Temple").
	Short map[string]string `json:"short"`
	// Idle replaces the greeting while the building has nothing to receive (rotated every 2 hours, {on_air} = what
	// the other buildings air now and where). The News Wall uses it in World, where its Japanese magazines are filtered out.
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

// Patch is one manifest `patches` entry: the ROM of this manifest is made on the user's machine by applying the patch
// (embedded in the client, package fanpatch) to the file whose SHA-256 is AppliesToSHA256; ResultSHA256 must be the
// manifest's ROM hash.
type Patch struct {
	ID              string `json:"id"`
	Format          string `json:"format"`
	SHA256          string `json:"sha256"`
	License         string `json:"license"`
	AppliesToSHA256 string `json:"applies_to_sha256"`
	ResultSHA256    string `json:"result_sha256"`
}

// TranslationOrigin is a manifest's `translation_origin`: restella (our machine translation), third_party (the
// author's patch/ROM as published), third_party_derived (the author's work re-targeted by us) or already_english.
type TranslationOrigin struct {
	Origin      string `json:"origin"`
	Credits     string `json:"credits"`
	KnownIssues string `json:"known_issues,omitempty"`
}

// EnglishCredit is the short line shown to the player so a broken game can be traced to its translation; "" when
// the manifest records no origin.
func (m Manifest) EnglishCredit() string {
	o := m.TranslationOrigin
	if o == nil {
		return ""
	}
	switch o.Origin {
	case "restella":
		return "English: reStella View machine translation (AI, unreviewed)"
	case "third_party":
		return "English: patch by " + o.Credits
	case "third_party_derived":
		return "English: patch by " + o.Credits + ", adapted by reStella View"
	case "already_english":
		return "English: original release"
	}
	return ""
}

type Manifest struct {
	ID          string  `json:"id"`
	Patches     []Patch `json:"patches,omitempty"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Region      string  `json:"region"`
	Revision    string  `json:"revision"`
	Files       []File  `json:"files"`
	Bios        *struct {
		Name string `json:"name"`
	} `json:"bios_required"`
	Core struct {
		ID string `json:"id"`
	} `json:"core"`
	LoadMode string `json:"load_mode"`
	// TranslationOrigin says where the English of a translation comes from (wiki Translation-provenance).
	TranslationOrigin *TranslationOrigin `json:"translation_origin,omitempty"`
	Mugshot           *int               `json:"mugshot"`
	Dialogue          *struct {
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
		b, err := os.ReadFile(filepath.Join(base, rel))
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s: %w", rel, errNotFound)
		}
		return b, err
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
				return nil, fmt.Errorf("%s: %w", rel, errNotFound)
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

var errNotFound = errors.New("not found")

func cacheDir() string { return filepath.Join(config.Sub("cache"), "api") }

// loader reads one load's files from one source only: the network (net) or the cache, never a mix. A network load
// keeps what it fetched in memory (got) and writes it to the cache only when the whole set is complete and consistent
// (commit), so the cache always holds the last good snapshot. A Pages deploy serves 404 for some files and the new
// version of others for a while; mixing such a generation into the cache once emptied the town after a Reset.
type loader struct {
	base   string
	net    bool
	got    map[string][]byte
	failed []string // files the network load needed and could not get
}

// get decodes rel into v. With the network, a failure is recorded unless optional says a missing file is normal;
// an optional file that is not found falls back to its cached copy (it is a separate file, no generation to mix).
func (l *loader) get(rel string, v any, optional bool) error {
	if !l.net {
		b, err := os.ReadFile(filepath.Join(cacheDir(), filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("%s unavailable and not cached", rel)
		}
		return json.Unmarshal(b, v)
	}
	b, err := fetch(l.base, rel)
	if err == nil {
		if err = json.Unmarshal(b, v); err == nil {
			l.got[rel] = b
			return nil
		}
	}
	if optional && errors.Is(err, errNotFound) {
		if cb, cerr := os.ReadFile(filepath.Join(cacheDir(), filepath.FromSlash(rel))); cerr == nil && json.Unmarshal(cb, v) == nil {
			return nil
		}
		return err
	}
	l.failed = append(l.failed, rel)
	return err
}

// commit writes the fetched set into the cache: every file to a temporary name first, then all renamed, so a crash
// or a full disk never leaves half a generation behind.
func (l *loader) commit() {
	var tmps [][2]string
	for rel, b := range l.got {
		cp := filepath.Join(cacheDir(), filepath.FromSlash(rel))
		if os.MkdirAll(filepath.Dir(cp), 0o755) != nil || os.WriteFile(cp+".tmp", b, 0o644) != nil {
			for _, t := range tmps {
				_ = os.Remove(t[0])
			}
			return
		}
		tmps = append(tmps, [2]string{cp + ".tmp", cp})
	}
	for _, t := range tmps {
		_ = os.Rename(t[0], t[1])
	}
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
//
// With refresh the whole set comes from the network and replaces the cache only when it is complete and consistent;
// otherwise (offline, a Pages deploy half done, a catalog that does not know a programme on air) the previous good
// snapshot is loaded from the cache and marked Offline. Without refresh the cache is read by choice (not Offline).
func LoadWith(base string, now time.Time, refresh bool, opt Options) (*Data, error) {
	if !refresh {
		return load(&loader{base: base}, now, opt)
	}
	l := &loader{base: base, net: true, got: map[string][]byte{}}
	d, err := load(l, now, opt)
	if err == nil && len(l.failed) == 0 && d.consistent() {
		l.commit()
		return d, nil
	}
	c, cerr := load(&loader{base: base}, now, opt)
	if cerr == nil {
		c.Offline = true
		return c, nil
	}
	if err == nil { // no snapshot yet: what the network gave is all there is
		d.Offline = true
		return d, nil
	}
	return nil, err
}

// consistent: every programme on air now is known to the catalog. A catalog and a schedule of different generations
// drop entries from the town, so such a set is not a good snapshot.
func (d *Data) consistent() bool {
	for _, e := range d.Entries {
		if !e.Start.After(d.Now) && d.Now.Before(e.End) && e.ContentID != "" {
			if _, ok := d.Catalog[e.ContentID]; !ok {
				return false
			}
		}
	}
	return true
}

type indexWeeks struct {
	Weeks []string `json:"weeks"`
}

func load(l *loader, now time.Time, opt Options) (*Data, error) {
	d := &Data{Now: now}
	var cat struct {
		Items []Manifest `json:"items"`
	}
	if err := l.get("catalog.json", &cat, false); err != nil {
		return nil, err // with the network: nothing else is tried, the cache answers at once
	}
	d.Catalog = map[string]Manifest{}
	for _, m := range cat.Items {
		d.Catalog[m.ID] = m
	}
	_ = l.get("station.json", &d.Station, true)
	d.Bios = DetectBios(opt.SystemDir, d.Station.Bios)
	prefix := "schedules/"
	d.VariantReason = "legacy"
	var ix scheduleIndex
	listed := map[string]bool{} // weeks the index promises: missing one is a failure, not a week not yet published
	if err := l.get("schedules/index.json", &ix, true); err == nil && len(ix.Variants) > 0 {
		for id := range ix.Variants {
			d.Variants = append(d.Variants, id)
		}
		sort.Strings(d.Variants)
		biosLang := BiosLanguage(d.Bios, opt.BIOSTranslation)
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
		var w indexWeeks
		if json.Unmarshal(ix.Variants[v], &w) == nil {
			for _, k := range w.Weeks {
				listed[k] = true
			}
		}
	} else if l.net && err != nil && !errors.Is(err, errNotFound) {
		l.failed = append(l.failed, "schedules/index.json")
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
		week := isoWeek(now.AddDate(0, 0, 7*k))
		if err := l.get(prefix+week+".json", &sc, !listed[week]); err == nil {
			d.Entries = append(d.Entries, parseEntries(sc.Entries)...)
			d.Town = append(d.Town, sc.Town...)
		}
	}
	live := false
	for _, e := range d.Entries {
		if e.End.After(now) {
			live = true
		}
	}
	if !live {
		if err := d.loadFallback(l, prefix); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(d.Entries, func(i, j int) bool { return d.Entries[i].Start.Before(d.Entries[j].Start) })
	d.loadPlazas(l)
	return d, nil
}

func (d *Data) loadFallback(l *loader, prefix string) error {
	var sc schedule
	if err := l.get(prefix+"fallback.json", &sc, false); err != nil {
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
