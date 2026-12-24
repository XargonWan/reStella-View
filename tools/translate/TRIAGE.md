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
| 2 | Kid Klown no Crazy Chase | yes (`any`) | 16x16-cell BG map, LZSS-compressed with the kana font | no (font is kana only) | intro + ending story | **done 2026-12-24** (`tr_bs_kid_klown_no_crazy_chase`): our 5x9 font two letters per cell, streams repacked (projects/bs_kid_klown_no_crazy_chase/NOTES.md) |
| 3 | Panel de Pon - Event '98 | yes (`any`) | attract-mode tutorial: Lip's speech box is a VRAM glyph canvas (tile data changes, map fixed); strings not Shift-JIS/EUC, not gojuon or Unicode-relative, not in WRAM either; postcard screen not reached | unknown | tutorial (~6 boxes) + postcard + title subtitle | **hard (2026-12-24, ~25 min)**: not 'game itself English' (the tutorial talks); text likely compressed, needs `-trace` of the box renderer (top PCs 80:BB5C-BBB9 read 0xFE14-0x4DE94) |
| 4 | Kikikai-kai - Nazo no Kuro Manteau | yes (`any`) | 16x16 kana/kanji cells as BG map words (8x8 tiles v,v+1,v+16,v+17, gojuon order from 0xA0, dakuten as a separate cell above); the string is read from WRAM (decompressed at scene start), not raw in ROM | no | story intro (4 pages) + Rocky's dialogue + player select header | **hard (2026-12-24, ~20 min)**: more than 'few lines'; needs the decompressor first (trace the scene start) |
| 5 | Shanghai - Banri no Choujou | yes (`any`) | arcade mode: game-select panel labels (BG graphics, gfxlabel-able), help box with kanji rules text, bottom prompt (ゲーム/モードを選んで下さい) and 1P/2P buttons; the prompt changes with no map change = glyph canvas | yes (title menu) | 4 panels + 4 rule pages + prompts | **hard (2026-12-24, ~15 min)**: kanji canvas text, strings not Shift-JIS; labels alone would leave the rules Japanese |
| 6 | Wario no Mori - Futatabi | yes (`any`) | **plain Shift-JIS strings** (0xC28E-0xE90C lessons/ending, 0xF1DC event/save, 0x14684 ~3 KB character dialogue) in fixed 12-15 character lines; menus and rule headers are BG graphics | fullwidth Ａ-Ｚ in the font (ＹＥＳ, Ａタイプ) | large: ~8 KB of script + ~20 graphic labels | **multi-session (2026-12-24)**: the cheapest text format of this batch but a full-script job; check the line-length rules (padding with 　) before starting |
| 7 | Tamori no Picross (6-13) | yes (`any`) | backup-RAM warning box, ラジオをきく？ はい/いいえ, menus as graphic labels (今日のピクロス, 今週の宿題, 応募方法, あそびかた, やさしいピクロス, ピクロス, 終了) plus the how-to and entry pages behind them | unknown | medium | not started (2026-12-24): warning text not Shift-JIS/EUC/relative; next step a VRAM dump of the warning box |
| 8 | Super Puyo Puyo / Tsuu BS Ban | yes (`any`) | Compile text engine: gojuon byte codes (0x00 あ .. 0x2D ん, voiced kana as their own codes e.g. 0x44 で, 0xA6 、, 0xAC 。, 0xFE xx kanji; `FF 02 pos` = locate, `FF 00` = end; Tsuu: すきなほうを at 0x458D, pointer table 0x45CC); glyphs are copied to VRAM per character (no fixed font map); captions (きゅうけい, れんさ, やった!, 中辛) are graphics | Latin in the font not checked | mode/level menus + opponent cutscene dialogue for every stage + captions | **multi-session (2026-12-24)**: a full dialogue engine, and the font must first be shown to hold (or receive) Latin glyphs |
| 9 | Super Volley II | yes (`any`) | 16x16-cell BG map (map VRAM 0x1000; font sheet holds P, 1, 2 at 0x40/0x82/0x84 next to kana/kanji); the map words are not raw in the ROM (raw/half/relative searched) = generated or compressed | yes (P, digits; A-Z not checked) | main menu 11 labels, team select header, option/key/team-edit screens | **hard (2026-12-24, ~15 min)**: needs the map source (trace the menu build) and the labels do not fit 1 letter per 16 px cell: same two-letter-cell trick as Kid Klown would be needed |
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

Second pass (2026-12-24, after Kid Klown): every title ranked 3-9 above turned out to keep its text compressed, in
a glyph canvas or in a full dialogue engine; the ranking's 'few lines' guesses came from the first screens only.
Wario no Mori (plain Shift-JIS) is the most direct one to script next, as its own multi-session project.
