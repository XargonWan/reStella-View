# Event Plaza: upstream implementation report

Status: **steps 1-6 done; step 7 (scripts) stays research only.** Written for downstream clients (Go client,
RetroXR): what the service now publishes, what was verified and how, and what is still open.

## Plan and state

| Step (original plan) | State | Evidence |
|---|---|---|
| 1. Byte-exact Python encoder, synthetic plaza, SatellaWave goldens | done | `tests/test_event_plaza.py` compares the launcher's export with SatellaWave's own export (headless `tools/sw-harness`) of three golden cases. Before the goldens were frozen, a 513-case sweep of directory offsets (every padding residue, with and without animation, Shift-JIS names cut mid-character) matched too. One fix was needed: names longer than 16 bytes are now cut like SatellaWave (16 raw bytes) |
| 2. Real-BIOS check with `probe -town` | done | real BS-X BIOS in Snes9x (RetroXR fork core): renders, flag animates, the door opens the building, without the plaza the lot is the original empty square (details below) |
| 3. Protocol: optional `plaza` on events, hash + URL, validated | done | `plaza` object in `event.schema.json` and `seasonal.schema.json`, new `plaza-index.schema.json`; `restella validate` checks file, SHA-256, size, structure and VRAM limits |
| 4. Scheduler and site, on air only in the event window | done | `restella build` publishes `api/v1/plaza/index.json` and `api/v1/plaza/<id>.xml`; the window is the span of the event's own entries in the published base timeline (replays excluded) |
| 5. Go port with parity test, `town.Build` fetches and verifies | done | `client/internal/bsx/plaza.go`, `plaza_test.go` on the same goldens; `station/plaza.go` verifies SHA-256; `town.Build` exports only inside the window |
| 6. Downstream notice | done | changelog in [Protocol](Protocol) and `protocol/SPEC.md`. `protocol_version` stays 1: the change is additive and optional, and SPEC rule 5 already tells clients to ignore unknown optional data |
| 7. Scripts | research only | nothing encoded; SatellaWave `<script>` stays intact on import and is never executed |

The Python launcher follows the same rules as the Go client (`Station.plaza_on_air`, `town.build(..., plaza=...)`).

## The synthetic plaza (golden fixture)

`tools/plaza/make_synthetic_plaza.py` draws reStella's own building from simple shapes: red striped roof, blue band
with three yellow diamonds, cream walls with four windows, a brown double door and a yellow pennant that waves in two
animation frames. Own 16-colour palette, no Nintendo graphics. 64x112 px = 4x7 metatiles, laid out like SatellaWave's
"easy graphics import": custom tiles from 0x390 (palette 5), custom metatiles from 0x3D0, doors at metatiles 25 and 26
with collision 0 (walkable).

- Published copy: `station/plazas/restella_fest.xml`, identical to `client/internal/bsx/testdata/plaza/plaza.xml`.
- Goldens: `client/internal/bsx/testdata/plaza/{basic,padded,still}/` = `repo.xml` plus SatellaWave's `BSX*.bin`.
  Regenerate with `uv run python tools/plaza/make_goldens.py` (needs the harness, see `tools/sw-harness/README.md`).
  `padded` hits SatellaWave's tile-copy padding (chunk offset & 0xFF in 0..1); `still` has no animation.
- Attached to the seasonal rules `christmas_eve` and `new_year_eve` (slot `event_plaza`), with
  `reconstructed: true` and a credit line.

## BIOS evidence (seen in screenshots, not only unit-tested)

All runs: `client/cmd/probe`, real BS-X BIOS, Snes9x libretro (RetroXR fork).

- SatellaWave's golden export (`probe -town`): the building stands on the Event Plaza lot just left of the start
  position, colours and transparency correct over the grass; screenshots 12 frames apart differ only in the pennant.
- Door: walking up into the doorway opens the building (name box "reStella Fest" plus the Event Plaza folder text).
  With solid door metatiles (collision 0x0F) the player only bumped into the door: doors need walkable collision.
