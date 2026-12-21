// Package town builds the BS-X town broadcast (one folder per slot/building) from the schedule,
// using only files the user owns, and prepares the content to start in the core.
package town

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"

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
		if id >= 0 && id < 64 {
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
			if m.LoadMode == "rom" {
				continue // a game that runs by itself is not BS data: it has no place in the town
			}
			r := resolve.Check(m, ix, systemDir)
			if r.Status != resolve.Ready || len(r.Files) == 0 {
				continue
			}
			path, err := resolve.Materialize(r.Files[0])
			if err != nil {
				continue
			}
			st, en := e.Start.In(tz), e.End.In(tz)
			eh, em := en.Hour(), en.Minute()
			if en.YearDay() != st.YearDay() {
				eh, em = 23, 59 // no cross-midnight windows
			}
			_, line := d.Line(&e, lang)
			dest := byte(1)
			if r.Files[0].Size > 0x80000 {
				dest = 2
			}
			f := &bsx.File{
				Channel: bsx.Channel{Service: 0x0103, Program: nextProg << 8, Name: bsx.Cut(e.Title, 20), LCI: lci(), Timeout: 10, Type: bsx.TypeFile},
				ID:      nextID, Desc: bsx.Cut(line, 254), Path: path, Autostart: 1, Dest: dest, AtHome: !m.SoundLink(),
				Month: byte(st.Month()), Day: byte(st.Day()), StartH: byte(st.Hour()), StartM: byte(st.Minute()), EndH: byte(eh), EndM: byte(em),
			}
			if len(fo.Files) == 0 && m.Mugshot != nil && *m.Mugshot >= 0 && *m.Mugshot <= 16 {
				fo.Mugshot = byte(*m.Mugshot)
			}
			fo.Files = append(fo.Files, f)
			nextProg++
			nextID++
		}
		// Event Plaza is advertised only when a downloadable event is available.
		if sl.ID == "event_plaza" && len(fo.Files) == 0 {
			continue
		}
		b.Folders = append(b.Folders, fo)
	}
	// Satebo speaks through the original welcome channel, not a street NPC ID.
	jp := d.Variant == "jp"
	shift := int(d.Now.Unix() / 7200)
	if jp {
		b.WelcomeTx = bsx.Cut("reStella Viewへようこそ！みんなでサテラビューを復活させるオープンソースプロジェクトだよ！", 99)
	} else {
		b.WelcomeTx = bsx.Cut("Welcome to reStella View! An open, community-driven revival of the original Satellaview.", 99)
	}
	residents := map[int]struct {
		name   string
		en, ja []string
	}{
		1:  {"Dr. Hiroshi", []string{"We're looking for a broadcast scheduler! Help plan weekly programmes and special events.", "reStella View is free and open source. Everyone can help!"}, []string{"番組表を作る仲間を募集中！特別番組も一緒に考えよう。", "reStella Viewは自由なオープンソースのプロジェクトだよ。"}},
		6:  {"Otakuman", []string{"The server sends the schedule, not game ROMs. Keep your own game files on your device.", "Missing a game's ROM? You cannot receive that game until its file is available locally."}, []string{"サーバーが送るのは番組表だけ。ゲームのROMは自分の端末に用意してね。", "ROMがないゲームは受信できないよ。"}},
		18: {"MIO", []string{"Japan is for Japanese audiences. World is for our international community. Choose in the client!", "Japan and World have separate programme schedules. Check which one you selected!"}, []string{"Japanは日本向け、Worldは世界向けの番組表だよ。クライアントで選んでね！", "JapanとWorldでは番組表が違うよ。選んだ方を確認してね！"}},
		2:  {"Dororin", []string{"Who stole the town's name?", "This town still has secrets."}, []string{"街の名前を盗んだのは誰だろう？", "この街にはまだ秘密があるよ。"}},
		5:  {"Ghost", []string{"..."}, []string{"……"}},
		7:  {"Gorou", []string{"Nice day for a walk."}, []string{"散歩にはいい日だね。"}},
		19: {"Reiko", []string{"Hello!"}, []string{"こんにちは！"}},
		20: {"Marina", []string{"See you around!"}, []string{"またね！"}},
		21: {"Akane", []string{"Good to see you!"}, []string{"会えてうれしい！"}},
		22: {"Mako", []string{"Enjoy your day!"}, []string{"今日も楽しんでね！"}},
		30: {"Miki", []string{"Perhaps the stars have a clue."}, []string{"星が何か教えてくれるかも。"}},
		32: {"Kimono Girl", []string{"Hello."}, []string{"こんにちは。"}},
		37: {"Sachiko", []string{"See you later."}, []string{"またあとでね。"}},
		39: {"Rocky", []string{"Woof!"}, []string{"ワン！"}},
		40: {"Jitsu Hyoue", []string{"Meow!"}, []string{"ニャー！"}},
		41: {"Quack", []string{"Quack!"}, []string{"ガーガー！"}},
	}
	for _, id := range state.NPCs {
		if person, ok := residents[id]; ok {
			lines := person.en
			if jp {
				lines = person.ja
			}
			line := lines[shift%len(lines)]
			language := "en"
			if jp {
				language = "ja"
			}
			key := "npc_" + strconv.Itoa(id)
			var configured []string
			for i := 1; ; i++ {
				value := d.Station.Dialogue[key+"_"+strconv.Itoa(i)][language]
				if value == "" {
					break
				}
				configured = append(configured, value)
			}
			if len(configured) > 0 {
				line = configured[shift%len(configured)]
			} else if override := d.Station.Dialogue[key][language]; override != "" {
				line = override
			}
			b.Folders = append(b.Folders, &bsx.Folder{Name: person.name, Message: bsx.Cut(festiveLine(line, id, d.Now, jp), 254), Type: 1, ID: byte(id), Mugshot: 16})
		}
	}
	return b, nil
}

// Prepare exports the broadcast to a cache folder and copies the BS-X BIOS next to it as the content to boot.
// Returns the content path (BS-X Town.sfc).
func Prepare(d *station.Data, ix *scan.Index, systemDir, lang string) (string, error) {
	p, _, err := PrepareBroadcast(d, ix, systemDir, lang)
	return p, err
}

// PrepareBroadcast is Prepare that also returns what was built, so the client can show what the BS-X is being offered.
func PrepareBroadcast(d *station.Data, ix *scan.Index, systemDir, lang string) (string, *bsx.Broadcast, error) {
	bios := filepath.Join(systemDir, "BS-X.bin")
	data, err := os.ReadFile(bios)
	if err != nil {
		return "", nil, errors.New("BS-X.bin not found in the system folder")
	}
	b, err := Build(d, ix, systemDir, lang, time.Local)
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
	return content, b, os.WriteFile(content, data, 0o644)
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
