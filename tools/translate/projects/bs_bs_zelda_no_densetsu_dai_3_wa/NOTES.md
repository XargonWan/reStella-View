# BS Zelda no Densetsu - Dai-3-wa (catalog `bs_bs_zelda_no_densetsu_dai_3_wa`)

Status: **done** (our own translation from the Japanese; no fan English consulted). Output sha256 `0404477f...`,
BPS `station/translation-patches/bs_zelda_dai_3_wa_restella` (5.2 KB). The SoundLink narration was broadcast audio,
not ROM data: not covered.

## Text format (found with VRAM dumps from `boot_check.py` + `PROBEARGS=-dump`)

- Dialogue font: BG3 2bpp, VRAM `$7000` (byte 0xE000), uploaded raw from ROM `0x70000` (tile t at `0x70000 + 16*t`),
  ink colour 1. Contents: digits 0-9 at tiles 0x04-0x0D, hiragana 0x40-0x9F, katakana 0xA0-0xFF, space 0x20 (no
  Latin letters). Our bold capitals (`tools/translate/boldfont.py`) replace kana tiles 0x71-0x91 (`A-Z ! ? ' , . : -`).
- Messages: one 16-bit word per screen cell (= tile number). 0x800-byte pages (`0x67400`, `0x6D000`, `0x6D800`, ...
  `0x6F800`), six 0x140-byte records per page, two messages per record (A at +0, B at +0x20); a message is 5 rows x 16
  cells, row r at +0x40*r; the box shows rows 0-2 above the speaker (rows 3-4 are never used: they would cover the
  old man). Padding cell 0x0000. 56 messages; `build.py` refuses to build if the script and the ROM's list differ.
- Graphic labels (4bpp BG, ROM tile t at `0x72000 + 32*t`): inventory "トライフォース" (tiles 0x3A7, 0x3A8, 0x3B8,
  0x3A9-0x3AB, 0x3BB), "Bボタンで / 使うアイテム" (0x3B0-0x3B4 / 0x3B5-0x3BA), HUD plate "ゼルダTIME" (0x399-0x39E,
  only ゼルダ redrawn with `tinyfont.py`). Tile 0x3B8 is shared by both inventory labels: the B-button row's cell
  (row 11, column 10) is pointed to the blank 0x3B9 in all three copies of the inventory map (`0x62800`, `0x9E000`,
  `0x9F000`).

## Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-23)

Pack boots; the first cave shows "GOING ALONE IS / DANGEROUS. / TAKE THIS."; START inventory shows TRIFORCE, B BUTTON /
ITEM, ZELDA TIME; HUD ZELDA TIME; Link walks out of the cave onto the overworld (playable). Not every message was seen
on screen: they share one format with the checked one and the build checks the 16-cell row limit.

Not translated: a 0x5B7xx kana list (looks like a glyph index, not shown text) and nothing else found by a scan of
the whole ROM for runs of kana words.
