# Space Invaders - The Original Game (`bs_space_invaders_the_original_game`)

Status: **done** (`tr_bs_space_invaders_the_original_game`, patch `station/translation-patches/bs_space_invaders_restella`).
Text: light (menus only; the game screens are already in English: SCORE, HI-SCORE, PLAY, SCORE ADVANCE TABLE,
INSERT COIN, TAITO CORPORATION, CREDIT).

Build: `build.py ROM FONT_VRAM OUT_ROM --bps OUT.bps` (FONT_VRAM = any `boot_check.py` VRAM dump of the arcade
screen, `PROBEARGS=-dump`; the game's 8x8 font is the 2bpp block at VRAM 0x8000). Output sha256 `3f3f11b1...`.

## Screens and English text

| screen | English |
|---|---|
| title menu | ORIGINAL MODE / VERSUS / OPTIONS |
| game select | SELECT A GAME / UPRIGHT / TABLE B&W / TABLE CELLO / TABLE COLOR / BACK TO MENU |
| versus: match length | SELECT A MATCH / 1 ROUND / BEST OF 3 / BEST OF 5 / BACK TO MENU |
| versus: player panels | LEVEL (EASY / NORMAL / HARD) / STOCK (INFINITE; digits unchanged) |
| options | OPTIONS / PLAYER STOCK / EXTEND / SOUND (STEREO / MONO) / BACK TO MENU |

## Format (raw tiles + 16-bit maps in the ROM; `tools/translate/gfxlabel.py` redraws them)

- Title menu: 4bpp, tile v at `0x227C0 + v*32`, 13x6 map `0x22E80`; value 0x21 is the cursor arrow (rows 2-3, col 9),
  so the second line has 9 cells ("VERSUS").
- Game select / versus match length: 4bpp, tile v at `0x27FE0 + v*32` (map value v = VRAM tile v+4), 32x28 maps
  `0x299C0` (select) and `0x2A2C8` (versus); value 4 is the green panel; `0x2A1C0` holds the cabinet picture map.
  The game rotates the item rows on screen; the ROM rows are edited as stored.
- Options: BG3 **2bpp**, tile v at `0x1D222 + v*16`, 16x2 label records from `0x1DD12`; value records follow at
  `0x1DED2` (the two sound values are 7x2 cells, rows interleaved: `0x1DF92/0x1DFB2` and `0x1DFA0/0x1DFC0`). A record
  whose first cell is empty is not drawn (the title must start at cell 0). The OPTIONS title blinks.
- Versus panels: BG3 2bpp, tile v at `0x11FA0 + v*16`, panel map `0x13500` (16 wide, each row stored twice, one per
  panel), value records 8x2 at `0x13860` (easy, normal, hard, infinite), digits and cursor after them. Glyphs are
  white with a dark outline (colours 1/2); column 4 of label rows is the cursor.
- A block copied to VRAM matches the ROM at both 2bpp and 4bpp strides: confirm the depth with a real run.
- Empty map cells (0) that receive text take the palette/priority bits of the label's first drawn cell; without them
  the BG3 text drew behind the panel.

## Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-23)

All five screens show only English (screenshots checked by eye); every value cycled (level, sound); the game goes on
into the arcade attract mode (PLAY SPACE INVADERS, SCORE ADVANCE TABLE, INSERT COIN). Not reached by script: a
coin-started game under player control (the coin input was not found with the probe's buttons).
