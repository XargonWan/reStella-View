# Town buildings: what each one aired, and what reStella View airs there

The BS-X town has 21 places a broadcast folder can name (SatellaWave building ids 0-20). Until now reStella
View used six. This page records what the original service (1995-2000) did with every building, how sure we
are, and what each building airs now. Everything marked **ours** is an editorial choice of reStella View.

## Sources

| Key | Source | What it gives |
|---|---|---|
| **KB** | Satella View Archive, "kabe shinbun" daily guide transcriptions, `satella.kirara.st/kabe/index.php?date=YYYYMMDD` | Day timetables 1995-06-04 .. 1997-03-31, each programme followed by its building in 《》. Sampled every 3rd day (638 pages, 223 with a guide); counts below are rows in that sample. Fan transcription: the site warns entries may be incomplete or estimated. |
| **FT** | *Famicom Tsushin*, 27 June 1995, p.137, and *Super Famicom Hoso Kanzen Guide* p.9, quoted on god-bird.net `research/satellaview.html` | One-line role of each building in 1995. |
| **ST** | *Monthly Satellaview Tsushin* No. 9 (Feb 1996), Super Famicom Hour programme guide (archive.org scan, OCR) | Which radio show + magazine aired from which building. |
| **GB** | god-bird.net `research/satellaprograms.html` (from Famimaga/Famitsu) | Magazine list and contents. |
| **GL** | glitterberri.com "Interface and Town" (BIOS text) | What each building says when nothing is broadcast. |
| **PS** | Project Satellaview town map (`project.satellaview.org/games/bsx-map.html`) | Descriptions (Tamotsu's computer shop, Manbei's traditional shop, ...). |
| **MK** | sound.jp/mikarin `bag.html` (fan audio archive) | Satella Q (Mar 1998) and BS Super Mario Collection (1997-98) listed under Bagpotamia Temple. |

Confidence: **high** = a timetable names the building for that title or series many times; **medium** = few
rows or a series match rather than the exact title; **low** = only a one-line description; **none** = nothing
found, the role is ours.

## Per building

