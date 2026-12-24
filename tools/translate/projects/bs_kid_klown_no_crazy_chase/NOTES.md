# Kid Klown no Crazy Chase (`bs_kid_klown_no_crazy_chase`)

Status: **done** (`tr_bs_kid_klown_no_crazy_chase`, patch `station/translation-patches/bs_kid_klown_restella`).
Machine translation by reStella View (AI), unreviewed. Gameplay, HUD, title menu (START/OPTION) were already English;
the Japanese text is the five-page intro story and the ending story.

Build: `build.py ROM OUT_ROM --bps OUT.bps` (ROM sha256 `fa4e1f40...`).

## Format (found with `probe -trace` + VRAM/WRAM dumps)

- The story text is a 32-word-wide BG map of 16x16 cells (2bpp, char base VRAM 0x6000, value v = tiles v, v+1,
  v+16, v+17), palette bits colour the speaker names (Honey 0x0800, Joe 0x0400, Kid 0x0C00, King 0x1000). The whole
  map is decompressed into WRAM 7F0000 and DMA'd one 64-byte row at a time as the text scrolls.
- LZSS (decoder 9F:EDDF, `lz.py`): u16 token count, flag bytes LSB first (1 = literal), copy = u16,
  length `(w & 0xF) + 3`, distance `(w >> 4) + 1`. ROM pointers are LoROM (90:D246 = file 0x85246).
- Scene table entries (pointer, VRAM word address, DMA size): intro font `0x1D617` (size `0x1D61C`), intro text
  `0x1D625`; ending font `0x1D92A`, ending text `0x1D938`. Both scenes load the same font stream `0x82FEB`
  (0x2C00 bytes of kana, no Latin letters). Intro text `0x85246` (80 rows), ending text `0x85727` (64 rows).
- The ROM is full (no 0xFF/0x00 run over 512 bytes), so new streams are packed into the old streams' areas.

## What the patch does

- English lines need two letters per 16x16 cell: our 5x9 font (`tools/translate/latin5x9.py`, ink colour 1 with a
  colour-3 outline like the original glyphs) is drawn into two-letter cells; `layout()` adds a second space before a
  word when that saves a cell. 255 distinct cells for both scenes (the maximum with 0x400 tiles).
- The ending's 150 cells are allocated first and stay below tile 0x2C0, so the ending keeps its original DMA size and
  loads a font stream cut to 0x2C00 bytes; the intro loads all 0x400 tiles (DMA size 0x4000; VRAM 0x8C00-0x9FFF is
  empty during the whole intro, checked in dumps at frames 4000-7900).
- Areas: font area `0x82FEB-0x8427F` = intro font + ending font (267 bytes left); text area `0x85246-0x85B05` =
  intro + ending text (5 bytes left). A longer script must stay within these budgets (build fails otherwise).

## Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-24)

All five intro pages scroll in English with coloured names and no garbage (frames 4000-8800), then the title screen,
START, and stage 1 under control with SCORE/HP. The ending was not reached by script: its text map and font were
decoded from the patched ROM and rendered offline (all English, correct glyphs), not seen in a real run.

Known issues: the katakana subtitle under the title logo is graphics and stays Japanese; some lines show double
spaces (cell saving).
