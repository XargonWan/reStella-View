# Cu-On-Pa SFC (catalog `bs_cu_on_pa_sfc`)

Status: **done** (port of Aeon Genesis' v1.00 cartridge patch, credited; not our translation). Output sha256
`7b211588...`, BPS `station/translation-patches/bs_cu_on_pa_aeon_genesis_ported` (39 KB).

## How the cartridge patch maps onto the BS build

- The IPS targets a copier-headered dump: every record at offset - 512. 532 of 540 records are graphics (pre-drawn
  2bpp text tiles in banks 0x05-0x07) and land on the same tile blocks of the BS dump: no re-basing needed.
- Left out (`SKIP` in `build.py`): the seven records 0x1CED-0x1D67 (the BS build already has the English lesson names
  `TECHNIC 1`..`TECHNIC 3^5` there, the cartridge records would cut them) and 'UNUSED ' at 0x20240 (code in the BS
  build). The earlier failed run (black screen after the mode menu) applied all 540.
- The BS header block 0x7FB0-0x7FDF is untouched by the records; the checksum is recomputed.

## Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-23)

Title, mode menu, Practice > Rule tutorial (all pages: Cube, Life Panel, Color Panel), Lesson 1 under control with
'Go ahead, try it out!': English, no garbage, side by side with the Japanese dump on the same key recipe. Normal/Puzzle
mode results screens were not reached (they share the same graphics banks).
