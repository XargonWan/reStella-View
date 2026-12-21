# Native BS-X economy research

## Confirmed upstream capabilities

- SatellaWave supports directory items, script expansions and Event Plaza expansions: https://github.com/LuigiBlood/sat_wave/blob/master/SatellaWave/SatellaWave/readme.txt
- AmberELEC documents that sprint shoes require active SatData: https://amberelec.org/systems/nintendo-sfc.html
- BIOS memory mapping: https://wiki.superfamicom.org/bs-x-memory-map
- BIOS vectors: https://wiki.superfamicom.org/bs-x-bios-functions

These sources do not establish the mapping from a transmitted item ID to a native ROM inventory pointer.

## Reproducible local experiment

Use a locally supplied BIOS and a disposable copy of a save. Record the BIOS SHA-256, emulator version and exact SatData configuration. Never distribute BIOS or commercial ROM data.

1. Establish a baseline with no shop entries.
2. Export a single synthetic item using SatellaWave, then reproduce its directory bytes with the reStella exporter.
3. Buy the item using the ordinary in-game menu. Record the displayed price, balance change and inventory entry.
4. Save and compare before/after SRAM using scripts/inspect_bsx_sram.py. Treat its offsets and interpretation as provisional until checked against actual saves.
5. In a debugger supporting the BS-X memory map, trace writes to the inventory and inspect the caller responsible for the purchase.
6. Determine whether the item ID, folder ID, item name, or a separate native script selects the built-in effect.
7. Repeat with sprint shoes, verify the B-button sprint and its expiry, and repeat with a telephone card.
8. Compare Japanese and translated BIOS revisions independently.

## Acceptance criteria

A native item is enabled only after purchase, correct Giga deduction, native effect, save/reload persistence and consumption behavior are reproduced. Unknown IDs remain disabled. No direct SRAM injection is required or permitted in the production client.

Script expansions are a separate research track. Do not invent opcodes or ship unverified bytecode.
