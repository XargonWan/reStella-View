# Space Invaders - The Original Game (`bs_space_invaders_the_original_game`)

Status: **in progress (analysis done for the title menu)**. Text: light (menus only; the game screens are already
in English: SCORE, HI-SCORE, PLAY, SCORE ADVANCE TABLE, TAITO CORPORATION, CREDIT).

## Japanese screens (seen in the real BIOS run, 2026-12-23)

| screen | lines | English (planned) |
|---|---|---|
| title menu | 3 | ORIGINAL MODE / VERSUS MODE / OPTIONS |
| game select | header, 4 cabinets, back | SELECT A GAME / UPRIGHT / TABLE B&W / TABLE CELLOPHANE / TABLE COLOR / BACK TO MENU |
| versus: match length | header, 3, back | SELECT A GAME / 1 ROUND / BEST OF 3 / BEST OF 5 / BACK TO MENU |
| versus: per player | 2 labels + values | LEVEL / NORMAL (other values to check) / STOCK / INFINITE |
| options | title, 3 rows + values, back | OPTIONS / PLAYER STOCK / EXTEND 1500PTS / SOUND STEREO (MONO) / BACK TO MENU |

## Format

Menus are pre-drawn 4bpp graphics, not strings: each label set is raw tiles followed by a 16-bit map
(index 0 = transparent, tile `m` at `tile1 + (m-1)*32`, flip bits used to reuse tiles).

- Title menu: tiles `0x227E0-0x22E80` (53 tiles), map `0x22E80` 13x6 (3 lines of 16 px), palette after it at
  `0x22F1C`. VRAM: map `0x0800`, chars `0x4000`, loaded at tile `0x10`. Checked by rendering it (`asset_view.py
  ROM 0x22E80 13 6`).
- Game select: BG map at VRAM `0x2000` (window frame tiles `0x2805-0x2808` + label tiles); options: VRAM map `0xB000`
  (labels share tiles between rows, e.g. the blank `0x2400` and parts of katakana), ROM map list near `0x1DD12`
  with tiles from `0x1D242` (map is a list of sub-maps, layout not decoded yet).
- The game has an 8x8 Latin font in VRAM (digits, A-Z, punctuation) used by the arcade screens: reuse it to draw the
  English labels (uppercase, arcade style) into the label tiles, then rewrite the maps.

## Next

Decode the sub-map list of the options/select assets, write `build.py` (draw English with the game's 8x8 font into
the tile budget of each asset, rewrite maps), checksum, BPS, boot-check every screen.
