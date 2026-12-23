// Package town builds the BS-X town broadcast (one folder per slot/building) from the schedule,
// using only files the user owns, and prepares the content to start in the core.
package town

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/biospatch"
	"github.com/XargonWan/reStella-View/client/internal/bsx"
	"github.com/XargonWan/reStella-View/client/internal/config"
	"github.com/XargonWan/reStella-View/client/internal/resolve"
	"github.com/XargonWan/reStella-View/client/internal/scan"
	"github.com/XargonWan/reStella-View/client/internal/station"
)

const maxFilesPerFolder = 10 // SatellaWave: folder file limit

// FirstProgram is the first program number given to a downloadable file (shifted left by 8 in the channel number).
const FirstProgram = 1

// Build assembles the broadcast for the entries on air now and next, per building.
func Build(d *station.Data, ix *scan.Index, systemDir, lang string, tz *time.Location) (*bsx.Broadcast, error) {
	return BuildWith(d, ix, systemDir, lang, tz, Options{})
}

// Options are the client capabilities that change what the town offers.
type Options struct {
	// Extended lists standalone games (load_mode "rom") inside their building as Extended Broadcast markers
	// (bsx.Marker). Only for a client whose core runs the BS-X with a Memory Pack and exposes WRAM, so it can see the
	// marker run; otherwise those games stay reachable only from the client's own building card.
	Extended bool
	// NoBIOSPatches boots the user's BIOS exactly as it is, without the project's in-memory text patches
	// (package biospatch; Settings "BIOS text fixes").
	NoBIOSPatches bool
	// BIOSTranslation turns a Japanese BIOS with a known fan translation into the English one in memory
	// (biospatch.Translate; Settings "English BIOS (fan translation)"). The patch is downloaded into CacheDir.
	BIOSTranslation bool
	CacheDir        string
	// Note, when set, receives a line for the user about the fan translation (applied, or why the original boots).
	Note func(string)
}

// BootBIOS returns the bytes to write as the content to boot: the user's BIOS, turned into English by its fan
// translation when opt.BIOSTranslation asks for it and one is known for its hash, then with the matching biospatch
// text fixes (unless opt.NoBIOSPatches). Any failure keeps the previous bytes. The user's own file is never written.
func BootBIOS(bios []byte, opt Options) []byte {
	note := func(s string) {
		if opt.Note != nil {
			opt.Note(s)
		}
	}
	if opt.BIOSTranslation && biospatch.TranslationFor(biospatch.SHA256(bios)) != nil {
		out, t, err := biospatch.Translate(bios, opt.CacheDir)
		if err != nil {
			note("English BIOS not applied (" + err.Error() + "): booting your Japanese BIOS as it is")
		} else {
			bios = out
			note("English BIOS: " + t.Name + ", " + t.Credit)
		}
	}
	if opt.NoBIOSPatches {
		return bios
	}
	out, _ := biospatch.Apply(bios)
	return out
}

// MarkerColour is the screen colour (BGR555, deep blue) a marker shows while the client takes over.
const MarkerColour = 0x5000

