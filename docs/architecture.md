# Architecture

```
            GitHub repo (station/ data, PR-reviewed)
                  |  Actions: validate -> generate -> commit -> build
                  v
        GitHub Pages: static JSON API  /api/v1/{station,catalog}.json, /schedules/<week>.json, fallback.json
                  |  HTTPS, UTC timestamps
                  v
   libreStella (C API)  <-- RetroXR links it directly
     schedule sync | local scanner | resolver | patcher | time sync | events
                  |
                  v
   Client / frontend --- Libretro core (Snes9x) --- user-owned ROM/BIOS (never uploaded)
```

* **Station**: purely static; no server, DB or container.
* **Privacy**: the scanner and hash matching run locally; nothing about the user's files is sent.
* **Levels**: L1 = frontend launches prepared content on schedule (planned MVP). L2 = native
  Satellaview reception through the BS-X BIOS (research only, nothing claimed).
* **Safety**: manifests are data-only (schema has `additionalProperties: false`, no command fields);
  user-provided files cannot carry URLs; downloads must be HTTPS and hash-verified.

## Decisions
See `docs/decisions/`.
