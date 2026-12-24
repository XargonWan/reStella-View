# Konae-chan no Dokidoki Penguin Kazoku (`bs_konae_chan_no_dokidoki_penguin_kazoku`)

Status: **partial, not aired** (no `tr_*` yet: World must not air a half-Japanese title).
Build: `build.py ROM OUT_ROM [--bps OUT.bps] [--preview LOGO.png]` (source sha256 `c0b0e30d...`).

## Done (real English BS-X BIOS, `boot_check.py`, 2026-12-24)

| screen | English | how |
|---|---|---|
| title logo | KONAE-CHAN'S THRILLING / PENGUIN FAMILY ("KONAE" kept) | BG 4bpp, tiles `0x24400 + v*32`, map `0x29000` (32x32), logo = palette 3, values 0x100-0x1A9 (+ blank 0x1AA-0x1FF), map rows 2-8; redrawn with `tools/translate/bgpaint.py` and our `boldfont` (1x2 and 2x2 scaled, outline + shadow) |
| pause / stage tally | PTS (x4), TIME LEFT | sprites, 16-row glyph pairs in the sprite sheet (two ROM copies `0x16800`, `0x1A800`; bottom row at +0x200); only the bottom 8 rows of the "ten" pair are shown |
| stage results panel | PTS after every score | BG tiles 0x16C/0x17C (two 8x8 cells side by side), two ROM copies (`0x2CE00`/`0x2D000` and by content) |

Already English in the ROM: PUSH START, STAGE, PAUSE, STAGE Time, START, TIME UP, SCORE, HI SCORE.

## Missing (why it is not aired)

- **"Today's results" panel** after the game (きょうのせいせき, たすけたペンギン, あけたたからばこ, おわったステージ,
  とくてん, units わ/こ/めん/てん) and its **Continue / Quit** bar (つづける・やめる). Glyphs are a 16-row kana font
  in VRAM 0x0000 (ROM `0x2EAA0` = tile 0); `shapematch` on the screenshot gives the tiles (e.g. row 1 =
  0x21 0x22 0x23 0x24 0x25 0x20 0x21 ...), but no VRAM/WRAM map and no ROM byte/word string with that sequence
  exists, and the panel slides in by scroll without any map write: the text is most likely sprites built from a
  table we have not located (probe has no OAM dump; the WRAM OAM buffer was not identified). Next step: an OAM dump
  in `client/cmd/probe` (or a CPU trace) to find the sprite lists. The Continue/Quit bar is a BG map at VRAM 0xEE00
  (tiles 0x04C-0x07F word images, can be redrawn with `gfxlabel` once the pool is listed).
- **Postcard/password screen** (VRAM 0x4000 block, ROM `0x2A080`: St.GIGA address in Shibuya, 住所氏名年齢職業電話番号,
  パスワード, 感想, 面数点): not reached by script yet (shown after Quit with a score).