| Id | Building | What the original aired (sources) | Confidence | reStella View now |
|---|---|---|---|---|
| 0 | Robot Tower ロボットビル | 1995: "Sunday Bakabon" talk block (FT); Houkago no Ousama radio magazines (Bakushow Mondai, Matsumoto Rika & Mieno Hitomi, 16-17 JST, ST, KB); *Jigsaw Kids* (Uchida Yuki) and *Yuki no Waiwai Kids* (Feb-Mar 1996) as games (KB 194 rows). PS: where Dr. Hiroshi works. BIOS idle text: "Function has ceased" (GL). | high | slot `robot_tower`: *Yuki no Waiwai Kids 3-16* and *Bakushow Mondai no Houkago Ousama - Kayoubi* (each the second programme of a combined dump, selected by `program_header`). Greeting ours. |
| 1 | News Wall かべ新聞社 | Town news (FT); NABA-chan music magazine, Satespo, Kabe Shinbun News (KB 406); GB: Machi Neta Magazine (residents' talk), Kabe Shinbun News (programme guide, events), History Timeline (town rumours). | high | unchanged (magazines) + **news stand fallback** (below). |
| 2 | Broadcast Station 放送局 | St.GIGA (FT); Media Strawberry, Akamatsu's DAYS, Machi Magazine, classics (KB 2830). | high | unchanged. |
| 3 | Burger Shop バーガーショップ | "Also a kind of item shop" (FT); *Yuuki Nae no GE-MU no Tsubo* (116), UP TO BOY (49), *Dokidoki Penguin Kazoku* (3) (KB). | high | slot `burger_shop`: *GE-MU no Tsubo*, *Konae-chan no Dokidoki Penguin Kazoku*. No item shop: the BIOS has no ROM item list for building 3 (Native-economy-research). |
| 4 | Police Box 交番 | From Oct 1996: *Special Tee Shot* (181), *Yoshi no Panepon BS* (98), *Dr. Mario BS* (28), event notices and a results magazine (KB). FT: "ask for help, often on patrol". | high | slot `police_box`: *Special Tee Shot*, *Yoshi no Panepon BS*, *Dr. Mario*. |
| 5 | Calculator Building 電卓ビル | Hudson: UNDAKE30 radio (Mon 17:30, ST) and *Same Game* releases (KB 734, e.g. Mario version 77). PS: computer shop of Tamotsu. | high | slot `calculator_building`: *UNDAKE30 Same Game Daisakusen Mario Version*. |
| 6 | Beach House 海の家 (shop) | Bait shop (GL items); also Ijuin Hikaru's radio magazine and *Penguin Kazoku* (KB 127). | high | not a slot: left to the shop work (items.json). Programmes noted only. |
| 7 | Stadium 競技場 | Sports tournaments (FT); KB 335. | high | unchanged. |
| 8 | Convenience Center コンビニビル (shop) | Item shop (FT, GL). No programme in KB. | high (shop) | not a slot (shop). |
| 9 | Saotome Girls School 早乙女学園 | Classic SFC games in rotation (KB 1546: Formation Soccer, Wild Guns, F-Zero, Triforce, Lemmings, Dokapon IV, Darius Force, Sonic Blast Man, ...); *Suteki ni Kataomoi* (Hosokawa Fumie) radio, Thu 17:00 (ST). | high | slot `girls_school`: 11 classics seen there (list in `station/buildings.yml`). Which classics move is ours: the same titles also rotated through other buildings. |
| 10 | Game Factory ゲーム工場 | Tamori's Picross lessons (FT); classics (KB 5368). | high | unchanged. |
| 11 | Department Store デパート | "Pricier items" (FT); in KB (6037 rows) add-on data for compatible cassettes: Derby Stallion 96 stallion data, RPG Tsukuru 2 scenarios, SD Gundam G Next unit/map data, Same Game piece editor/data, Tenpai replays, Bass Fishing magazine, Ongaku Tsukuru scores. | high | slot `department_store`: SD Gundam G Next unit & map data, two Same Game character packs (data, no games). |
| 12 | Game Museum ゲーム博物館 | "Everything about games" (FT); classics, Enix/Game Tora radio (ST, KB 4343). | high | unchanged (minus the classics moved to Girls School). |
| 13 | Abacus Building そろばんビル | *Waiwai Check* (70), *Satella Q* (58), Tamori's *Sunday Seminar* radio, Sun 16-17 (ST, KB 132). PS: Manbei's traditional shop. | high | slot `abacus_building`: *Waiwai Check 3-7* and *Waiwai Check 3-21 Saihousou*. |
| 14 | Tofu Hall とうふビル | "Still under construction, all white" (FT); *Bakushow Mondai no Silicon Chounaikai* (121), Lily Franky theatre (203), Kiiteru Land (KB 361). | high | slot `tofu_hall`: both *Silicon Chounaikai* magazines. |
| 15 | Event Plaza イベント広場 | Periodic events (FT). | high | unchanged. |
| 16 | Bagpotamia Temple バグポタミア神殿 | "Very mysterious" (FT). In KB (955 + 112 as "Bogpotamia"): *Wario no Mori* and its event versions (101), *Panel de Pon* event versions (68), BS Monopoly cups (31; the Green Cup "at Bagpotamia Temple" in the 1996-01-30 news), Square Magazine (Tue 17:30, ST), and reruns of SoundLink series (Dragon Quest, Shiren, Marvelous, Spriggan, F-Zero GP, Mario USA, Onigashima). MK: *Satella Q* 1998, *BS Super Mario Collection*. | high | slot `bagpotamia_temple`: *Wario no Mori Futatabi*, *Panel de Pon Event '98*, *Monopoly 2 BS* Red and Yellow Cup. SoundLink reruns are **not** moved: SoundLink stays in its exclusive windows at the Broadcast Station/Stadium. |
| 17 | Celebrity House アイドルの家 | MIO's house (PS); *Asu ni Nareba* (Yuuki Nae) radio, Fri 17:00 (ST); 2 KB rows (Uchida Yuki, Jun 1995). Locked in the idle BIOS (GL). | medium | not used: none of its shows is in the catalogue. Stays locked. |
| 18 | Private House 民家 | Tell's house (PS); *Casino Nichibutsu* (Mon-Sun editions, Oct 1995 - Mar 1997, KB 314). Locked in the idle BIOS (GL). | high (Casino); medium for our title | slot `private_house`: *Casino Bar Mokuyoubi* = Nichibutsu's Thursday casino (first aired 1 Oct 1995), matched by publisher, weekday and date, not by an exact title in KB. |
| 19 | Telephone Booth 電話ブース | Uses Telephone Cards (GL). No programme. | high | not a slot. |
| 20 | Sewerage (shop) | Item shop (traced in the BIOS, Native-economy-research). No programme. | high | not a slot. |

Also in KB: temporary event buildings (BS Fuuraijin no Shukuba, Spriggan Kessenjou, Marvelous team tent,
SimCity building, Utsugi detective office, Kataribe no Koya, Ihatovo theatre, Boardwalk Hotel, ...): those are
Event Plaza buildings of their events, not ids 0-20.

Not found in any source: a programme in the Convenience Center, Sewerage or Telephone Booth, or a Robot Tower
programme after March 1996. No source found for 1997-2000 building use beyond MK.

## How it is wired

- `station/station.yml`: one slot per used building (`building_id`, greeting en/ja within 254 Shift-JIS bytes,
  mugshot). Greetings and mugshots of the new slots are **ours**.
- `station/buildings.yml`: content id -> slot, with the evidence per line. The loader applies it over the
  importer's keyword rule; the catalog files are unchanged. Unknown ids fail `restella validate`.
- Published weeks are never rewritten: the Japan week already published keeps its six buildings; the new
  buildings appear in Japan from the next generated week. World weeks still running are re-derived (revision +1),
  so World shows them at once. Buildings whose titles are Japanese-only (Robot Tower, Tofu Hall, Burger Shop,
  Abacus, Department Store, Private House) are empty in World, like the News Wall.
- Verified with the real BS-X BIOS (`client/cmd/probe`, English DRM-free dump, World, 2026-12-22 11:05 UTC):
  the home *Receive Program* list offers *Wario no Mori - Futatabi* (Bagpotamia Temple), *Dr. Mario* (Police
  Box), *Undake 30 Same Game* (Calculator Building) and *Kikikai-kai* (Girls School). That list shows titles
  only, not the building. With the Transfer Device (SRAM `$0962` = 1, poked on a disposable save) the X-button
  town map names each building and shows its folder message: Tofu Hall and Robot Tower (building id 0) show
  our greetings. Entering each building on foot was not done (no scripted walk reaches them).

## News Wall news stand (workaround)

In World the News Wall had nothing: all its magazines are Japanese-only and filtered out, while the residents
send players there. Until the magazines are translated and included, the News Wall shows a **news stand**
instead of its greeting whenever it has nothing on air (slot field `idle`, rotated every 2 hours; Go
`town.idleMessage`, Python `town.idle_message`). Its lines are **reconstructed, written by reStella View**: they
paraphrase the kinds of content the original News Wall carried (GB) - *Machi Neta Magazine* (residents' talk ->
town rumours), *Kabe Shinbun News* (programme guide and events -> station news, programme guide) and the
*History Timeline* (rumours about the stolen name) - and fill `{on_air}` with up to three titles the other
buildings air now. No line quotes an original magazine. In Japan, when a real issue is on air, the folder
keeps its normal greeting and lists the issue.

Verified in the real BIOS: the Transfer Device map shows the News Wall with "TOWN HISTORY - They say this town
once had a name. Collect every rumour and maybe it will ..." (World, English).

Remove the workaround when translated magazines exist: they will then air in World like any translation,
and the stand only shows in the gaps.

**Magazine repeat cap (World).** The first two English magazines (WaiWai Check / Yuki no WaiWai Kids 3-16) once
filled the News Wall alone, alternating every few minutes all week (504 airings each), so the news stand never
showed. In World a `magazine` may air again in the same building only 8 hours after its last airing (at most three
times a day, the World 8 h repeat), and this limit is never relaxed: when no magazine may air, the building gets the
station filler, which carries no file, so the folder is empty and the news stand text shows. Week 2026-W52 (World,
revision 19): each of the two airs 21 times, with 21 news-stand stretches in between. As more magazines are
translated the cap binds less and the stand shows less, with no code change. Japan is unchanged. Details in
[Scheduler](Scheduler).

### Other buildings empty in World (temporary workaround)

Robot Tower, Tofu Hall, Burger Shop, Abacus Building, Department Store and Private House air only
Japanese-only titles, so in World they are usually empty. They use the same `idle` mechanism: short
**reconstructed lines written by reStella View**, in the voice of each building's original function (see the
table above), shown only while nothing airs there. They are a stopgap until those titles are translated or
English content for these buildings exists; then the lines only fill the gaps. Not yet checked one by one in the
real BIOS (the News Wall path above is the same code).