// BuildWith is Build with client options.
func BuildWith(d *station.Data, ix *scan.Index, systemDir, lang string, tz *time.Location, opt Options) (*bsx.Broadcast, error) {
	used := map[uint16]bool{}
	lci := func() uint16 { v := bsx.NextLCI(used); used[v] = true; return v }
	b := &bsx.Broadcast{
		Welcome: bsx.Channel{Service: 0x0101, Program: 0x0004, Name: "Welcome Message", LCI: lci(), Timeout: 10, Type: bsx.TypeMessage},
		Town:    bsx.Channel{Service: 0x0101, Program: 0x0005, Name: "Town Status", LCI: lci(), Timeout: 10, Type: bsx.TypeTown},
		Dir:     bsx.Channel{Service: 0x0101, Program: 0x0006, Name: "Directory", LCI: lci(), Timeout: 10, Type: bsx.TypeDirectory},
		TownApu: 3,
		Extra:   []bsx.Channel{{Service: 0x0101, Program: 0x0008, Name: "Time Channel [BS-X]", Timeout: 10}, {Service: 0x0102, Program: 0x0030, Name: "Time Channel [Game]", Timeout: 10}},
	}
	state := d.CurrentTown()
	b.TownFountain, b.TownSeason = state.Fountain, state.Season
	for _, id := range state.NPCs {
		_, resident := Residents[id]
		_, event := Events[id]
		if resident || event {
			b.TownNPC[id] = true
		}
	}
	b.WelcomeTx = bsx.Cut(d.Render("welcome", nil, lang), 99)
	slots := d.Station.Slots
	if len(slots) == 0 {
		slots = []station.Slot{{ID: d.SlotIDs[0], Name: "Main", BuildingID: 2, Mugshot: 16}}
	}
	// Program number 0x0000 is never listed by the BS-X BIOS (verified in Snes9x with the real BIOS: the file carrying
	// it is missing from the Receive Program list while the same file with any other number shows). SatellaWave starts
	// there, so its first file would be invisible: allocation starts at 1.
	// The Event Plaza building of the event on air (hash already verified by station.loadPlazas). The BIOS shows
	// whatever the directory carries, so outside the event window no plaza is exported at all.
	plaza := d.PlazaOnAir(d.Now)
	plazaTZ, plazaLang := tz, lang
	if d.Variant == "jp" {
		plazaTZ, plazaLang = JST, "ja"
	}
	plazaLine := PlazaLine(d, plazaLang, plazaTZ)
	nextProg := uint16(FirstProgram)
	var nextID byte
	for _, sl := range slots {
		gr := sl.Greeting[lang]
		if gr == "" {
			gr = sl.Greeting["en"]
		}
		fo := &bsx.Folder{Name: bsx.Cut(sl.Name, 20), Message: bsx.Cut(gr, 254), ID: byte(sl.BuildingID), Mugshot: byte(sl.Mugshot)}
		// Only what is on air now. The BS-X BIOS does not enforce a file's time window: whatever the directory lists can
		// be received, so listing the next programmes let a player receive and play one hours before it airs. A restart
		// (the Reset button) builds the directory again for the programmes then on air.
		var rows []station.Entry
		for i := range d.Entries {
			e := &d.Entries[i]
			if d.SlotOf(*e) == sl.ID && !e.Start.After(d.Now) && d.Now.Before(e.End) {
				rows = append(rows, *e)
			}
		}
		for _, e := range rows {
			if d.SlotOf(e) != sl.ID {
				continue
			}
			if len(fo.Files) >= maxFilesPerFolder {
				break
			}
			m, ok := d.Catalog[e.ContentID]
			if !ok {
				continue
			}
			if m.LoadMode == "rom" && !opt.Extended {
				continue // a game that runs by itself is not BS data: without the bridge it has no place in the town
			}
			r := resolve.Check(m, ix, systemDir)
			if r.Status != resolve.Ready || len(r.Files) == 0 {
				continue
			}
			st, en := e.Start.In(tz), e.End.In(tz)
			eh, em := EndClock(st, en)
			_, line := d.Line(&e, lang)
			if m.LoadMode == "rom" {
				// Extended Broadcast: never the game itself (a translation or MSU-1 pack is no BS download), but a
				// small marker whose start proves the player chose it; the client then launches the game.
				f := &bsx.File{
					Channel: bsx.Channel{Service: 0x0103, Program: nextProg << 8, Name: bsx.Cut(e.Title, 20), LCI: lci(), Timeout: 10, Type: bsx.TypeFile},
					ID:      nextID, Desc: bsx.Cut(FitDesc(line, e.Title), 254), Autostart: 1, Dest: 3, AtHome: true,
					Month: byte(st.Month()), Day: byte(st.Day()), StartH: byte(st.Hour()), StartM: byte(st.Minute()), EndH: byte(eh), EndM: byte(em),
					Marker: &bsx.Marker{ContentID: e.ContentID, Token: bsx.MarkerToken(e.ContentID, e.Start.Unix()), Colour: MarkerColour},
				}
				fo.Files = append(fo.Files, f)
				nextProg++
				nextID++
				continue
			}
			path, err := resolve.Materialize(r.Files[0])
			if err != nil {
				continue
			}
			dest := bsx.Destination(r.Files[0].Size)
			f := &bsx.File{
				Channel: bsx.Channel{Service: 0x0103, Program: nextProg << 8, Name: bsx.Cut(e.Title, 20), LCI: lci(), Timeout: 10, Type: bsx.TypeFile},
				ID:      nextID, Desc: bsx.Cut(FitDesc(line, e.Title), 254), Path: path, Autostart: 1, Dest: dest, AtHome: !m.SoundLink(),
				Month: byte(st.Month()), Day: byte(st.Day()), StartH: byte(st.Hour()), StartM: byte(st.Minute()), EndH: byte(eh), EndM: byte(em),
			}
			if len(fo.Files) == 0 && m.Mugshot != nil && *m.Mugshot >= 0 && *m.Mugshot <= 16 {
				fo.Mugshot = byte(*m.Mugshot)
			}
			fo.Files = append(fo.Files, f)
			nextProg++
			nextID++
		}
		// Event Plaza is advertised only when a downloadable event, its reconstructed building or an organiser line
		// (PlazaLine: next episode, construction, after-run) is on air.
		if sl.ID == "event_plaza" && len(fo.Files) == 0 && plaza == nil && plazaLine == "" {
			continue
		}
		if sl.ID == "event_plaza" && len(fo.Files) == 0 && plazaLine != "" {
			fo.Message = plazaLine
		} else if len(fo.Files) == 0 {
			if msg := idleMessage(d, sl, lang); msg != "" {
				fo.Message = bsx.Cut(msg, 254)
			}
		}
		b.Folders = append(b.Folders, fo)
	}
	if plaza != nil && len(b.Folders) > 0 {
		b.Plaza = plaza.XML
	}
	// Satebo speaks through the original welcome channel, not a street NPC ID.
	jp := d.Variant == "jp"
	shift := int(d.Now.Unix() / 7200)
	if jp {
		b.WelcomeTx = bsx.Cut("reStella Viewに接続しました！みんなで復活させるサテラビューだよ！", 99)
	} else {
		b.WelcomeTx = bsx.Cut("You are connected to reStella View: the community Satellaview revival.", 99)
	}
	language := "en"
	if jp {
		language = "ja"
	}
	shops := shopFolders(d, language, &nextID)
	shopNPC := map[int]bool{}
	for _, fo := range shops {
		if fo.Type == 1 {
			shopNPC[int(fo.ID)] = true
			if !b.TownNPC[fo.ID] {
				// SatellaWave allows five ordinary flags at once: the shopkeeper replaces the last resident.
				raised := 0
				for _, on := range b.TownNPC {
					if on {
						raised++
					}
				}
				if raised >= 5 {
					for i := len(state.NPCs) - 1; i >= 0; i-- {
						if _, ok := Residents[state.NPCs[i]]; ok && b.TownNPC[state.NPCs[i]] {
							b.TownNPC[state.NPCs[i]] = false
							break
						}
					}
				}
				b.TownNPC[fo.ID] = true
			}
		}
	}
	b.Folders = append(b.Folders, shops...)
	for _, id := range state.NPCs {
		name, ok := Residents[id]
		if !ok || !b.TownNPC[id] || shopNPC[id] {
			continue // never raise a flag the town has no person for (44/45 are script triggers); a shopkeeper sells
		}
		// Lines live in the station's dialogue (npc_<id>_<n>), shared with the Python launcher; one per 2 hours.
		key := "npc_" + strconv.Itoa(id)
		var lines []string
		for i := 1; ; i++ {
			value := d.Station.Dialogue[key+"_"+strconv.Itoa(i)][language]
			if value == "" {
				break
			}
			lines = append(lines, value)
		}
		line := d.Station.Dialogue[key][language]
		if len(lines) > 0 {
			line = lines[shift%len(lines)]
		} else if line == "" {
			line = map[bool]string{false: "Hello!", true: "こんにちは！"}[jp]
		}
		b.Folders = append(b.Folders, &bsx.Folder{Name: name, Message: bsx.Cut(festiveLine(line, id, d.Now, jp), 254), Type: 1, ID: byte(id), Mugshot: 16})
	}
	applyMargin(b)
	return b, nil
}

