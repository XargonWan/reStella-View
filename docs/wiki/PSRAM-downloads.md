# Download destinations and PSRAM (real-BIOS check)

Every BS-X file entry carries a *destination*: 0 WRAM, 1 PSRAM, 2 Memory Pack (whole), 3 Memory Pack
(free space). SatellaWave picks 3 for files up to 512 KiB and 2 above. Until December 2026 both reStella
exporters (Go `town.Build`, Python `town.py`) sent **1 (PSRAM)** for files up to 512 KiB.

## What was run

Real BIOS `BS-X (En) (DRM-Free).bin`, `client/cmd/probe -town` on folders written by `bsx.Export`
(the exporter both clients use), files offered by Otakuman (NPC 6), received in town and started with
*view now* (すぐにご覧になりますか？ → はい). Disposable SRAM/pack copies.

| File | Size | Dest | Pack before | Core | Result |
|---|---|---|---|---|---|
| Arkanoid - Doh It Again | 512 KiB | 1 | blank | RetroXR fork v0.18.0 (`1.63 dd3c80a`) | received, then **Error 09** |
| Arkanoid - Doh It Again | 512 KiB | 1 | blank | stock libretro Snes9x (RetroDECK) | received, then **Error 09** |
| Arkanoid, BIOS header fields left as in the ROM | 512 KiB | 1 | blank | fork v0.18 | no error, black screen |
| Arkanoid - Doh It Again | 512 KiB | 3 | blank | fork v0.18 | **runs** (title, intro) |
| F-Zero | 512 KiB | 3 | blank | fork v0.18 | **runs** (title, practice) |
| Super Volley II | 1 MiB | 2 | blank | fork v0.18 | BIOS warns it overwrites the pack, then **runs** |
| F-Zero | 512 KiB | 3 | Arkanoid already stored | fork v0.18 | data lands intact at pack 0x80000 (diffed), then **Error 09** |
| Chrono Trigger - Jet Bike Special | 256 KiB | 3 | blank | fork v0.18 and stock | "Now loading program", black screen |

## Conclusions

- Destination 1 is broken in Snes9x itself (stock and fork alike), not in our exporter's bytes and not a
  fork regression. The user's earlier "native games work" matches destination 3/2 paths (stored data).
- Fix (exporter): `bsx.Destination` / `bsx_export.destination` = SatellaWave's default (3 up to 512 KiB, 2
  above), never 1. Same bytes as a SatellaWave export of the same file.
- Remaining core gaps (open, not fixed here): a program stored in the second half of the pack
  (offset 0x80000) and files smaller than 4 blocks do not start. Both look like the BIOS running the
  program from PSRAM (the same path as destination 1), so the likely single cause is Snes9x's PSRAM
  execution/mapping in `bsx.cpp`. A core fix needs a `tests/*_test.c` per snes9x AGENTS.md. Until then a
  player who keeps one 512 KiB title in the pack and downloads a second gets Error 09 for the second.
