# Translation triage: remaining Japanese-only games (2026-12-24)

Scope: every game still on the `untranslated` list of `station/translation-patches.yml`, minus digital magazines,
SoundLink titles, data packs (`(BSROM)`, Ryouma de Yuku data pack) and the known blocked ones (BS Marvelous,
Super Famicom Wars BS, Chrono Trigger Character Zukan, SD Gundam G-Next, Super Ninja-kun, Mario Paint BS,
Special Tee Shot, Casino Bar Mokuyoubi, Fire Emblem, Zelda Ancient Stone Tablets).

Method: each title booted from the Memory Pack in the real English BS-X BIOS (`boot_check.py`, 7,500 frames,
START/A presses, 8 screenshots), screens read by eye; for the most promising ones a VRAM dump (`-dump`) and a CPU
trace (`-trace`, fork build) of the frames that draw the text. Scores: **text** = where the text lives and how
cheaply it is found, **Latin** = does the font already have Latin letters, **volume** = how much there is.
This is a first pass from a few screens, not a play-through: a title may hide more text further in.

## A. Already English: catalog `languages: [en]`, no patch (done)

Checked with a 24,000-frame run each (title, menus, play, pause, game over / continue screens):

| title | screens seen |
|---|---|
| Dr. Mario | title, 1PLAYER GAME settings, play, PAUSE, GAME OVER, START |
| F-Zero | title, SELECT league/class, READY, GIVE UP? YES/NO, YOU LOST, RANKED OUT, TRY AGAIN/END GAME |
| BS F-Zero Grand Prix 2 - Practice | same screens as F-Zero |
| Super E.D.F. | title START/CONFIG, levels 1, 2, 4, 5 |
| Super Bomber Man 2 | title NORMAL/BATTLE/PASSWORD, 1-1 START!, PAUSE!, CONTINUE? YES/NO |
| Darius Force | PLAYER SELECT (ship specs), CONTINUE?, option screen, intro "SINCE EARLY MAN ..." |

Looked English but not confirmed (the run never left the attract loop / mode menu), left unchanged: Arkanoid - Doh
It Again, Super Formation Soccer. Kirby no Omochabako - Hoshi Kuzushi is English in play but its title card is
Japanese, so unchanged.

## B. Ranking of what is left (easiest first)

| # | title | in World now? | text | Latin | volume | finding |
|---|---|---|---|---|---|---|
| 1 | Sonic Blast Man | yes (`any`) | intro line is a tile canvas (map 0xA000 row 24 = sequential tiles 0xAC, 0x01...); trace 3200-3600 shows no string read, only a bulk read 0x81C3C-0x8F7A4 (PC 01:81B9) = likely compressed pre-rendered graphics | yes | ~10 lines (intro + stage captions) | menus English; first attempt (2026-12-24, ~20 min) stopped at the decompressor: needs a decompress/recompress pass before any text edit |
| 2 | Kid Klown no Crazy Chase | yes (`any`) | BG lines under the intro picture | yes | intro story only | gameplay/HUD English |
| 3 | Panel de Pon - Event '98 | yes (`any`) | BG | yes | St.GIGA postcard/password screen | game itself English |
| 4 | Kikikai-kai - Nazo no Kuro Manteau | yes (`any`) | title logo + player select line | yes | few lines | |
| 5 | Shanghai - Banri no Choujou | yes (`any`) | katakana option menus | yes (title menu English) | ~3 menus | |
| 6 | Wario no Mori - Futatabi | yes (`any`) | menus + rule pages | partly (VS COM, EXIT) | medium | |
| 7 | Tamori no Picross (6-13) | yes (`any`) | menus, backup warning | unknown | small-medium | |
| 8 | Super Puyo Puyo / Tsuu BS Ban | yes (`any`) | menus + in-game captions (graphics) | yes | medium | captions are pre-drawn graphics |
| 9 | Super Volley II | yes (`any`) | menu text kanji/katakana | yes | medium | |
| 10 | Super Fire Pro Wrestling | **no** | mode menu + match card: pre-rendered 16px glyph tiles; the trace shows the menu screen decompressed from 0x88000-0x90000 (compressed graphics) | yes (PASSWORD, OPTION, SINGLE/TAG already English) | medium + wrestler names | needs the decompressor + a recompressor: multi-session |
| 11 | Chrono Trigger - Jet Bike Special | yes (`any`) | tutorial pages rendered into a VRAM canvas (map at 0x5000 is sequential tiles 0x12F...); katakana strings not found raw (SJIS/EUC/relative gojuon, step 1/2) | yes (JET BIKE SPECIAL) | ~6 pages | text compressed or in a CT-style encoding: needs `-trace` of the page draw; multi-session |
| 12 | New 3D Golf Simulation - Waialae no Kiseki | **no** | hiragana menus (small font) | yes | many menus | |
| 13 | BS Nichibutsu Mahjong - Mahjong Taikai | **no** | intro page + player cards | no | medium | |
| 14 | Super Mahjong Taikai, Zootto Mahjong (Event, Preview) | **no** | kana name entry, dialogs, yaku | no | medium-heavy | |
| 15 | Heisei Gunjin Shougi, Super Tsumeshougi 1000, Table Game Daisyugo | **no** | kanji pieces, vertical text | no | heavy | |
| 16 | Super Nazo Puyo Tsuu, Dragon Slayer, The Firemen, Daibakushou Jinsei Gekijou, Gambler Jiko Chuushinha 2, Monopoly 2 BS, Nintama Rantarou 2, Let's Pachinko 1-4, MARIA Part 1 | **no** | dialog engines | mostly no | heavy | full-script projects |
| - | Logos Panic Goaisatsu | no | kana word puzzle | - | - | untranslatable by design (puzzle is Japanese kana) |

Not bootable as a program here (Error 09 or stays in town with the default recipe): Kirby no Omochabako Baseball,
Guruguru Ball, Pinball; Yuuki Nae no GE-MU no Tsubo; Gal Kan Bazooka Dai-5-kan. Cock-A-Doodle-Do and Jewel of Live
are RPG Tsukuuru Super Dante data (the boot shows Super Dante's "this backup data is not for this game" warning):
need the Super Dante cartridge, blocked like the other data packs. Pico Pico Pirates: not reached.

Note: every title ranked 1-11 already airs in World as language-independent, so a translation there is polish;
the titles that would newly enter World (Fire Pro, Waialae, the mahjong/shogi group, the dialog games) are all
medium or heavy.

Pattern seen in this pass: of the titles probed with a VRAM dump (Jet Bike, Fire Pro, Sonic Blast Man) none keeps
its Japanese text as BG map codes over a font; all three draw rendered glyphs into a tile canvas from compressed
data. Before starting the next one (Kid Klown, then Panel de Pon, Kikikai-kai, Shanghai; Sonic Blast Man moves
after them), dump VRAM first and drop it to the multi-session group at once if the map is a sequential canvas.

Every translation we make from here on is documented as ours and machine-made: `tr_*` manifest / patch entry /
NOTES / LICENSE-NOTICE say "machine translation by reStella View (AI), unreviewed" and carry `origin: restella`
once the schema has it (docs/wiki/Translation-provenance.md).