// applyMargin pre-wraps every text the town writes for the BIOS box that shows it (bsx box geometry) and indents each
// line (bsx.Margin), so it does not touch the left border: a building's message in the 32x3 door box (no paging), a
// person's dialogue at 32 columns (A pages), a file description in the 25x3 box beside the mugshot, building names
// centred in their 20-column label. Item descriptions are one line of the 25-column box: indent only.
func applyMargin(b *bsx.Broadcast) {
	b.WelcomeTx = bsx.Margin(b.WelcomeTx, 99)
	for _, fo := range b.Folders {
		if fo.Type == 0 {
			fo.Name = bsx.CenterName(fo.Name)
			fo.Message = bsx.MarginBox(fo.Message, 254, bsx.LineWidth, bsx.BoxLines)
		} else {
			fo.Message = bsx.Margin(fo.Message, 254)
		}
		for _, f := range fo.Files {
			f.Desc = bsx.MarginBox(f.Desc, 254, bsx.DescWidth, bsx.BoxLines)
		}
		for i := range fo.Items {
			if it := &fo.Items[i]; it.Desc != "" {
				ind := bsx.MarginIndent(it.Desc)
				it.Desc = ind + bsx.Cut(it.Desc, bsx.DescWidth-len(bsx.SJIS(ind)))
			}
		}
	}
}