Protocol: `slots[].idle` is a new optional station field (schema `station.schema.json`); a client that ignores
it keeps showing the greeting. The RetroXR client must port `idleMessage` (same rotation and `{on_air}` rule).

Every idle line first says plainly that this building has no programme now ("Robot Tower: no programme now."),
then `{on_air}` points elsewhere and names the building: "Try Panel de Pon at the Temple." (two titles, each
with its building, when they fit the door box; else one, its title elided with "..."), or "Nothing is on air
anywhere now." Japanese: 「パネルでポンは神殿で放送中！」 / 「いまはどこも放送していません。」. Buildings are named
by the optional slot field `short` (per language, falls back to `name`). `restella validate` checks each idle
line with an elided title at the longest short name and with the "nothing on air" sentence. Verified in the
real BIOS (Transfer Device map, 2026-12-22): Robot Tower shows "Robot Tower: no programme now. Try BS Super
Mario Collection - Dai-3-shuu at the Station." (World) and 「ロボットビル：いまは放送なし。Dokapon Gaiden - Honoo no
Auditionは放送局で放送中！」 (Japan).
Test kit: `probe -poke FRAME:sHEX=VAL` writes the BS-X SRAM (e.g. `1990:s962=1` gives the Transfer Device on a
disposable save), then `X` opens the town map.

