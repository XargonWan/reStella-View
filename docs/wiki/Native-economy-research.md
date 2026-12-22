# Native BS-X economy research: shops and items

This page covers the BS-X town shops and items. How players earned the
currency is covered in [GIGA earning feasibility](GIGA-earning-feasibility).

Labels used on this page:

- **Verified**: checked in this repository (source code, ROM bytes, a real run). The check is named.
- **Sourced**: stated by an external source, not checked here.
- **Unknown**: no source and no check.
- **Custom**: a reStella extension that did not exist in the original service.

The in-town currency is called ギガ ("GIGA", shown as `G`) (sourced: ja.wikipedia "サテラビュー",
BS-X town section: the player owns money called ギガ and items).

## Upstream capabilities (sourced)

- SatellaWave supports directory items, script expansions and Event Plaza expansions: https://github.com/LuigiBlood/sat_wave/blob/master/SatellaWave/SatellaWave/readme.txt
- AmberELEC documents that sprint shoes require active SatData: https://amberelec.org/systems/nintendo-sfc.html
- BIOS memory map: https://wiki.superfamicom.org/bs-x-memory-map ; BIOS vectors: https://wiki.superfamicom.org/bs-x-bios-functions

## Built-in (ROM) items

The BIOS ships 25 item records in ROM (pointers `88C229`-`88CF91`, sourced:
[BS-X SRAM map](https://wiki.superfamicom.org/bs-x-sram-map)). Names, descriptions and prices are
sourced from [project.satellaview.org BS-X items](https://project.satellaview.org/games/bsx-items.html)
and mirrored in `station/town/items.json` (`status: research_only`, every `broadcast_id: null`).

| Seller (sourced) | Item | Price | Where it is used (in-game text) |
|---|---|---|---|
| Dr. Hiroshi's shop | Sprint Shoes ダッシュシューズ | 3000G | ??? (B-button dash, timed: SRAM `$095A` remaining time) |
| Dr. Hiroshi's shop | Soap Shoes | 3000G | ??? |
| Convenience Center | Transfer Device 転送装置 | 5000G | X button in town |
| Convenience Center | Telephone Card テレホンカード | 1000G | telephone booth (5 calls; one ROM record per remaining count) |
| Convenience Center | Fishing Rod 釣りざお | 3000G | the pond |
| Convenience Center | Express / Regular Ticket | 3000G / 1000G | the station |
| Convenience Center | Bus / Taxi / Rental Car Ticket | 1000G / 2000G / 2000G | in front of the Onion fountain |
| Beach shop | Whale / Dolphin / Ricefish Bait | 3000G / 2000G / 1000G | the beach |
| (no shop known) | Name / Frame / Color / Arrow Frog | free | name, window frame, colours, cursor |
| (no shop known) | Genderbender セイテン缶, Male / Female Symbol | 10000G, 100000G each | "wonder what will happen" |
| (no shop known) | Select Club Card 入館証 | 50000G | "where can that be used?" |

Unknown: who sold the frogs, symbols and club card; the Soap Shoes effect; which items any given
historical day offered. Those shop assignments stay `null`.

## Save layout of money and inventory

Sourced (SRAM map), partly verified:

- `$001E`, 6 bytes: money. **Verified by ROM disassembly** (see the GIGA page): a 48-bit
  little-endian binary integer, not BCD; games clamp it at `0x00E8D4A50FFF` = 999,999,999,999,
  matching the 12-digit price field of broadcast items.
- `$0024` item count (max 17), `$0026` 17 entries of 4 bytes `TT AAAAAA` (`TT` 00 = ROM item,
  01 = RAM item, `AAAAAA` 24-bit pointer), `$006A` 0x8F0 bytes of custom (RAM) item data.
- `$095A-$0967` counters (sprint time, shoes, calls, cards, transfer devices, rods, club cards).
- `$0970-$0972` flags "got 500/1000/5000G from Mr. Money" (**verified**: set by the BIOS right
  after his gift, cleared again whenever a town status arrives without that NPC flag, so they guard
  one gift per appearance, not one per save; see the GIGA page), `$0973` "got Red Ball".
- `$0002/$0004` checksum of banks `$10-$12`; banks `$13-$15` back up `$10-$12`.

`scripts/inspect_bsx_sram.py` reads these fields from a copy of a 32 KiB SRAM; it never writes.

## Broadcast shop items (RAM items)

**Verified by code reading** (SatellaWave `Program.cs` channel export, around line 1884, and the
port `client/internal/bsx/export.go` `itemEntry`, test `shop_test.go`):

- A folder whose type byte has bit 0 set (`purpose = 1`) is a shop; its entries are items, not files.
- An item record is the common entry header (ID, check byte, 20+1 byte name), size byte `0x79`,
  description (36+1), activation message (70+1, shown on use), price as 12 ASCII digits, one byte
  "NOT one-use" (inverted), 26 zero bytes: 171 bytes.
- There is **no field naming a ROM item pointer or an effect**: a broadcast item carries only text,
  price and the one-use flag.

Inference (not yet run on a BIOS): a bought broadcast item becomes a RAM entry (`TT = 01`) with its
data copied into `$006A`; using it shows the activation message and removes it if one-use; nothing
else happens. Native effects (dash, travel, calls, fishing) belong to ROM items and no known
broadcast field selects one, so `broadcast_id` stays `null`. How the convenience store and
Dr. Hiroshi offered ROM items (BIOS code per building/NPC, or a script expansion) is unknown.

## Experiments (disposable copies only)

Locally supplied BIOS, a COPY of the save and pack; record the BIOS SHA-256 and core commit. Never
distribute BIOS or ROM data. Fast loop: `client/cmd/probe -town DIR -pack COPY`.

1. Baseline: export a town with no shop folder, save, keep the `.srm` copy.
2. Export one shop folder with one broadcast item via `tools/sw-harness` (SatellaWave), then the same
   from the reStella exporter; compare byte for byte.
3. Buy it in town; record the price shown and the money change; save; diff the SRAM with
   `scripts/inspect_bsx_sram.py before after`.
4. Expect money minus the price, item count + 1, a `TT = 01` entry pointing into `$006A`. Use it:
   activation message; one-use removes it.
5. Reload in a second session: item and money persist, no checksum error.
6. Repeat on the Japanese and the English-patched BIOS separately.
7. Trace a ROM item sale (convenience store) in a debugger with the BS-X memory map to find what
   selects the ROM record; then repeat with Sprint Shoes (dash and expiry) and a Telephone Card.

## Acceptance criteria

- A shop goes into the published broadcast only after steps 3-5 pass on a real BIOS, with the run
  named in the commit or here.
- Broadcast items are labelled **custom** in the station data unless name, price and text come from a
  documented historical broadcast (none is known today).
- ROM items stay disabled until the purchase-to-ROM mapping is traced; unknown IDs stay `null`.
- The production client never writes the SRAM. Script expansions are a separate research track: no
  invented opcodes, no unverified bytecode.

## Sources

- https://project.satellaview.org/games/bsx-items.html (items, prices, texts)
- https://wiki.superfamicom.org/bs-x-sram-map (SRAM layout, ROM item pointers, BIOS hooks)
- https://project.satellaview.org/games/bsx-npcs.html (Fisher Take, Mr. Money)
- https://ja.wikipedia.org/wiki/サテラビュー (currency name ギガ)
- https://bsx.seesaa.net/article/47956451.html returned 403 when checked; not used.