// FitDesc shortens the programme title inside a description (whole words, then an ellipsis) until the description
// fits the 25x3 box beside the mugshot. Same rule as fit_desc in the Python launcher.
func FitDesc(line, title string) string {
	if title == "" || !strings.Contains(line, title) {
		return line
	}
	t := bsx.Elide(title, func(v string) bool {
		return bsx.Fits(strings.Replace(line, title, v, 1), bsx.DescWidth, bsx.BoxLines)
	})
	if t == "" {
		return line
	}
	return strings.Replace(line, title, t, 1)
}

// EndClock is the end time written in a file's broadcast window. A window crossing local midnight keeps its real
// end clock time (23:30-0:30): verified with the real BIOS (client/cmd/probe), the Receive Program list shows
// "23:30~ 0:30" and the file downloads, since the BIOS neither rejects an end earlier than the start nor enforces
// the window. Only a window of a day or more, which a clock time cannot express, is clipped to 23:59.
func EndClock(st, en time.Time) (h, m int) {
	if en.Sub(st) >= 24*time.Hour {
		return 23, 59
	}
	return en.Hour(), en.Minute()
}

// Residents names the BS-X person ids the town may raise (SatellaWave's people list). Only these get a flag and a
// dialogue folder; keep it equal to RESIDENTS in launcher/restella_launcher/town.py.
var Residents = map[int]string{
	1: "Dr. Hiroshi", 2: "Dororin", 5: "Ghost", 6: "Otakuman", 7: "Gorou", 8: "Samson", 9: "Gozen Reiji",
	10: "Tamotsu Sekishita", 11: "Mr. Arai", 12: "Rinzo Charikawa", 13: "Star Rarawo", 14: "Manbei", 15: "Kenichi",
	16: "Youta", 17: "MIO", 18: "MIO", 19: "Reiko", 20: "Marina", 21: "Akane", 22: "Mako", 23: "Midori",
	24: "Suzu Charikawa", 25: "Ms. Sera", 26: "Secretary Akiko", 27: "Tomoko Shirase", 28: "Yuka Tsutsumi",
	29: "Ina Sanda", 30: "Miki", 31: "Asaji Kayo", 32: "Kimono Girl", 33: "Ikebe", 34: "Ms. Ochiyo", 35: "Old Woman",
	36: "Tell", 37: "Sachiko", 38: "Akiko", 39: "Rocky", 40: "Jitsu Hyoue", 41: "Quack", 42: "TeeVee", 43: "Wide TeeVee",
}