## Text margin and box sizes (all generated texts)

The BIOS text boxes have no inner padding, so text used to touch the left border. Every text the town writes is
pre-wrapped for the box that shows it and each line starts with one space (a full-width space for Japanese). Box
sizes measured in the real BIOS (English DRM-free dump, `client/cmd/probe -ruler/-ruler-desc/-ruler-name` with raw
ruler texts, then screenshots):

| Box | Shows | Columns | Lines | Paging |
|---|---|---|---|---|
| Door box on the town map (Enter/Leave), Transfer Device box | a building's greeting / idle line, a shop greeting | 32 (BIOS word-wraps) | 3 | **none**: line 4+ is never shown |
| Person dialogue | resident lines | 32 | 3 a page | A |
| Box beside the mugshot inside a building | a file description ("Now on air: ...") | 25 (BIOS hard-wraps mid-word) | 3 a page | A, but A on the last page answers "Receive program?" |
| Name label inside a building | folder name | 20 | 1 | - |
| Shop item description | souvenir desc | 25 | 1 | - |

The map label (e.g. "Girls School") is the BIOS's own text; the label inside the building is our folder name,
drawn from the left border, so building names are centred in its 20 columns (`bsx.CenterName`).

Go `bsx.MarginBox(text, limit, width, lines)` / `town.applyMargin`, Python `bsx_export.margin_box` /
`town._apply_margin` (same output, `margin_test.go` / `test_margin.py`): building messages 32x3, descriptions 25x3
(kept to one page), resident lines 32 wide with no line limit. Text that still overflows ends at the last whole word
that fits plus an ellipsis, never a broken word. Placeholders are shortened at runtime before that: a long title in a
description is cut word by word with "..." until the description fits (`town.FitDesc` / `fit_desc`), `{on_air}` keeps
as many titles as fit and else shortens the first one (`idleMessage` / `idle_message`). `restella validate` fails when
a greeting, idle line, shop greeting/description or description template does not fit its box with the shortest
placeholder value (`scheduler/restella_scheduler/textbox.py`). The indent counts toward the 254/99-byte limits.
Japanese uses the same cell counts (a glyph = 2 cells); the boxes were measured with the English BIOS, which draws
Japanese text too, but no Japanese BIOS dump was available to re-measure. No kinsoku rule for Japanese punctuation.

