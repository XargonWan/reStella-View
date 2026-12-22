# Architecture

```
        GitHub repository  (station/ data, reviewed through pull requests)
                  |  GitHub Actions: validate -> generate -> commit -> build
                  v
        GitHub Pages: static JSON API   /api/v1/{station,catalog}.json  /schedules/<ISO week>.json  fallback.json
                  |  HTTPS, UTC timestamps
                  v
   Clients: standalone Go client | Python launcher (CLI) | your own client
     fetch + cache schedule | local hash scan | resolver | Libretro host / frontend command
                  |
                  v
   Libretro core (Snes9x, not bundled) + BS-X BIOS and ROMs that the user owns (never uploaded)
```

## Components
| Component | Where | Language | Role |
|---|---|---|---|
| Station data | `station/` | YAML / JSON | catalog manifests, events, seasonal rules, station config, published schedules |
| Scheduler | `scheduler/` | Python | deterministic weekly generator, validator, static site/API builder |
| Protocol | `protocol/` | JSON Schema | public contract (v1) |
| Website | `website/` | static HTML/JS | schedule view, downloads, accepted files |
| Launcher | `launcher/` | Python (stdlib) | CLI and Tk GUI; headless mode for RetroXR / RetroDECK |
| Client | `client/` | Go + Ebitengine | standalone app: viewport in the middle, schedule and SoundLink on the bezels |
| libreStella | `libreStella/` | C header only | planned stable C API; **not implemented** |

There is no server, database or container to run: the "station" is a set of files.

## Design decisions
Decision records are in `docs/decisions/`:
* **0001** static, deterministic scheduler (seed = sha256(week | catalog version | config hash)); published weeks are immutable except for explicit `override: true` events.
* **0002** no new emulator core: use Libretro Snes9x; it is not bundled because of its non-commercial license; the client downloads the RetroXR/snes9x fork from GitHub releases on request or uses one you already have.
* **0003** compliance artifacts (notices, SBOM plan).

## Privacy and safety model
* Scanning and matching are local. The client never sends file names, paths or hashes anywhere. The station only publishes hashes, so matching is a local set lookup.
* Manifests are data only: the schema has `additionalProperties: false` and no command fields. A `user_provided` file cannot carry a URL.
* Downloads (client updates, the Snes9x core) are HTTPS only; client updates are verified against `SHA256SUMS.txt`; ZIP members are extracted by basename only with a size cap.
* The user's original files are never modified. Generated content goes to a cache, separate from saves.

## Levels
* **Level 1**: the frontend prepares content locally and starts it through Libretro according to the schedule. Implemented.
* **Level 2**: native Satellaview reception through the BS-X BIOS. Working through generated `BSX*.bin` broadcast files (the BS-X town lists, downloads and runs the programmes on air; see [Status](Status)); real satellite-hardware emulation is **not** implemented and not claimed. See [SatellaWave](SatellaWave).