- Go client path (`probe -base build/site/api/v1 -at 2026-12-24T19:00`): probe prints
  `plaza restella_fest (event christmas_eve_2026, ...) exported`, the building appears and its door shows the station's
  Event Plaza greeting. At `-at 2026-12-24T23:00` (after the window) probe prints `no plaza on air` and the lot shows
  the original empty square with benches.
- Launcher path: `restella-launcher town --now 2026-12-24T19:00:00Z` writes the plaza; the same probe walk on its output
  gave a frame within 3 pixels of the Go client's (resident animation), building present.
- Side finding: a town without the launcher's channel numbers (service 1.1, time channels) makes the BIOS say "There's
  no signal detected"; the goldens therefore use the launcher's channel layout.

Not verified: more than two animation frames, a Shift-JIS name in the BIOS name box, a plaza window that starts or ends
mid-session (the directory is fixed until Reset), any RetroXR run.

## Protocol (for every client)

- `api/v1/plaza/index.json`: `{protocol_version: 1, note, plazas: [{id, event_id, title, start, end, sha256, url,
  reconstructed: true, credit}]}` (schema `schemas/plaza-index.schema.json`). Absent on older stations: treat as empty.
- Besides event plazas, `station/plazas/airings.yml` gives a plaza to the windows of matching programmes (first
  rule: the BS Zelda tent, see Town-buildings 'Event tent'); `event_id` is then `<rule>_<start>`. Event plazas take
  precedence: airing windows are cut around them, so windows never overlap. Optional `message` {en, ja} with a
  `{next}` placeholder and `next` (UTC start of the next window of the same plaza): the organiser line for the Event
  Plaza folder, to be shown in local time (client hook pending).
- Fetch `url` (always `plaza/<id>.xml`), keep it only if its SHA-256 equals `sha256`; never show a file that fails.
- Export it only while `start <= now < end`. The BIOS shows whatever the directory carries, so outside the window the
  directory must not carry the plaza at all. While a plaza is on air, list the `event_plaza` slot's folder (building
  15) even with no downloadable file, so the door has a text.
- The file is one SatellaWave `<eventplaza name="...">` element. Encode it as expansion chunk 1 exactly like
  SatellaWave (`EncodePlaza` / `encode_plaza`) and append the expansion entry to the directory in place of its final
  0 byte. A directory with a plaza needs at least one folder.
- Every plaza is a reconstruction (`reconstructed: true` is required by the schema): the original broadcast data was
  never recovered.

## What RetroXR must port

1. `EncodePlaza` + `expansionPacket` (Go `client/internal/bsx/plaza.go`) with a parity test on
   `client/internal/bsx/testdata/plaza/*` (copy it with the other goldens from `git archive origin/main client`).
2. `plaza/index.json` loading with the hash check and the 8-day lookahead cache (Go `client/internal/station/plaza.go`).
3. The window rule and the building-15 folder rule in its town builder (Go `town.Build`, test
   `TestPlazaExportedOnlyWhileItsEventIsOnAir`).
4. A real-BIOS run in RetroXR, e.g. Christmas Eve 18:00-22:00 UTC or a local test index.

## Acceptance

- [x] A published event's plaza appears in the real BIOS through the Go client (probe, Snes9x).
- [x] Python and Go output is byte-identical to SatellaWave (goldens). RetroXR: pending its port.
- [x] Nothing is shown outside the event window (Go and Python tests, probe run after the window).
- [x] No copyrighted graphics: the only plaza is drawn by `make_synthetic_plaza.py`.

## Custom choices (reStella, not original)

The original service broadcast its own plaza data, which has not been recovered. Every plaza we publish is a
reconstruction and is labelled as such (`reconstructed: true`, `credit`). The design of "reStella Fest", the events
that show it, and the window rule (the event's own entries, replays excluded) are reStella decisions.