Verified after the fix (probe screenshots, English BIOS, World): Girls School greeting in 3 indented lines on the map;
inside Bagpotamia Temple "Now on air: Undake 30 / Same Game Daisakusen - / Mario Version!" and a 60-character test
title shown as "... Edition Volume...!", all indented, no broken word; building name centred.

Earlier check (before the per-box widths): Transfer Device map texts
(Tofu Hall, News Wall, Broadcast Station) and Dr. Hiroshi's line in English and Japanese show a one-character gap
from the border, with no word split across lines.

## Event tent (BS Zelda, 1995)

**What it is.** The red-and-white striped tent with flags on the grassy lot near the start is the *BS Zelda no
Densetsu* event tent, built on the **Event Plaza (building 15)** for that broadcast only. Source: the Satellaview
blog *Satebo* (ameblo.jp/satebo, entries 12715280454, 12712174976, 12716878222), from the author's own 1995 play:

- BS Zelda was set as "an event in the tent on the Event Plaza"; the hero is the player's BS-X avatar, not Link.
- From about 18 Jul 1995 residents talked about "something on the plaza"; from 1 to 4 Aug the tent was built
  **step by step, one stage per day**, before the first episode (Sun 6 Aug, 18:00 JST). An organiser NPC, the
  *Event man* (イベント屋), stood in front of it on broadcast days and talked from inside it otherwise
  (next episode time, hints, "do you have six Triforce pieces?").
- After the 4th week the tent was dismantled and a leftover NPC, Omiki-san, showed score and password. For the
  September and later reruns (Map 1 and Map 2, five runs in all) the tent went up in 2 days, then in 1 day, and
  was drawn in each season's colours.
- The event was unique: no other SoundLink game got a tent or the Event man.
- Prizes: the week-4 score gave a password to mail in; first run: top 50 plus 50 by lottery won a **Memory Pack**.
  After the game, GIGA money by score, and a **secret membership card** (秘密の会員証) for collecting the whole
  Triforce. In the same weeks the Private House read "secret club, opening soon", so the card was probably the key
  to that house. Not checked in the BIOS: the card's item id, and whether the house really opens with it.

**Plaza graphics or a BIOS built-in?** Most likely broadcast Event Plaza data, but this is inferred, not proven
in the BIOS. Reasons: the tent changed from day to day and from season to season, and the BIOS draws the plaza
from a broadcast tilemap and tileset (SatellaWave `EventPlaza`, our `bsx/plaza.go`, see
[Event-Plaza-upstream-plan](Event-Plaza-upstream-plan)). No built-in tent was found: none is in SatellaWave's
building or flag lists, and with no plaza file the lot is the empty square (seen in probe runs). The Event man and
Omiki were probably plaza event *scripts* or folder NPCs; scripts are still research only.

**"This will use all your memory, is that all right?"** is the BIOS warning for a destination-2 download (the
file fills the whole Memory Pack). See Extended-Broadcast. The BIOS shows it by itself; it does not depend on
the building.

