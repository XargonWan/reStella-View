# Build your own client

Anything that can do HTTPS, JSON and SHA-256 can tune in. The official clients (Go app, Python launcher) are just implementations of the contract in [Protocol](Protocol); a runnable ~130 line reference client is in
[`docs/examples/minimal_client.py`](https://github.com/XargonWan/reStella-View/blob/main/docs/examples/minimal_client.py) (stdlib only):

```sh
python3 minimal_client.py --rom-dir ~/roms/satellaview          # what is on air in every building, and which shows you can play
python3 minimal_client.py --at 2026-12-24T18:05:00Z               # pretend it is another time
RESTELLA_BASE_URL=http://localhost:8000/api/v1 python3 minimal_client.py
```
It was run against the live station, with the looping fallback (a time with no published week) and offline from its disk cache.

## The ten steps
1. **Base URL.** `https://xargonwan.github.io/reStella-View/api/v1/`. Make it configurable; accept `localhost` plain HTTP for development only.
2. **Index.** `GET schedules/index.json` -> check `protocol_version == 1`.
3. **Station and catalog.** `GET station.json` and `catalog.json`. Index the catalog by `id`.
4. **Schedules.** Compute the ISO week of `now` (UTC) and of `now + 7 days`; `GET schedules/<YYYY-Www>.json` for both. A 404 means "not published yet": skip it. Cache every response (atomic write) so the client works offline.
5. **Fallback.** If nothing covers `now`, `GET schedules/fallback.json` and map it onto the current 7-day loop: `loopStart = anchor + floor((now - anchor)/7d) * 7d`, shift every entry by `loopStart - anchor`.
6. **What is on air.** Per slot (`entry.slot`, default one implicit slot): current = `start <= now < end`, next = first entry with `start > now`. Slots overlap in time; entries of one slot do not. Use a trusted UTC clock if you can (the official clients use the system clock today).
7. **Local scan.** Walk the user's ROM folders recursively; for every ROM-like file (`.sfc .smc .swc .fig .bs .bsx .st`) and every ZIP member, strip a 512-byte copier header (`len % 1024 == 512`), compute SHA-256, keep `hash -> path`. Names must not matter. Cap sizes (16 MiB per ROM, 64 members per ZIP) and cache by `(path, mtime, size)`.
8. **Readiness.** For each manifest: all `files[]` with `source: user_provided` found by hash, and the BIOS (`bios_required.name`, e.g. `BS-X.bin`) present in the system folder -> *Ready*. Otherwise report what is missing **by description only**: title, region, revision, and the SHA-256/SHA-1/CRC32. Never say where to download it. Statuses used by the official clients: Ready, Missing ROM, Missing BIOS, Download required, Unsupported content (interludes and placeholders carry no game).
9. **Run it.** Load the content with a Libretro frontend/core (`core.id` is `snes9x`). Never modify the user's file: extract ZIP members to a cache by basename only. For `bsx_rom` content the core loads `BS-X.bin` from the system directory. Keep saves and Memory Pack data separate from the cache.
10. **Dialogue.** Render `station.dialogue[entry.say][lang]` (fallback `en`) with `{title}` / `{event_title}` / `{part}` / `{parts}`; the speaker is `entry.host`.

## Rules you must keep
* Never upload file names, paths or hashes of the user's files. The station is static; there is nothing to upload to.
* Never execute or interpret anything from a manifest beyond reading fields. Verify downloads with SHA-256; HTTPS only.
* Ignore unknown optional fields; reject unknown `protocol_version`.
* Do not ship ROMs, BIOS files or the Snes9x core; do not link to ROM sites.
* Do not depend on a particular frontend: expose the "prepared content" so any frontend can run it (the launcher's `prepare --json` is an example, see [Launcher CLI](Launcher-CLI)).

## Entering the BS-X town instead of one game
To show the schedule inside the original BS-X menu, generate `BSX*.bin` files and load the BS-X BIOS as content from that folder; see [SatellaWave](SatellaWave). Two implementations exist to copy from:
`launcher/restella_launcher/bsx_export.py` (Python) and `client/internal/bsx` (Go, with golden-hash tests).

## Libretro host notes (from the Go client)
`client/internal/libretro` hosts a core in ~350 lines without cgo (purego `dlopen`). Environment commands answered: can-dupe, system/save directory, pixel format (0RGB1555, XRGB8888, RGB565), overscan, language, core options version, plus accepting input descriptors/geometry/performance level; everything else returns false.
Frames are converted to RGBA, audio (32.04 kHz) is resampled to 48 kHz with a ~200 ms latency cap, SRAM is saved to `<saves>/<content>.srm` atomically. Windows requires callbacks to return exactly one `uintptr`.

## Testing against a local station
```sh
uv run restella generate && uv run restella build --out build/site
python3 -m http.server -d build/site 8000
python3 docs/examples/minimal_client.py --base http://localhost:8000/api/v1
```
