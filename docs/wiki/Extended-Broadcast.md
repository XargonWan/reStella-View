# Extended Broadcast

Extended Broadcast is a proposed reStella extension, not an original Satellaview feature. Standalone translations and MSU-1 titles must not be encoded as native BS-X downloads.

## Integration contract

- Keep the scheduled building and content identity unchanged.
- Resolve and verify local assets using the existing resolver; never distribute game data.
- Expose an extended title inside its assigned building only when the installed core supports an explicit selection bridge.
- The bridge must report an actual confirmed selection, not a channel probe or prefetch. Bind the event to the current directory revision and content identity.
- On selection, flush town SRAM and Memory Pack, launch the verified standalone title with its local companion assets, and offer a return to the town with the current schedule.
- Unsupported cores retain native broadcasts; standalone availability is reported separately.
- Native SatellaWave XML remains interoperable. Extended entries require separate reStella metadata and must not be silently exported as native files.

## Coding-agent validation

Inspect the RetroXR Snes9x fork and BS-X BIOS selection path. Determine whether an explicit selection callback or a locally generated homebrew marker is viable. Do not treat stream reads as confirmation. Implement and test the bridge against a user-supplied BIOS and local game assets. Verify native Sutte Hakkun and F-Zero reception before enabling extended Zelda entries. Test cancellation, expired revisions, repeated selection, missing assets, SRAM and Memory Pack persistence, and return to town. Test on a stock core as well. No automatic reset during a game or download.

Status: design only; no selection bridge has been implemented or verified.
