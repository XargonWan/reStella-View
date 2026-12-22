# SatellaWave compatibility gaps

This register distinguishes confirmed upstream limitations from reStella implementation gaps. Native historical features must not be excluded merely because an editor lacks support. Record upstream revision, source evidence, original behavior and a possible upstream improvement for each confirmed gap.

## Confirmed upstream gaps

None established by the current audit. Do not treat unimplemented reStella functionality as an upstream limitation.

## reStella implementation gaps

The Python repository XML reader and writer cover message, town and directory snapshots including ordinary files and shop items. Strict parsing intentionally rejects unsupported structures. Native upstream-generated fixtures, custom channels and expansion entries still require audit. Import into the published calendar, path-to-hash resolution, temporal sidecars and approval workflow are not implemented. Synthetic round-trip tests are not evidence of compatibility with the actual SatellaWave application.

Upstream reference: tools/satellawave (pinned submodule).

## Upstream features confirmed by source audit

At revision 52910801677b4c9a370989187adf763df2a4b8cf, [Program.cs, SaveBSXRepository](https://github.com/LuigiBlood/sat_wave/blob/52910801677b4c9a370989187adf763df2a4b8cf/SatellaWave/SatellaWave/Program.cs) serializes nested include files, Event Plaza palette, map, animation frames and tiles, graphics, tileset, collision and doors, EventScript fileType/filePath, and Patch channels. These are reStella gaps, not upstream feature requests. The Event Plaza expansion is now exported byte-identically by Python and Go and published by the station (see [Event Plaza upstream plan](Event-Plaza-upstream-plan)); scripts and patches are still gaps. Preserve these XML structures in editorial workflows before implementing their native binary exporters. Do not execute imported scripts or read referenced files automatically.

## Include files: implementation notes

Upstream Program.cs ExportBSX counts nested files separately, increments the directory folder count when includes exist, and emits a dedicated "Include" folder with purpose/type byte 0x04. XML nests each include file under its parent download file. Do not model includes as independently scheduled programmes. Native port must reproduce parent references, hidden folder records, channel map and payload export in both clients; verify against upstream binary fixtures before enabling. The editorial XML tree already preserves these nested elements; the strict native importer must continue rejecting them until the native exporter is implemented.
