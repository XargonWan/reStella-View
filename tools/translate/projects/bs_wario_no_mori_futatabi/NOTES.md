# Wario no Mori - Futatabi (`bs_wario_no_mori_futatabi`)

Status: **in progress** (format found, no patch yet). ROM sha256 `aa0335af...`, 1 MiB LoROM.

## Text formats (found with `probe -trace` + VRAM dumps, 2026-12-25)

- **Menus and lesson text**: plain fixed-width Shift-JIS strings at file `0xC390-0xE90C` (ending text `0xC390`,
  lesson menus `0xD0E0`, lesson instructions `0xD8C1-0xE90C`). Control bytes: `00` end, `FE` new line (+0x40),
  `FF` new line (+0x80). Pointer tables at `0xD0B8` (controller type A) and `0xD0CC` (type B), 16-bit, bank 81.
- Renderer `81:D03A` (see `tools/translate/d65.py ROM 0xD03A 0x80`): SJIS code - 0x8140, then a lookup at
  `81:C472` (u16 per code, 0 = not drawable) gives a 16x16 glyph index; it writes `(idx + 0x100) | 0x2000` and
  `| 0x10` (lower half) to the WRAM map at `7F:40D8`. One glyph = one 16x16 cell, so 1 character per 16 px.
- The font already has fullwidth A-Z, a-z, digits and punctuation (table indices 0x40-0xA9), but lines are only
  11-13 cells wide: English needs two letters per cell (as Kid Klown), i.e. new glyph tiles for letter pairs and
  table entries pointing at them.
- **Character dialogue** (computer-opponent and event-corner talk, about 2.2 KB SJIS): `0x14684-0x14FCC`,
  16 fullwidth characters per line padded with `　`. Renderer not traced yet.
- Title/menu graphics (START, SAVE data delete prompt at `0xF328`): to check with `gfxlabel.py`.
- `8A:8000-80C9` is a metasprite drawer, not text.
- ROM is nearly full (largest free run 864 bytes at `0x7B40B`), so new strings must fit the old areas.

## Findings, second session

- Glyphs are **8x16**, not 16x16: renderers write one map word per character (top tile `idx+0x100`, bottom tile
  `+0x10`), so a 12-13 character line is 96-104 px. The font is 2bpp at VRAM `0x5000` (char base `0x4000`, tiles
  `0x100-0x2FF`) and already contains fullwidth A-Z, a-z, digits.
- Eight copies of the renderer (all `SBC #$8140` + `LDA $81C472,X`): `81:C1F0` (5-char names), `81:C23E` (character
  name list `0xC290`), `81:C330` (ending, `FD` = +0xC0 line), `81:D03A` (speech bubble, `FE`/`FF`), `81:D62B`,
  `81:D83A` and `81:DD10` (lesson boxes, `FF` = +0x80 only), and one in bank 9C at file `0xE0596`.
- Lesson box: 13 cells x about 9 rows of 16 px. 76 strings, 4979 bytes, 2369 characters, all referenced from
  pointer tables in bank 81 (`0xCE70`, `0xD0B8`, `0xD6AB`, `0xD8A5`, `0xDD79` ...).
- The 2.2 KB character-dialogue block at `0x14684` is **never read** (traced: title, controls, game select, VS COM
  intro, match, loss, event menu, round attack; static search finds no pointer). Likely left over from another
  broadcast build; candidate free space.
- Compression (`wlz.py`, decoder `80:8E56`, validated: font stream `0x9A652` decodes to 0x2000 bytes identical to
  VRAM `0x5000`; compressed size 0xD34). Modes documented in `wlz.py`.

## Plan

English does not fit as 8x16 glyphs (about 2.2x the Japanese character count, same byte cost per character).
Planned approach, no code changes in the renderers' logic:
1. Redraw the glyph slots as 8x8 letters in the top tile with a blank bottom tile; patch the lesson-box line feed
   (`ADC #$0080` in `81:D89A` and the `81:DD10` routine) to `#$0040`, so lines are 8 px: about 13 x 18 characters per
   box. The last line's bottom tile stays blank.
2. Recompress the font into the 0xD34-byte area (needs a compressor for the modes above).
3. Byte budget: 2 bytes per character; if it does not fit, a one-byte ASCII path in a shared renderer relocated to
   the unused `0x14684` block.

## Next steps (older)

1. Trace the dialogue renderer (boot into a CPU match, `-trace` over the speech window).
2. Build a two-letter-cell font (latin5x9) into the 16x16 glyph area and remap `81:C472`.
3. Translate the strings in place within each string's byte budget, and the pointer tables if needed.
