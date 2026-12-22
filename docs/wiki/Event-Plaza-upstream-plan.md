# Event Plaza: upstream implementation report

Status: **not implemented in the service**. Written for downstream clients (Go client, RetroXR) that asked what the upstream still owes them.

## Where things stand

- **Python launcher**: `event_plaza.py` (`encode_plaza`) and `bsx_export.expansion_packet` encode palette, tilemap, animations, collision and doors. They do this only from a SatellaWave XML that the player supplies locally (`--xml` import path). Tests: `tests/test_event_plaza.py`. The binary output has not been compared with SatellaWave and has never been seen in the real BIOS.
- **Go client**: no Event Plaza expansion. `bsx/export.go` lists expansions and patches as missing. Building 15 is only a regular programme folder, shown when something native is on air there.
- **Station data** (`protocol/schemas/*.schema.json`, `station/events/` is empty, `station.yml` slot `event_plaza`): nothing carries plaza graphics, doors, animations or scripts. A downstream client therefore has nothing to download.
- **Scripts** (EventScript): not encoded anywhere. The bytecode is unknown and no opcode may be invented.

The RetroXR report is correct: the gap is upstream, not in the client.

## What upstream has to deliver, in order

1. **Byte-exact Python encoder.** Run the headless SatellaWave harness (`tools/sw-harness`) on a synthetic plaza XML that we author ourselves (no Nintendo assets). Diff the result against `encode_plaza`/`expansion_packet` and fix every difference. Commit the synthetic XML and SatellaWave's output as golden fixtures.
2. **Real-BIOS check.** Load the golden plaza with `client/cmd/probe -town`. Pass when it renders, the doors work and the plaza disappears when no event is on.
3. **Protocol.** Add a plaza asset type to the published data: a new optional `plaza` object in `event.schema.json`, referenced by events or seasonal entries. It carries the asset by hash plus a URL under `api/v1/plaza/<id>.xml`. It is community-authored original art only, never extracted Nintendo graphics. Validate it in `restella validate` (size limits, structure).
4. **Scheduler and site.** Events and seasonal entries can attach a plaza. `restella build` publishes the files. The plaza is on air only inside the event window.
5. **Go port.** Port `encode_plaza` and `expansion_packet` to `client/internal/bsx`, with a parity test against the same golden fixtures. Make `town.Build` fetch the plaza of the event on air, verify its hash, and export it.
6. **Downstream notice.** Bump the protocol and write a changelog entry. RetroXR ports step 5 with the same goldens; byte identity with Go stays the rule.
7. **Scripts: research only.** Keep the SatellaWave XML intact on import and never execute it. Encode nothing until the bytecode is documented from real evidence.

## Acceptance

The work is done only when all of these hold:
- A published event's plaza appears in the real BIOS through the Go client.
- The same files come out byte-identical in Python, in Go and in RetroXR.
- Nothing is shown outside the event window.
- No copyrighted graphics are in the repository or the API.

## Custom choices (reStella, not original)

The original service broadcast its own plaza data, which has not been recovered. Every plaza we publish is a reconstruction and must be labelled as such in the event metadata.
