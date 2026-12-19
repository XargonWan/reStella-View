# restella-launcher

Small cross-platform (Python >= 3.11, stdlib only, Linux/Windows/macOS paths handled; **only Linux exercised so far**) launcher:
downloads the schedule, shows what is on air, matches your local files **by hash**, and starts a Libretro frontend.
It is also a CLI building block: frontends such as RetroXR or RetroDECK can call it and run the content themselves.

```sh
restella-launcher config --rom-dir ~/roms/satellaview --system-dir ~/.config/retroarch/system \
                         --core ~/.config/retroarch/cores/snes9x_libretro.so
restella-launcher update            # fetch schedule + catalog (cached for offline use)
restella-launcher schedule          # ON AIR / next shows, with Ready / Missing ROM / Missing BIOS
restella-launcher watch             # live screen with countdown   (--launch = start ready shows automatically)
restella-launcher status next       # what exactly is missing (title, region, revision, SHA-256/SHA-1/CRC32)
restella-launcher town --launch     # export the BS-X broadcast (SatellaWave format) and enter the BS-X town
restella-launcher town --xml repo.xml --lang ja   # also write a SatellaWave repository XML
restella-launcher launch now        # start RetroArch with the core and the content (--dry-run prints the command)
```

Run from the repository with `uv run restella-launcher ...`.

## Integrating from RetroXR / RetroDECK / scripts

Every command takes `--json`. `prepare` resolves everything and **starts nothing**, so the host keeps using its own Libretro frontend:

```sh
restella-launcher prepare now --json --system-dir /path/to/system --core /path/to/snes9x_libretro.so
```
```json
{"entry_id":"20261224T1800-...","content_id":"bs_...","title":"...","start":"2026-12-24T18:00:00Z","end":"2026-12-24T18:30:00Z",
 "starts_in":-600,"ends_in":1200,"status":"ready","missing":[],
 "core_id":"snes9x","core_path":"...","content_path":"/home/u/.cache/restella-view/content/<sha256>/<name>.sfc",
 "system_dir":"...","bios":"BS-X.bin","load_mode":"bsx_rom","region":"NTSC-J","offline":false}
```

Exit codes: `0` ok, `2` usage/config, `3` content not ready (the JSON lists what is missing), `4` data unavailable, `5` nothing on air.
`entry` can be `now`, `next`, an entry id or a content id. Hosts can pre-set everything through environment variables
(`RESTELLA_BASE_URL`, `RESTELLA_ROM_DIRS`, `RESTELLA_SYSTEM_DIR`, `RESTELLA_CORE`, `RESTELLA_CONFIG_DIR`, `RESTELLA_CACHE_DIR`)
instead of the config file.

* **RetroXR**: call `prepare --json`, then load `content_path` with the in-process Libretro frontend and the `snes9x` core; `system_dir` must contain `BS-X.bin`.
  Later this is replaced by libreStella linked directly (see `libreStella/`).
* **RetroDECK** (Flatpak): run the launcher on the host with `--system-dir` pointing at RetroDECK's BIOS folder and
  `--rom-dir` at the ROM folder, or set `config --frontend "flatpak run net.retrodeck.retrodeck"`.
  *Not tested*; RetroDECK's CLI arguments for loading a core + content were not verified, so use `prepare` and let
  RetroDECK start the content until that is checked.

## Behaviour and safety

* Scanning is local only (recursive, ZIP aware, name independent, copier headers stripped before hashing, SQLite cache,
  incremental). Nothing about your files is sent anywhere.
* Missing files are reported with title, region, revision and hashes, never with download locations.
* Original ROMs are never modified; ZIP members are extracted to the cache (basename only, size capped, atomic write).
* Network: HTTPS only (plain HTTP only for localhost), timeouts and retries, cache fallback, then the looping fallback schedule.
* RetroArch's `system_directory` is passed through `--appendconfig`; this and the `-L core content` invocation follow
  RetroArch's documented CLI but **have not been run against a real BS-X BIOS yet**.

## Modes
* **Graphical** (`restella-launcher` / `gui`): window with every building on air, the schedule, missing-file details, *Tune in now* and *Enter BS-X town*.
* **Headless** (everything else, `--json`): for RetroXR, RetroDECK and scripts. `town --json` returns `content_path` (the BIOS copy to load as content),
  `sat_dir` (where the `BSX*.bin` files are) and the folder listing; run the core on `content_path` and the town shows the broadcast.
  `now`/`next` accept `--slot <building>`. See [docs/satellawave.md](../docs/satellawave.md).
