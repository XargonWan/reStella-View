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

## Next steps

1. Trace the dialogue renderer (boot into a CPU match, `-trace` over the speech window).
2. Build a two-letter-cell font (latin5x9) into the 16x16 glyph area and remap `81:C472`.
3. Translate the strings in place within each string's byte budget, and the pointer tables if needed.
