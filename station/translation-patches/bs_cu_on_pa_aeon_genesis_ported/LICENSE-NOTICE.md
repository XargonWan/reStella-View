# Cu-On-Pa SFC (Aeon Genesis) (Satellaview dump, ported)

- Author(s): Aeon Genesis: Gideon Zhi (project leader, romhacking), Akujin (translator)
- Official page: https://www.romhacking.net/translations/303/
- Credit: English translation by Aeon Genesis (Gideon Zhi, Akujin), v1.00, 2001. The author's own patch (`cuonpa.ips`)
  and readme are kept unchanged in `station/translation-patches/sfc_cu_on_pa_aeon_genesis/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets a headered cartridge dump; reStella View
ported it to the Satellaview dump in our catalog (`bs_cu_on_pa_sfc`, sha256 `d854ade5...`): 532 of its 540 records are
written at offset - 512 as published; 8 are left out because the BS build differs there (seven would cut the lesson
names the BS build already has in English, `TECHNIC 1`..`TECHNIC 3^5`; one, 'UNUSED ' at 0x20240, falls on code of the
BS build and blacked the screen after the mode menu). The BS header is kept and the BS checksum recomputed. Script:
`tools/translate/projects/bs_cu_on_pa_sfc/build.py`. The BPS stores only the changed bytes (34,461 bytes).

Verified in the real BS-X BIOS (probe, Memory Pack boot, 2026-12-23): title, mode menu, the whole Practice > Rule
tutorial (Cube, Life Panel, Color Panel pages) and Lesson 1 under control ('Go ahead, try it out!'), all in English.
Output sha256 `7b211588004e0431a116a572acbf501140764486936a30d8ecf679acc70dfb09`. No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have
the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Cu-On-Pa SFC English (BS, ported).bps` | 39420 | `362e289d590d8c7443a61d772de3ee41a66f77289258fde61fc221a17b06912f` |