**Where the user saw it.** The captioned footage ("By submitting this password players were eligible to receive a
memory pack through a lottery", "I even gave them a secret Membership Card by completing a full Triforce. Can you
do it?") is not our town. It is the intro of the fan **MSU-1 English pack *BS Zelda no Densetsu - Map 1***
(catalogue `tr_bs_zelda_no_densetsu_map_1`). The pack plays a "[BS Zelda Map 1] Transmitting" screen, then a
video with burned-in English captions taken from 1995 recordings. Checked with `client/cmd/smoke` on the real
core: frame 1500 shows "Transmitting", frame 12000 "The Legend of Zelda was released in 1986...", frame 20000
"Please wait and listen to the voiceover broadcast...". The captions are video frames, not text: `strings` and a
relative-encoding search of the `.smc` find nothing. We did not screenshot the exact frames with the tent and the
hall. The hall (red star carpet, beast skeleton, purple-robed figure, torches) is probably the inside of the tent
from that recording, with the BS-X avatar and residents at the bottom. Whether it was a plaza room or part of the
downloaded game is not proven.

**Our reconstruction: the BS Zelda tent plaza (done).**
- Art: the tent from the "Boy" town screen of the fan-made sheet *Story (Recreations)* on The Spriters Resource
  (https://www.spriters-resource.com/snes/bszelda/asset/159496/, retrieved 2026-12-22). **Credit: "Fan-made
  recreation from The Spriters Resource (author not stated)".** The page names no author and no licence (it shows
  only the uploader account); the project owner approved its use. **The licence is unknown: if the author asks, the
  plaza is removed or credited as they wish.** It is kept isolated so it can be dropped in one commit: the plaza
  file `station/plazas/bs_zelda_tent.xml` and its rule in `station/plazas/airings.yml`.
- Built by `tools/plaza/make_bs_zelda_tent.py SHEET.png station/plazas/bs_zelda_tent.xml` (the PNG is never
  committed): crop, mascot and player painted out of the doorway (our edit), grass removed, scaled to the 64 px
  plaza width, quantised to one 4bpp palette (15 colours + transparent), 4x7 metatiles within the custom VRAM limit
  (checked by `restella validate`), door metatiles 25-26 walkable, two-frame brazier flames (mirrored flame, ours).
- Windows: every base-timeline entry of `bs_zelda*`, `bs_bs_zelda*` or `tr_bs_zelda*` in the Game Museum or the
  Broadcast Station (World airs the translation at the same time); adjacent entries merge. **Precedence: an event
  plaza (the Christmas/New Year reStella Fest) always wins**; tent windows are cut around it, so the Christmas Eve
  Zelda marathon in the Event Plaza shows reStella Fest, as before.
- Folder text (done, Go `town.PlazaLine`, launcher `town.plaza_line`, reconstructed lines ours, en/ja in
  `station/plazas/airings.yml`). The Event Plaza folder (building 15) message is, in this order:
  - **organiser line** while a tent window is on air: `message` with `{next}` = start of the next window, written
    in the player's local time (Japan schedule: JST, in Japanese) as `Dec 15 14:40` / `12/15 23:40`;
  - **construction line** (no plaza graphics: the empty lot plus the folder text) from 2 days before a run's first
    airing: "a big tent is going up here! BS Zelda starts {next}" (the original built it over 4, later 2 or 1
    days; one line instead of daily stages is our simplification);
  - **after-run line** for 1 day after a run's last airing, an Omiki-style recap ("keep your score and password
    safe").
  A run = tent windows with gaps of at most 3 days (`plaza.RUN_GAP`); the index gives each window `run_start`,
  `run_end`, `construction`, `after`. Between two episodes of a run and during the last episode (no `next`) the
  standard greeting stays. A line that does not fit the 32x3 door box is dropped (greeting stays), and
  `restella validate` checks all three with the longest time form. Caveat: `run_end` is computed from the
  published weeks, so at the end of the publishing horizon a run may look over until the next week is published.
- Real BIOS for the folder text (`probe -base build/site/api/v1`, CET host): at 2026-12-14T12:35 walking into the
  tent doorway shows "Organiser: welcome to the BS Zelda tent, hero! Next episode: Dec 14 20:10." (19:10 UTC); at
  2026-12-13T20:00 the Transfer Device shows "Event Plaza / Organiser: a big tent is going up here! BS Zelda starts
  Dec 14 13:30." on the empty lot; at 2026-12-28T10:00 "Organiser: thanks, heroes! Keep your score and password
  safe until the next run!". All fit 3 lines.
- Real BIOS (`probe -base build/site/api/v1 -at 2026-12-22T19:05`, RetroXR snes9x core): probe prints
  `plaza bs_zelda_tent (event bs_zelda_tent_20261222T1900, ...) exported`; the tent stands on the lot left of the
  start, the braziers change between frames 12 apart, walking into the doorway and pressing A shows the name box
  "BS Zelda Tent" with the Event Plaza text. At 19:25 (outside the window) `no plaza on air`; on 24 Dec 19:00 the
  reStella Fest plaza is exported instead.
- Not done: per-day construction stages (one line instead), the secret
  membership card (only once its item id and the Private House unlock are found in the BIOS).
