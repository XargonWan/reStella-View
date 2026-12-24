# tools/translate: our own English patches for Japanese-only Satellaview titles

Pipeline for the "to translate (ours)" titles of `station/translation-patches.yml`. Only our work enters the repo:
patch files (BPS), English script files (offsets + English, no Japanese originals), tools and notes. **Never commit a
ROM, a patched ROM or a dump of game data** (`scripts/check_no_roms.py` enforces it in CI).

## Tools

| tool | what it does |
|---|---|
| `bps.py` | BPS reader/writer: `create SRC DST OUT.bps`, `apply SRC PATCH OUT [--lenient]`, `info PATCH`. The writer only stores bytes that differ from the source (SourceRead/TargetRead), so a patch never carries original game data. `apply(..., trace=[])` lists the patch commands (used to see which bytes a third-party patch rewrites). |
| `bs_checksum.py` | Recomputes the BS header checksum (16-bit sum of every byte except the header block `0x?FB0-0x?FDF`, complement at `+0x2C`, sum at `+0x2E`). The BS-X BIOS refuses a Memory Pack program with a wrong sum: **Error 09** "could not be loaded, and was erased". Run it on every patched ROM before making the BPS. |
| `boot_check.py` | Boots a ROM from the Memory Pack in the real BS-X BIOS through `client/cmd/probe` and saves screenshots (and with `PROBEARGS`/`-dump` also WRAM/VRAM). `--make-save` creates the named BS-X save once. Recipe: from the named save, walk into the house, B loads the pack program, A confirms; the program runs from about frame 2700. Check every screenshot by eye (vision): English text, no garbage, game goes past the first screens. |
| `smallfont.py` | Our own proportional 7-pixel capital font (`render(text)`), for labels too narrow for an 8x8 font (e.g. four letters in three cells). Used by `projects/bs_marvelous/build.py`. |
| `boldfont.py`, `tinyfont.py` | Our own bold 8x8 capitals (for games whose font has no Latin letters: drawn over kana tiles) and a 3x5 font for tiny plates. Used by `projects/bs_bs_zelda_no_densetsu_dai_3_wa/build.py`. |
| `gfxlabel.py` | Redraws pre-drawn 2bpp/4bpp menu labels in English with a font taken from the game (`font_from_vram`): label cells are re-rendered over the blank tile (optional outline, label colour auto-detected), identical tiles shared, new tiles go into values only the replaced labels used, map words rewritten. Used by `projects/bs_space_invaders_the_original_game/build.py`. |
| `bgpaint.py` | Repaints a rectangle of a BG map as a pixel image (`read_rect`/`write_rect`, tiles shared, new tiles into caller-given free values) and draws scaled, outlined text (`text_layer`, `stamp`): for logos and big pre-drawn titles (Konae-chan title). |
| `tilemap_locate.py`, `find_assets.py`, `asset_view.py` | For games whose text is pre-drawn graphics: find which VRAM tiles of a screen area are stored raw (4bpp) in the ROM, find their 16-bit maps, and render a ROM asset (tiles + map) to an image to read it. |

Env for `boot_check.py`: `RESTELLA_PROBE` (built `client/cmd/probe`), `RESTELLA_CORE` (the RetroXR/snes9x fork),
`RESTELLA_SYSTEM` (folder with the user's `BS-X.bin`), files go to `$TMPDIR`.

## Per-title projects

`projects/<catalog id>/` holds `NOTES.md` (encoding, font, offsets, status), the English script (`script.en.yml`:
offset, max length, English text; the Japanese original stays in the user's ROM), a `build.py` that reads the user's
ROM by path, writes the patched copy outside the repo, fixes the checksum and writes the BPS into
`station/translation-patches/<id>/` with a `LICENSE-NOTICE.md` ("reStella View translation", repo licence). Then a
`tr_*` manifest (`translation_of`, `patches[]` with `applies_to_sha256` / `result_sha256`) makes World air it.

Status of every title: `docs/wiki/Translation-patches.md`, section "Our translations: progress".
