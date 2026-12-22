# Original town story and resident dialogue

The BS-X town carries the subtitle 「それは名前を盗まれた街の物語」, "the story of the town whose name was stolen"
(title screen, GlitterBerri's interface transcription). It was designed by Yusuke Akamatsu. The player is a rumour
hunter trying to solve the town's mysteries (project.satellaview.org). No conclusion of the mystery is known to have
been broadcast.

## Storyline, as far as the data goes

Labels: **documented** = stated by a source listed below; **reconstructed** = written by reStella View, tied to the
lore and to what the broadcasts plausibly said, never an original quotation.

1. **Arrival** (documented, BIOS text). The BS-X asks the player's name and gender, Satebo says 「『BS-X』の世界へ
   ようこそ！」 ("Welcome to the world of BS-X!") and the player starts outside the red house. The Troublesome Tree
   (せわや木) explains the buttons. The buildings are closed until the satellite brings them to life.
2. **The rumour hunter** (documented). The town has lost its name. The residents talk, and the player collects what
   they say. *Machi Neta Magazine* (街ねたマガジン, earliest attestation 1995-05-29) compiled what the residents said.
3. **The chronology** (documented). *名前を盗まれた街 歴史年表* (earliest attestation 1995-07-17) laid out the mystery's
   history and aimed to collect 1,999 rumours.
4. **Late 1995** (documented). *兄キの香り* (1995-12-01) had the resident Aniki answer players' questions, and
   *街マガアイドル日記 メディアストロベリー* (1995-12-01) told the town idol's development stories.
5. **What the residents say now** (reconstructed). Nobody remembers the old name: Manbei has lived there longest
   and cannot recall it. Ms. Ochiyo misses greeting people by it. Ina Sanda's old maps all have it scratched out.
   Gozen Reiji thinks whoever took it wanted to open a door. Miki's stars cannot name the thief. Ikebe passes on the
   rumour that Tell hides something at home, and Tell denies it. Tamotsu says he has never heard of Otakuman.
   Otakuman will not say who is under the mask. The Ghost asks at night whether you remember the name. Rinzo and
   his granddaughter Suzu say it was once a lovely name. Kenichi's after-school detectives keep the case open.

The story stops there, **with no ending**. Neither the thief nor the name is revealed, because no source tells what
it was. Any later ending will be added only if new material turns up, and it will be labelled.

## Residents and when they walk the town

Ids are the BS-X person ids (decimal; SatellaWave's people list and project.satellaview.org, which numbers them in
hex). Every resident line is **reconstructed** and lives in `station/station.yml` as `npc_<id>_<n>` (en + ja). The
Go client and the Python launcher both read those lines, and one line is shown per two-hour town block.

| Id | Name | Japanese | Documented trait / our role | JST window | Lines |
|---|---|---|---|---|---|
| 1 | Dr. Hiroshi | Dr.ヒロシ | guide: volunteer scheduler | always (guide) | 3 |
| 6 | Otakuman | オタクマン | guide: local game data | always (guide) | 3 |
| 17 | MIO | ＭＩＯ | guide: World/Japan schedules (idol form, outside school hours) | guide; not JST weekdays 08-16 | 2 |
| 18 | MIO | ＭＩＯ | guide: World/Japan schedules (school uniform, JST weekdays 08-16) | guide; JST weekdays 08-16 | 2 |
| 2 | Dororin | ドロリン | sneaks everywhere | 18-06 | 2 |
| 5 | Ghost | ゆうれい | night apparition (no documented personality) | 22-04 | 2 |
| 7 | Gorou | 吾郎 | no documented personality | 06-20 | 2 |
| 8 | Samson | サムソン | no documented personality | 12-20 | 1 |
| 9 | Gozen Reiji | 御前零児 | no documented personality | 18-24 | 1 |
| 10 | Tamotsu Sekishita | 関下保 | computer shop manager, rumored to be Otakuman | 10-20 | 1 |
| 11 | Mr. Arai | あらいさん | no documented personality | 06-18 | 1 |
| 12 | Rinzo Charikawa | 茶利川林蔵 | no documented personality; shares surname with Suzu | 08-18 | 1 |
| 13 | Star Rarawo | 星ララヲ | no documented personality | 18-24 | 1 |
| 14 | Manbei | 萬兵衛 | old but tireless | 05-12 | 2 |
| 15 | Kenichi | 健一 | no documented personality | 15-19 | 1 |
| 16 | Youta | 遊太 | no documented personality | 15-19 | 1 |
| 19 | Reiko | 麗子 | no documented personality (placed after school hours: editorial) | 15-21 | 1 |
| 20 | Marina | マリナ | no documented personality | 15-21 | 1 |
| 21 | Akane | 茜 | no documented personality | 15-21 | 1 |
| 22 | Mako | マコ | no documented personality | 15-21 | 1 |
| 23 | Midori | みどり | no documented personality | 15-21 | 1 |
| 24 | Suzu Charikawa | 茶利川すず | no documented personality; shares surname with Rinzo | 15-19 | 1 |
| 25 | Ms. Sera | 世良さん | Convenience Center cashier | 08-22 | 1 |
| 26 | Secretary Akiko | 瀬暮谷秋子 | Dr. Hiroshi's mysterious secretary | 09-18 | 1 |
| 27 | Tomoko Shirase | 白瀬知子 | no documented personality | 10-20 | 1 |
| 28 | Yuka Tsutsumi | 堤優香 | no documented personality | 10-20 | 1 |
| 29 | Ina Sanda | 三田伊奈 | no documented personality | 10-20 | 1 |
| 30 | Fortuneteller Miki | ミエール未来 | mysterious fortuneteller | 18-02 | 2 |
| 31 | Asaji Kayo | 麻地香代 | no documented personality | 10-20 | 1 |
| 32 | Kimono Girl | 着物の女の子 | no documented personality | 10-18 | 2 |
| 33 | Ikebe | 池辺ラン | knows the town and its residents | 08-20 | 2 |
| 34 | Ms. Ochiyo | おチヨさん | no documented personality | 06-17 | 1 |
| 35 | Old Woman | おばあさん | no documented personality | 06-17 | 1 |
| 36 | Tell | テル | rumored to hide something fishy at home | 10-18 | 1 |
| 37 | Sachiko | サチコ | no documented personality | 12-20 | 1 |
| 38 | Akiko | 明子 | no documented personality | 12-20 | 1 |
| 39 | Rocky | ロッキー | dog | 06-20 | 1 |
| 40 | Jitsu Hyoue | 拾兵衛 | cat | all day | 1 |
| 41 | Quack | ガー | duck | 06-18 | 1 |
| 42 | TeeVee | テレビ君 | works for Dr. Hiroshi; Wide TeeVee's rival | 09-21 | 1 |
| 43 | Wide TeeVee | ワイド君 | works for Dr. Hiroshi; TeeVee's rival | 09-21 | 1 |

### Editorial choices (ours, not historical)

- **Appearance windows.** When each resident appeared in the original town is undocumented. The windows above are
  our plausible guesses: students after school, the fortune teller, Star Rarawo and Gozen Reiji in the evening, the
  Ghost at night, Manbei early in the morning, shop and office people in working hours. They are in
  `RESIDENT_HOURS` in `scheduler/restella_scheduler/generator.py`.
- **World ignores the windows**, because its players live in every timezone. Japan applies them in JST.
- **Five people at a time**, SatellaWave's limit: one guide plus up to four residents drawn by the week seed from the
  people allowed at that hour. The Kimono Girl is forced in on 12-13 for the Saint Lucy greeting when her window
  allows it.
- **Guides with service roles** (reStella View roles, labelled as such): Dr. Hiroshi is looking for a volunteer
  scheduler. Otakuman explains that game data is supplied locally. MIO explains the World and Japan schedules, in
  her school uniform (id 18) on JST weekdays 08-16 and in her idol outfit (id 17) otherwise. Satebo speaks only
  through the welcome channel.
- **Left out**: 0 (coconut), 3 and 4 (Bakusho Mondai, real performers we will not put words in the mouth of),
  44-45 (custom script triggers: raising them replaces the whole town screen in the BIOS) and 47-55 (gameplay
  flags). The clients never raise a flag for an id missing from their resident or event table.
- **Event people (our editorial schedule, historical days unknown)**: Mr. Money (flags 56/57/58 = 500/1000/5000G)
  and Fisher Take (46) are raised from a separate event table (`town.Events` / `EVENTS`), flag only, no dialogue
  folder: the BIOS runs them itself. Because the BIOS re-arms Mr. Money's gift every time a town status without his
  flag arrives, he would pay again on each appearance, so the schedule is the cap: each amount appears ONCE a week,
  for one 2-hour block, on three different days, chosen from the week seed (`generator.event_blocks`). Japan: blocks
  inside 10-22 JST; World: any block, the same UTC instant for every player. Maximum gift per week: 6500G. Fisher
  Take fishes at dawn and dusk: four 2-hour blocks a week inside 04-08 or 16-20 JST (World: any block). An event
  person takes the last resident place, so a block still raises at most five people. Published weeks keep the
  town they were generated with (jp 2026-W52 has no event people; World W52 was re-derived and has them).
- Seasonal greetings (Christmas, New Year, Halloween, Tanabata, 12-31, Saint Lucy) are ours.

## Verified in the real BIOS

Run with `client/cmd/probe` (`-base build/site/api/v1 -npcs <ids> -lang en|ja`), libretro Snes9x (RetroXR fork),
the user's BS-X BIOS (English patch) and a 20:00 JST town:

- Raising a single id makes a sprite appear near the start for 5, 11, 17, 27, 35 and 40 (pixel diff against a town
  with no resident). Other ids spawn out of the starting view and were not checked.
- Ids 44 and 45 replace the whole screen. They are excluded.
- **Talking**: the cat (40) shows the folder message we broadcast. A test string replaced "Meow!", so the BIOS takes
  the folder text. A 110-character English line wraps on word boundaries, three lines per page, and pages with A.
  The Japanese line renders in Shift-JIS with no garbled glyphs, and Japanese breaks inside words as usual.
- **Talking to a human resident: verified** (December 2026) with Otakuman (6), both from the scheduled town and
  forced with `-npcs 6`: the player walks into him (`2600:RIGHT/400` after A every 120 frames to 1900, with an
  existing save) and ONE A at 3050 opens our folder text in full (Japanese, 3 lines, A to close). The folder
  fields are the same as for the cat (type 1, purpose 0, no files, mugshot 16), so no field was missing. The earlier
  failure was the approach: humans walk, the player must be adjacent and facing them, and pressing A every ~20
  frames re-opens the box on its first characters, which looks like a stuck dialogue. Press A once and wait.
  Tomoko Shirase (27) and resident 35 were not re-tested.
- The new hours take effect in weeks generated from now on. A published Japan week is never rewritten, and the
  unfinished World week was re-derived.

## Sources

- https://glitterberri.com/satellaview/interface-and-town/ (BIOS text, Satebo greeting, Troublesome Tree)
- https://project.satellaview.org/games/bsx-npcs.html (resident ids, names and traits)
- https://god-bird.net/research/satellaview.html and satellaprograms.html (town publications and dates)
- https://w.atwiki.jp/nitendo/pages/8726.html, https://w.atwiki.jp/bsxx/pages/20.html, https://bsx.seesaa.net/article/47944454.html
- https://www.timeextension.com/features/the-incredible-story-of-satellaview-nintendos-satellite-modem-snes-add-on
- SatellaWave `peopleList` and NPC checklist (`tools/satellawave`)

## Recovery policy

Keep ROM-resident dialogue, transmitted street dialogue and building receptionist dialogue apart. For each line,
record source, date, speaker, location, original language, translation and confidence. Label new dialogue as
reconstructed and service announcements as reStella View. The client preserves native ROM interactions such as the
Troublesome Tree. Next archival targets: surviving magazine scans (Famimaga, Famitsu, Satellaview Tsushin) and
SatellaWalker recordings. An original line found there replaces the reconstructed one, and its label changes to
documented.
