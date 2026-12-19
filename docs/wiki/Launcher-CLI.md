# Launcher CLI (`restella-launcher`)

Python >= 3.11, stdlib only, single file `restella-launcher.pyz` from the releases (or `uv run restella-launcher` from a checkout). GUI (Tk) when started without arguments; every other command is headless and takes `--json`.

```sh
restella-launcher config --rom-dir ~/roms/satellaview --system-dir ~/.config/retroarch/system --core ~/.config/retroarch/cores/snes9x_libretro.so
restella-launcher update              # fetch schedule + catalog (cached for offline use)
restella-launcher schedule            # ON AIR / next, with Ready / Missing ROM / Missing BIOS
restella-launcher watch [--launch]    # live screen with countdown
restella-launcher status next         # exactly what is missing: title, region, revision, SHA-256/SHA-1/CRC32
restella-launcher prepare now --json  # resolve everything, start nothing (for other frontends)
restella-launcher launch now [--dry-run]
restella-launcher town [--launch] [--lang ja] [--xml repo.xml] [--out DIR]   # BS-X broadcast, see SatellaWave
```
`entry` for `prepare`/`launch`/`status` is `now`, `next`, an entry id or a content id; `--slot <building>` selects a building.

## `prepare --json`
```json
{"entry_id":"20261224T1800-...","content_id":"bs_...","title":"...","start":"2026-12-24T18:00:00Z","end":"2026-12-24T18:30:00Z",
 "starts_in":-600,"ends_in":1200,"status":"ready","missing":[],"core_id":"snes9x","core_path":"...",
 "content_path":"/home/u/.cache/restella-view/content/<sha256>/<name>.sfc","system_dir":"...","bios":"BS-X.bin",
 "load_mode":"bsx_rom","region":"NTSC-J","offline":false}
```
Exit codes: `0` ok, `2` usage/config, `3` content not ready (the JSON lists what is missing), `4` data unavailable, `5` nothing on air.
`town --json` returns `content_path` (the BIOS copy to load as content), `sat_dir` (where the `BSX*.bin` files are) and the folder listing.

## Environment
`RESTELLA_BASE_URL`, `RESTELLA_ROM_DIRS`, `RESTELLA_SYSTEM_DIR`, `RESTELLA_CORE`, `RESTELLA_CONFIG_DIR`, `RESTELLA_CACHE_DIR`, `RESTELLA_FRONTEND` (frontend command, e.g. `flatpak run net.retrodeck.retrodeck`).

## Integrations
* **RetroXR**: call `prepare --json`, load `content_path` with the in-process Libretro frontend and the `snes9x` core; `system_dir` must contain `BS-X.bin`. A direct C API (`libreStella/`) is planned, only the header draft exists.
* **RetroDECK**: run the launcher on the host with `--system-dir` / `--rom-dir` pointing at RetroDECK's folders. RetroDECK's CLI for loading a core plus content was **not verified**; use `prepare` and let RetroDECK start the content.
* Scanning is local only (recursive, ZIP aware, name independent, SQLite cache, incremental). Original ROMs are never modified.
