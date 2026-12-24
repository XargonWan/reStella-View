# Konae-chan no Dokidoki Penguin Kazoku (`bs_konae_chan_no_dokidoki_penguin_kazoku`)

Build: `build.py ROM OUT_ROM [--bps OUT.bps] [--preview LOGO.png]` (source sha256 `c0b0e30d...`).

## Done (real English BS-X BIOS, `boot_check.py`, 2026-12-24)

| screen | English | how |
|---|---|---|
| title logo | KONAE-CHAN'S THRILLING / PENGUIN FAMILY ("KONAE" kept) | BG 4bpp, tiles `0x24400 + v*32`, map `0x29000` (32x32), logo = palette 3, values 0x100-0x1A9 (+ blank 0x1AA-0x1FF), map rows 2-8; redrawn with `tools/translate/bgpaint.py` and our `boldfont` (1x2 and 2x2 scaled, outline + shadow) |
| pause / stage tally | PTS (x4), TIME LEFT | sprites, 16-row glyph pairs in the sprite sheet (two ROM copies `0x16800`, `0x1A800`; bottom row at +0x200); only the bottom 8 rows of the "ten" pair are shown |
| stage results panel | PTS after every score | BG tiles 0x16C/0x17C (two 8x8 cells side by side), two ROM copies (`0x2CE00`/`0x2D000` and by content) |
| "today's results" panel | TODAY'S RESULTS, PENGUINS SAVED, CHESTS OPENED, STAGES CLEARED, SCORE (units dropped) | sprites (found with `probe -oam` + `-trace`): 16x16 glyphs in OBJ VRAM 0x0000 from ROM `0x2EAA0` (tile t at +t*32, 32 slots in tiles 0x00-0x7F, only this panel), layout = sprite list at `0xA724` (count byte, then 6-byte records x, y signed from the centre 128,48, tile lo/hi, attr, size); digit records (attr 0x24) kept, label records rewritten from our rendered rows |
| Continue / Quit bar | CONTINUE · QUIT | BG 4bpp, tiles ROM `0x2A080` + v*32 (VRAM 0x4000), map rows `0x1EA00`/`0x1EA40`; "ru" was shared, so QUIT uses the 4 "yame" cells and the two "ru" cells become blank bar cells; the selection highlight still works |
| St.GIGA postcard (after Quit) | JINGUMAE SHIBUYA / 2-4-12 / ST.GIGA / NAE YUKI'S "ASHITA NI NAREBA" DESK; ADDRESS, NAME, AGE, JOB, PHONE; STAGE-SCORE; PASSWORD | BG map `0x1EC00`, rectangles repainted with `bgpaint`; values 0x200-0x25F are NOT from `0x2A080`: the game uploads ROM `0x31C40` over them (tile v at `0x2DC40` + v*32), so the score-box labels are drawn there |

Already English in the ROM: PUSH START, STAGE, PAUSE, STAGE Time, START, TIME UP, SCORE, HI SCORE.

Status: **done** (`tr_bs_konae_chan_no_dokidoki_penguin_kazoku`, patch `station/translation-patches/bs_konae_chan_restella`).
Real English BS-X BIOS (`boot_check.py`, 2026-12-24): title, gameplay, pause tally, GAME OVER, today's results panel,
Continue/Quit (both highlighted), postcard, back to town: all English, no garbage.
