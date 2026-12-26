# Wario no Mori - Futatabi (`bs_wario_no_mori_futatabi`)

Status: **done except the HUD coin label** (`tr_bs_wario_no_mori_futatabi`, patch
`station/translation-patches/bs_wario_restella`, completeness `partial`). Machine translation by reStella View (AI),
unreviewed, made from the Japanese only. ROM sha256 `aa0335af...`, 1 MiB LoROM.

Build: `build.py ROM OUT_ROM --bps OUT.bps`. Script: `script.json`. Compression: `wlz.py`. Disassembler:
`tools/translate/d65.py ROM OFFSET LEN [m] [x]`.

## Text systems

1. **Bank-81 renderers** (8x16 cells, one map word per character, top tile `slot+0x100`, bottom `| 0x10`), all doing
   `SJIS - 0x8140 -> LDA $81C472,X`:
   `81:C23E` opponent names (`0xC290`, 8 x 10 chars, stride 20), `81:C330` ending (`0xC390`, `FD` line feed),
   `81:D03A` speech bubble (`0xD0B8`/`0xD0CC` tables, `FE` +1 row, `FF` +2 rows), `81:D62B` lesson header
   (`0xD6AB`/`0xD6B9`), `81:D83A` lesson explanation (`0xD8A5`/`0xD8B3`, `FF`), `81:DD10` practice steps (two-level
   table `0xDD79`/`0xDD87` -> `0xDD95-0xDE12`, `FF`). Strings end with `00`.
   `81:C1F0` and `9C:8578` draw the password buffer `$1DA6` and are left two-byte.
2. **BIOS-font messages** `81:F0C4`: maps the BS-X BIOS ROM in (`$0E5000`, `$085000`) and draws its 16x12 kanji
   font (range table `81:F052`, glyphs at BIOS banks 89-8D) as 16x16 cells, 12 per row, rows positional (24 bytes),
   24 px apart. Messages via `0xF1D6` (`$06A5` index; `0xF1DC` when `$06A7` != 0, never set in this build): event
   rules `0xF269`, save-delete prompt `0xF328`, empty `0xF3A1`, "corner in preparation" `0xF1E2`. Not reached in our
   runs (trace filtered on the table, which was checked to work on `81:D0B8`).
3. The 2.2 KB character dialogue at `0x14684` is never read (traced through every screen we reach; no pointer).
   Left untouched.
`8A:8000-80C9` is a metasprite drawer, not text.

## Fonts

Two compressed copies of the 8x16 font, one per screen type, both decoded by `80:8E56` (`wlz.py`, validated byte for
byte against VRAM):
- `0x9A652` (0xD34 bytes) -> 2bpp, VRAM `0x5000` (speech-bubble / menu screens);
- `0x9959F` (0xFA6 bytes) -> 4bpp, VRAM `0xA000`, char base `0x8000` (lesson screen; also the button-letter glyphs
  A/B/Y at slots `0x200-0x202`, the large digits and cursor at `0x203+`).
Glyph colours: background 1, ink 3. Find stream starts with `probe -trace` (first read of `80:8F..-80:91..` after a
gap) and decode them with `wlz.decompress`; bad starts can loop, hence its step limit.

## What the patch does

- All six bank-81 renderers read one byte per character: the load/convert window becomes
  `LDA; AND #$00FF; CMP #$0020; BEQ skip` (space = no write), the table operand points to a new 128-entry table
  `T1` (ASCII -> glyph slot; `01-03` = button letters), the source index steps by one.
- Glyph slots for A-Z, a-z, 0-9 and punctuation keep the slots of the fullwidth glyphs (so the password renderers
  still work); `: ( ) ; %` reuse kana slots. Each gets our 8x8 letter (latin5x9, descenders folded into row 7) in the
  top tile and an empty bottom tile, in both streams; every other glyph slot is blanked (no original glyphs kept
  except the large digits and cursor).
- Line feeds: lesson explanation and practice steps `+0x80 -> +0x40` (8-px lines, 13 x 16 characters per box);
  ending `+0xC0 -> +0x80`. Bubbles use `FE` (8 px) between lines; headers keep `FF`.
- Strings are packed into the freed string areas of bank 81 (726 bytes left), pointer tables rewritten.
- BIOS-font messages rewritten as fullwidth Latin, 12 cells per row, relocated, table `0xF1D6` updated.

## Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-26)

Title, controls, game select, lesson menu bubble, all seven lessons (explanation + numbered menu + first practice
step), VS COM bubble and a match to the result plates, event menu and Round Attack: English, no garbage, no overlap.
Not reached: ending (round 100), opponent names, BIOS-font messages (checked in the patched ROM only); controller
type B (greyed out on the controls screen).

Key paths for `boot_check.py --keys` (frames, from the named save): `3000:START/6,3600:START/6,5100:START/6` reaches
game select (cursor on VS COM); then `5400:DOWN/6,5460:LEFT/6,5520:A/6` = lessons, `5900:A/6` = A-button lesson
(explanation at about 6250, numbered menu at 6400, `A` again = practice step 1); `5400:A/6` = VS COM.

## Graphic labels (done 2026-12-26)

All in `build.py` tables, verified in the real BIOS:
- `LABEL_STREAMS`: compressed 2bpp label tiles redrawn in place (game select `0x96CE2`, difficulty `0x976A5`, option
  sound row `0x97DAD`, lesson buttons `0x97A41`, event buttons `0xE3027` relaid out + map cells `EVENT_BUTTON_CELLS`).
- `TITLE_MAPS`: the 16x16 katakana title font `0x98D4C` becomes our outlined capitals; the eight title banners
  (game/level/course/round select, target/player times, event game select, sound test) are rewritten in their maps.
- `BITMAP_EDITS`: option-screen controller panels (sprite sheet `0xC1CB9`, edited as a 128-px bitmap).
- `REGION_TEXT`: rules pages (tiles `0xE468C`, map `0xE434E`): text rendered into the page, tiles reallocated.
- `RAW_LABELS`: win/lose plates, uncompressed sprite tiles at `0x33400`.
- Streams that grow are moved to the unused dialogue block `0x14684` (`place_streams`, loaders `LDA #bank; STA $F6;
  LDX #addr` repointed). Find a screen's streams with `probe -oam -dump` + `tools/translate/bglayers.py`.
- Left Japanese on purpose: the HUD コイン label (inside the 12 KB in-game graphics stream `0x88CB8`, see TILE_TEXT).

## Graphic labels still Japanese (old list)

Game select tiles (イベント, レッスン, オプション), lesson buttons (Aボタン ... ダイヤモンド, 連鎖, その他),
difficulty (やさしい/ふつう/むずかしい), controls screen (操作説明, Aタイプ/Bタイプ, ゲームスタート, pad labels),
rules page (モンスターの消し方), lesson footer (スタートボタンでメニューがめんへもどります), 負け!/勝ち!, event
menu (イベントゲームセレクト, ラウンド/タイム/コインアタック), HUD (コイン). Find each with VRAM dumps +
`find_assets.py`; most are probably inside compressed streams, so `wlz.compress` will be needed again.