// Events names the event people the schedule may raise without a dialogue folder: the BIOS runs them itself (Mr.
// Money pays 500/1000/5000G for 56/57/58, Fisher Take 46 buys fish). Keep equal to EVENTS in the Python launcher.
var Events = map[int]string{46: "Fisher Take", 56: "Mr. Money", 57: "Mr. Money", 58: "Mr. Money"}

// Shop is one of the four ROM item sellers the BS-X BIOS knows (docs/wiki/Native-economy-research.md): the BIOS adds
// its ROM items itself when the directory carries a shop folder (purpose 1) of that kind and ID. Open hours (JST,
// From <= hour < To, wrapping past midnight) are editorial (ours): no source says when each shop aired.
type Shop struct {
	Key      string // station dialogue keys shop_<Key>_{greeting,item,desc,usage}
	NPC      bool   // a person (folder type 1, town flag raised) instead of a building
	ID       byte   // SatellaWave building or person id
	Name     string
	From, To int
}

// Shops: building 8 Convenience Center, 6 Beach House, 20 Sewerage, person 1 Dr. Hiroshi. Keep equal to SHOPS in
// launcher/town.py. The hours apply to the Japan schedule only: World players live in every timezone, so in World
// every shop is always open (like the residents, whose JST windows World ignores too).
var Shops = []Shop{
	{Key: "b8", ID: 8, Name: "Convenience Center", From: 0, To: 24}, // a convenience store: open around the clock
	{Key: "b6", ID: 6, Name: "Beach House", From: 9, To: 19},
	{Key: "b20", ID: 20, Name: "Sewerage", From: 21, To: 3},
	{Key: "p1", NPC: true, ID: 1, Name: "Dr. Hiroshi", From: 13, To: 18},
}

// SouvenirPrice is the price of each shop's text-only souvenir (ours).
const SouvenirPrice = 100

// Open reports whether the shop is open at t (hours in JST, like the town residents).
func (s Shop) Open(t time.Time) bool {
	h := t.UTC().Add(9 * time.Hour).Hour()
	if s.From < s.To {
		return s.From <= h && h < s.To
	}
	return h >= s.From || h < s.To
}

// shopFolders are the shop folders open at now (always outside the Japan schedule, the only one with language "ja"),
// each with one souvenir broadcast item (text only, ours). ROM items are
// never broadcast: the BIOS lists them itself for these sellers, and a broadcast copy would be an inert RAM item.
func shopFolders(d *station.Data, language string, nextID *byte) []*bsx.Folder {
	text := func(key, part string) string {
		v := d.Station.Dialogue["shop_"+key+"_"+part]
		if v[language] != "" {
			return v[language]
		}
		return v["en"]
	}
	var out []*bsx.Folder
	for _, s := range Shops {
		if (language == "ja" && !s.Open(d.Now)) || text(s.Key, "item") == "" {
			continue
		}
		fo := &bsx.Folder{Name: s.Name, Message: bsx.Cut(text(s.Key, "greeting"), 254), ID: s.ID, Purpose: 1, Mugshot: 16}
		if s.NPC {
			fo.Type = 1
		}
		fo.Items = []bsx.Item{{ID: *nextID, Name: bsx.Cut(text(s.Key, "item"), 20), Desc: bsx.Cut(text(s.Key, "desc"), 36),
			Usage: text(s.Key, "usage"), Price: SouvenirPrice}}
		*nextID++
		out = append(out, fo)
	}
	return out
}

// Prepare exports the broadcast to a cache folder and copies the BS-X BIOS next to it as the content to boot.
// Returns the content path (BS-X Town.sfc).
func Prepare(d *station.Data, ix *scan.Index, systemDir, lang string) (string, error) {
	p, _, err := PrepareBroadcast(d, ix, systemDir, lang)
	return p, err
}

