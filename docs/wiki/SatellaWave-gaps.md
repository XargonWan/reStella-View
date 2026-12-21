# SatellaWave compatibility gaps

This register distinguishes confirmed upstream limitations from reStella implementation gaps. Native historical features must not be excluded merely because an editor lacks support. Record upstream revision, source evidence, original behavior and a possible upstream improvement for each confirmed gap.

## Confirmed upstream gaps

None established by the current audit. Do not treat unimplemented reStella functionality as an upstream limitation.

## reStella implementation gaps

The Python repository XML reader and writer cover message, town and directory snapshots including ordinary files and shop items. Strict parsing intentionally rejects unsupported structures. Native upstream-generated fixtures, custom channels and expansion entries still require audit. Import into the published calendar, path-to-hash resolution, temporal sidecars and approval workflow are not implemented. Synthetic round-trip tests are not evidence of compatibility with the actual SatellaWave application.

Upstream reference: tools/satellawave (pinned submodule).