// PrepareBroadcast is Prepare that also returns what was built, so the client can show what the BS-X is being offered.
func PrepareBroadcast(d *station.Data, ix *scan.Index, systemDir, lang string) (string, *bsx.Broadcast, error) {
	return PrepareBroadcastWith(d, ix, systemDir, lang, Options{})
}

// Selection reads the WRAM of a running BS-X for an Extended Broadcast marker (bsx.ReadMarker). ran is false while
// no marker has started. When one has, contentID is the standalone content the player chose, or "" if the marker does
// not belong to b: another directory revision (received before a live update or a restart) or a token b does not
// offer. Such a stale selection must never launch anything.
func Selection(b *bsx.Broadcast, wram []byte) (contentID string, ran bool) {
	rev, token, ok := bsx.ReadMarker(wram)
	if !ok {
		return "", false
	}
	if b == nil || rev != b.ExportID {
		return "", true
	}
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			if f.Marker != nil && f.Marker.Token == token {
				return f.Marker.ContentID, true
			}
		}
	}
	return "", true
}

// HasMarkers says whether b lists any Extended Broadcast marker.
func HasMarkers(b *bsx.Broadcast) bool {
	for _, fo := range b.Folders {
		for _, f := range fo.Files {
			if f.Marker != nil {
				return true
			}
		}
	}
	return false
}

// PrepareBroadcastWith is PrepareBroadcast with client options.
func PrepareBroadcastWith(d *station.Data, ix *scan.Index, systemDir, lang string, opt Options) (string, *bsx.Broadcast, error) {
	bios := filepath.Join(systemDir, "BS-X.bin")
	data, err := os.ReadFile(bios)
	if err != nil {
		return "", nil, errors.New("BS-X.bin not found in the system folder")
	}
	b, err := BuildWith(d, ix, systemDir, lang, time.Local, opt)
	if err != nil {
		return "", nil, err
	}
	out := filepath.Join(config.Sub("cache"), "town")
	// Preserve a rolling revision outside the town cache, like SatellaWave's lastExportID.
	// A constant zero can leave a receiver with no indication that the directory changed.
	revisionPath := filepath.Join(config.Sub("cache"), "town-revision")
	if previous, err := os.ReadFile(revisionPath); err == nil && len(previous) == 1 {
		b.ExportID = previous[0] + 1
	} else {
		b.ExportID = 1
	}
	_ = os.RemoveAll(out)
	if _, err := bsx.Export(b, out); err != nil {
		return "", nil, err
	}
	if err := os.WriteFile(revisionPath, []byte{b.ExportID}, 0o644); err != nil {
		return "", nil, err
	}
	content := filepath.Join(out, "BS-X Town.sfc")
	return content, b, os.WriteFile(content, BootBIOS(data, opt), 0o644)
}

// festiveLine adds original community-written seasonal greetings, not historical quotations.
func festiveLine(line string, id int, now time.Time, jp bool) string {
	if id == 5 || id >= 39 {
		return line
	}
	t := now.UTC().Add(9 * time.Hour)
	en, ja := "", ""
	if t.Format("01-02") == "12-13" && id == 32 {
		if jp {
			return "今日は聖ルチアの日！イタリアのヴェローナなどでは、子どもたちが聖ルチアとロバに食べ物を用意するよ。夜にお菓子やプレゼントを届けてくれるんだ。"
		}
		return "Today is Saint Lucy's Day! In Verona and other parts of Italy, children leave treats for Saint Lucy and her donkey. During the night, she brings sweets and presents. Happy Saint Lucy's Day!"
	}
	switch t.Format("01-02") {
	case "12-24", "12-25":
		en, ja = "Merry Christmas!", "メリークリスマス！"
	case "10-31":
		en, ja = "Happy Halloween!", "ハッピーハロウィン！"
	case "01-01", "01-02", "01-03":
		en, ja = "Happy New Year!", "あけましておめでとう！"
	case "12-31":
		en, ja = "See you next year!", "よいお年を！"
	case "07-07":
		en, ja = "Happy Tanabata!", "七夕だね！"
	}
	if jp {
		en = ja
	}
	if en == "" {
		return line
	}
	return en + "\n" + line
}
