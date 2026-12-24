# RetroXR porting guide (changes since protocol v1)

What the RetroXR client (Godot, branch `feat/satella-restella`, logic in `RetroXR/Scripts/Data/satellaview/restella/`,
tests in `Tests/restella_tests`) must port from this repo to behave like the standalone Go client. `protocol_version`
is still **1**: every item below is additive, or a client-side rule about what goes into the BS-X broadcast folder.
The Go client is the reference; the Python launcher (`launcher/restella_launcher/`) has the same rules where noted.

How to port each item: copy the Go function's semantics, mirror the listed Go test, and compare byte-for-byte
against the goldens. Regenerate RetroXR's own goldens from a clean tree: `git archive origin/main client` into a
temp dir, then `Tools/gen/gen_restella_town_golden.sh` (`town_fixture.json` for `town.Build`, `export_fixture.json`
for exporter-only features). Rerun the generator right before committing: `origin/main` moves.

Check list (details below):

| # | Item | Kind | Go reference | Test to mirror |
| --- | --- | --- | --- | --- |
| 1 | Event Plaza index, fetch and encoder | protocol (optional) + export | `bsx/plaza.go`, `station/plaza.go` | `TestPlazaMatchesSatellaWave`, `TestPlazaFetchedByHashAndShownOnlyInItsWindow`, `TestPlazaExportedOnlyWhileItsEventIsOnAir`, `TestPlazaLinePhases`, `TestEventPlazaFolderShowsTheOrganiserLine` |
| 2 | `slots[].idle` lines | protocol (optional) | `town/idle.go` | `TestEmptyBuildingShowsIdleLineWithWhatIsOnAirElsewhere` |
| 3 | Events table, npc ids up to 63 | protocol (schema) + town | `town.Events` | `TestResidentsSpeakTheStationLinesAndUnknownIDsRaiseNoFlag` |
| 4 | 16 buildings | station data | `town.BuildWith` | `TestNativeBroadcastAcrossBuildings` |
| 5 | First program number 1 | export | `town.FirstProgram` | `TestExportMatchesPythonGolden`, `TestNativeExportMatchesSatellaWave` |
| 6 | Only what is on air, real end across midnight | export | `town.BuildWith`, `town.EndClock` | `TestOnlyWhatIsOnAirNowIsOfferedToTheBSX`, `TestEndClockKeepsCrossMidnightEnd` |
| 7 | Destination 3/2, never PSRAM | export | `bsx.Destination` | `TestDestinationNeverPSRAM` |
| 8 | Extended Broadcast marker | client feature | `bsx/marker.go`, `town.Selection` | `TestMarkerROMIsAValidBSFileCarryingItsSignature`, `TestReadMarkerRejectsDamagedSignatures`, `TestExtendedBroadcastListsAMarkerNeverTheGame` |
| 9 | Directory revision and live update swap | client feature | `livetown.Swap`, `town.PrepareBroadcastWith` | `TestSwap*` (4 tests), `TestPrepareAdvancesDirectoryRevision` |
| 10 | Memory Pack repair | core glue | `libretro.PackUsable`, `LoadBSX` | `TestPackUsableMatchesWhatTheBIOSAccepts`, `TestLoadBSXSetsAsideAPackWithoutHeader` |
| 11 | Shop folders | export | `town.Shops`, `shopFolders`, `bsx` items | `TestShopsOpenInTheirWindowsWithOneSouvenir`, `TestShopItemRecord` |
| 12 | Text margin / pre-wrap | export | `bsx.Margin` | `TestMarginIndentsEveryLineWithinTheBox` |
| 13 | Pack dumps: block gathering, `program_header` / `program_blocks` | protocol (optional) + resolver + export | `bsx.programBlocks`, `bsx.SelectProgram`, `resolve.SelectProgram` | `TestSelectProgram*`, `TestCheckHandsOutTheSelectedProgrammeOfACombinedDump`, `TestExportGathersTheBlocksOfAPackDump` |

Go paths are under `client/internal/`; Python equivalents under `launcher/restella_launcher/`.

## 1. Event Plaza

- API: `plaza/index.json` (schema `protocol/schemas/plaza-index.schema.json`) lists plazas with windows;
  `plaza/<id>.xml` is one SatellaWave `<eventplaza>` element. Events and seasonal rules may carry
  `plaza: {id, sha256, reconstructed: true, credit}`.
- Fetch: path must match `^plaza/[a-z0-9][a-z0-9_]{1,63}\.xml$`, keep it only if its SHA-256 equals the published one,
  8-day lookahead cache (`station/plaza.go` `loadPlazas`, `getVerified`, `PlazaOnAir`).
- Export only while `start <= now < end`; while on air list the `event_plaza` slot's folder (building 15) even with
  no file. Encode as expansion chunk 1 like SatellaWave (`EncodePlaza` + `expansionPacket`; Python
  `bsx_export.expansion_packet`), appended to the directory in place of its final 0 byte; needs >= 1 folder.
- Goldens (SatellaWave's own export, `*.bin.golden` because `*.bin` is blocked):
  `client/internal/bsx/testdata/plaza/{basic,padded,still}/BSX012{0,1,2,4}-0.bin.golden` + `repo.xml`.
  Published synthetic plaza: `restella_fest.xml` sha256 `c8a87cf8c22ae25777c4f676ec86a3543cde3d63eb3d9c2bb96cb217f60eb51e`
  (= `testdata/plaza/plaza.xml`). Directory goldens that differ per case: basic `644192f4...6d48`, padded
  `2f644714...e189`, still `88248909...7d70` (`BSX0122-0.bin.golden`; full hashes with `sha256sum`).
- Details and evidence: [Event Plaza upstream plan](Event-Plaza-upstream-plan).
- Organiser lines (airing plazas, `station/plazas/airings.yml`): index fields `message`+`next`, `run_start`,
  `run_end`, `construction`, `after` (all optional). Keep an ended window while `now < run_end + 1 day`. Event
  Plaza folder message (also listed with no file and no plaza): on air -> `message` with `{next}`; else
  `run_start - 2 days <= now < run_start` -> `construction` (`{next}` = run_start); `run_end <= now < run_end +
  1 day` -> `after`; else nothing. `{next}` = `Jan 2 15:04` (en) / `1/2 15:04` (ja), local time; the Japan schedule
  uses JST and `ja`. Drop a line that does not fit 32x3 (`bsx.Fits`). Port `town.PlazaLine`/`NextClock`; test
  table `TestPlazaLinePhases` (`town/plazaline_test.go`, same cases as `test_plaza_line_phases`).

## 2. Idle lines (`slots[].idle`)

`station.json` slots may carry `idle: {lang: [lines...]}`. While a building has nothing to receive, its folder message
is one of these lines instead of the greeting, rotated every 2 hours, with `{on_air}` replaced by what the other
buildings air now (`town/idle.go` `idleMessage`; Python `town.idle_message`). Today only the News Wall has them (World:
its Japanese magazines are filtered out). Every building the town mentions must offer something: an empty building
keeps its greeting, never "closed".

## 3. Events table and npc ids up to 63

`schedule.schema.json` `town[].npcs` items now go up to **63** (were residents only). The town raises a flag only for
ids in `town.Residents` (1-43, with a dialogue folder) or `town.Events` = `{46 Fisher Take, 56/57/58 Mr. Money}`
(flag only, **no folder**: the BIOS runs them). Any other id raises nothing (44/45 replace the whole screen). Python:
`RESIDENTS`, `EVENTS` in `town.py`. Mr. Money pays 500/1000/5000G when talked to and re-pays every time a town status
without his flag came in between ([GIGA earning feasibility](GIGA-earning-feasibility)).

## 4. Sixteen buildings

`station/station.yml` now has 16 slots (building ids 2, 1, 10, 7, 12, 15, 16, 4, 5, 11, 9, 13, 0, 14, 3, 18;
`station/buildings.yml` is the editorial map). The builder must not assume a fixed slot list or count: one folder per
slot with a unique folder id, at most 10 files per folder (`maxFilesPerFolder`), program numbers allocated across all
of them. See [Town buildings](Town-buildings).

## 5. First program number = 1

The BIOS never lists a file whose program number is 0 (SatellaWave's default first allocation). Allocate from
`town.FirstProgram = 1` (Python `FIRST_PROGRAM`). The export goldens (`bsx/testdata/golden.json`,
`tests/fixtures/satellawave/native`) already include it.

## 6. On air only, midnight end time

Export only entries on air **now** (never upcoming: the BIOS does not enforce windows, whatever is listed can be
received at once). Window times are local clock times; a window crossing local midnight keeps its real end
(`23:30~ 0:30`, verified in the real BIOS); only a window of >= 24 h is clipped to 23:59 (`town.EndClock`, Python
`end_clock`; [Midnight reception window](Midnight-reception-window)). Accepted with the real BIOS in
[Native reception acceptance](Native-reception-acceptance) (expired programmes leave, new ones appear).

## 7. Destination

`bsx.Destination(size)`: 3 (Memory Pack free space) up to 512 KiB, else 2 (whole pack, the BIOS warns it overwrites
the pack); never 1 (PSRAM). Python `bsx_export.destination`. See [PSRAM downloads](PSRAM-downloads).

## 8. Extended Broadcast marker

Standalone (`load_mode: rom`) games on air and Ready are listed in their building as a marker program, never as the
game. Marker: 512 KiB LoROM BS file, destination 3, autostart 1, writes 16 bytes to WRAM `0x1F000`:
`"RSXB" | 1 | directory revision | token[8] | 0 | sum(bytes 0-14)`; token = first 8 bytes of
`sha256("restella-extended-broadcast\0" + content_id + "\0" + airing start as int64 BE unix seconds)`.
Golden: `sha256(MarkerROM(5, MarkerToken("tr_test", 1), 0x5000))` =
`061b9f063324af57ea64f6044de0acde3530fa7ec94d2d90dd385b461f8ea046` (`bsx/marker_test.go`). After every town frame read
WRAM; accept only the current revision AND a token of the current generation, then save SRAM + pack, launch through
the resolver with companions, return to a rebuilt town. Needs the RetroXR snes9x core (pack kept, WRAM exposed).
Full spec: [Extended Broadcast](Extended-Broadcast).

## 9. Directory revision and live update swap

- Revision = one byte in the directory header and town status (`Broadcast.ExportID`), rolling across sessions in
  `cache/town-revision` (`PrepareBroadcastWith`: previous + 1, wraps 255 -> 0).
- The BIOS re-reads the directory when the player walks back into town and ignores it when the revision equals the
  one it holds; any other value is taken (255 -> 0 and lower values verified, see
  [Native reception acceptance](Native-reception-acceptance)).
- Swap rules (`livetown.Swap`, [Live broadcast updates](Live-broadcast-updates)): compare a fingerprint of the broadcast
  without its revision, do nothing if equal; otherwise export into `<dir>.next` with the next revision, never the held
  one; never reuse an LCI for different data; carry the dropped programmes' fragments for one generation (a download in
  progress keeps finding them); copy the BIOS and write the generation marker; exchange the folders atomically
  (RENAME_EXCHANGE on Linux, rename pair elsewhere; Windows cannot rename over the open stream file: fall back to a
  reset); on any error keep the running generation. `Stamp` the folder at town entry.

## 10. Memory Pack repair

A pack without a header Snes9x's `is_bsx` accepts at 0x7FC0 or 0xFFC0 makes the BIOS stop at Error 08 at every start.
`libretro.PackUsable` mirrors `is_bsx`; `LoadBSX` moves such a pack aside as `.corrupt-<unix>` and starts from
`blankPack()` (0xFF + a `MEMORY PACK` header: map 0x80, bank 0x20, 0x33 at +0x1A), and records the backup path in the `Core.PackRepaired` field.

## 11. Shop folders

Shops are folders with purpose 1 for the four ROM item sellers the BIOS knows: building 8 Convenience Center
(00-24 JST), 6 Beach House (09-19), 20 Sewerage (21-03), person 1 Dr. Hiroshi (13-18, folder type 1, flag raised).
The hours apply to the Japan schedule only; in World every shop (Dr. Hiroshi too) is always open.
Each open shop carries ONE text-only souvenir item at 100G (`SouvenirPrice`), texts from station dialogue keys
`shop_<key>_{greeting,item,desc,usage}`; the BIOS adds its ROM items by itself. Items are listed in the channel map
like SatellaWave (commit `8fc96c7`, `TestNativeExportMatchesSatellaWave`). Python: `SHOPS`, `shop_folders`. Hours are
editorial. This area was being changed while this page was written: port from `origin/main` after it settles and
re-check [Native economy research](Native-economy-research).

## 12. Text margin

Generated texts are pre-wrapped per BIOS box and indented one space per line (BIOS boxes have no padding), within the
254-byte Shift-JIS limit: building messages 32x3 (door box, no paging), descriptions 25x3, resident lines 32 wide,
building names centred in 20 columns, long titles elided with "..." (`bsx.MarginBox`, `bsx.Fits`, `bsx.Elide`,
`bsx.CenterName`, `town.FitDesc`, `idleMessage`; Python `bsx_export.margin_box`/`fits`/`elide`/`center_name`,
`town.fit_desc`). Box sizes and tests: [Town buildings](Town-buildings#text-margin-and-box-sizes-all-generated-texts).

## 13. Pack dumps: block gathering and programme selection

Two exporter/resolver rules for 1 MiB Memory Pack dumps (protocol schema: two optional `files[]` fields).

- Block gathering (export, commit `1cbe3ba`): a header bitmap at 0x7FD0/0xFFD0 that is non-contiguous, whose lowest
  block holds the header and whose blocks all lie in the file, is read as those 128 KiB blocks in pack order
  (`bsx.programBlocks`, Python `program_blocks`); anything else keeps the linear read. Tests:
  `TestExportGathersTheBlocksOfAPackDump`, `TestProgramBlocksKeepsContiguousAndExtractedFiles` (payload SHA-256
  `568ec7c7...` shared with Python).
- `files[].program_header` (int, byte offset of a BS header in the content, copier header stripped) selects ANOTHER
  programme of a combined dump; `files[].program_blocks` (1-255, bit i = block i) overrides a stale bitmap. The
  resolver, not the town builder, turns such a file into the programme alone: `resolve.SelectProgram` ->
  `bsx.SelectProgram(data, off, mask)` gathers the mask's (or the header bitmap's) blocks in pack order, refuses a
  header outside the lowest block, and with a mask rewrites the copy's bitmap to `(1 << n) - 1` so the exporter sends
  every block; the copy is cached as `cache/content/<sha256>/program-<off hex>-<mask 2 hex>.bs` and the hit's Size is
  the copy's (so `Destination` is 3 for a 512 KiB programme). A selector that does not resolve makes the ROM missing.
  Python: `resolve.materialize` / `requirements`, `bsx_export.select_program`. Tests:
  `TestSelectProgramGivesTheSecondProgrammeAlone` (export SHA-256
  `11cb6d61016912786c1312386d68ec70fa4627ab47a4cc1f7aebcbdd3c7e7b10`, same in Python),
  `TestSelectProgramRefusesAWrongSelector`, `TestSelectProgramBlocksOverrideAStaleBitmap`,
  `TestCheckHandsOutTheSelectedProgrammeOfACombinedDump`.
- Catalog consequence: two manifests may share one ROM hash when their (`program_header`, `program_blocks`) differ
  (`bs_bakushow_mondai_no_houkago_ousama_kayoubi` and `bs_yuki_no_waiwai_kids_3_16_ban` reuse the Picross 8-13 and
  Waiwai Check 3-21 dumps). A hash-to-manifest map must allow several manifests per hash.
- Real BIOS (probe, receive + view now): Bakushow Mondai Kayoubi and Yuki no Waiwai Kids run; Gekkan Coin Toss runs
  only with `program_blocks: 255` (its bitmap 0x21 is stale: Error 09 with 2 blocks, gathered or linear); Picross 8-13
  and Waiwai Check 3-21 run. Waiwai Check 3-7 gives Error 09 with every layout tried (linear, gathered, whole file,
  blocks 0,1,4,5): unresolved, and its second programme (3-14, header 0x27FB0 in a block its bitmap 0x3C does not
  name) has no manifest. See [Native reception acceptance](Native-reception-acceptance).

## 14. BIOS text patches (in memory)

`station/bios-patches/patches.json` lists small IPS patches (only our own English text) for known English BIOS dumps.
Port: when the user's `BS-X.bin` SHA-256 equals `target_sha256`, apply the `.ips` (plain IPS: records, RLE records,
optional truncation) to the bytes written as the booted content (`BS-X Town.sfc`, also on a live swap), check the
result against `result_sha256` (and the patch against `patch_sha256`), else boot the bytes unchanged. Never write the
user's own file. A Settings toggle, default on, turns it off. First patch: `bsx-en-drmfree-viewnow` (BS-X (En)
(DRM-Free) `35a2a862...a88e` -> `a9f32dab...705d`: the leftover "View it now? Yes / No" dialog and the Sprint/Soap
Shoes item descriptions the translation left as "?????"; three records, port the IPS as a whole). Go:
`internal/biospatch`, `town.BootBIOS`, config `no_bios_patches`; Python: `bios_patch.py`, config `bios_patches`.
Tests: `TestApplyIPS*`, `TestApplyOnlyToMatchingHash`, `TestBootBIOSPatchesOnlyMatchingHash`,
`TestBIOSPatchButtonTogglesSetting`. Details: [BIOS patches](BIOS-patches).

## 15. English BIOS from a Japanese one (fan translation, in memory)

`station/bios-patches/fan-translations.json` names LuigiBlood's "BS-X BIOS English Patch 2016 v1.3" (English +
Anti-DRM). The patch is now kept in this repo (`station/translation-patches/luigiblood_bsx_bios_en/`, No licence found,
credited, withdrawable on the author's request): ship that file (require `patch_sha256`); downloading `url`, checking
`archive_sha256` and extracting `member` is only a fallback.
When the user's BIOS SHA-256 is `source_sha256` (Japanese No-Intro Rev 1) and the setting is on: apply the BPS (check
its source/target/patch CRC32s), require `output_sha256`, rewrite the SNES header checksum (0x7FDC = sum ^ 0xFFFF,
0x7FDE = 16-bit byte sum with those four bytes taken as FF FF 00 00), require `checksum_fixed_sha256` (= BS-X (En)
(DRM-Free) `35a2a862...`), then run item 14 on that result. Any failure: boot the original bytes and tell the user
one sentence. Setting "English BIOS (fan translation)": auto/on/off, auto = on for World, off for Japan. Variant
auto rule: a Japanese BIOS with a known fan translation counts as English unless the setting is off
(`station.BiosLanguage`). Credit LuigiBlood (BS-X Project) next to the setting. Note: the `bsx_jp` row of
`station.bios` (`a49827b4...`) is really English (the uncorrected v1.3 output) but still says `ja`. Go: `biospatch.Translate`,
`ApplyBPS`, `FixChecksum`, `town.Options.BIOSTranslation`, `station.TranslationOn`; Python: `bios_patch.translate`.
Tests: `TestTranslate*`, `TestApplyBPSRejectsWrongSourceAndDamage`, `TestFixChecksumOnTheRealDump`,
`TestBootBIOSFallsBackAndNeverWritesTheUserFile`, `TestBiosLanguageFollowsTheFanTranslationSetting`,
`TestTranslationButtonCyclesSetting`.

## Not to port

The SatellaWave XML interop (`satellawave.*`, `sw-import`) and the scheduler are station-side. Anything in
`client/cmd/` is a probe tool.

## 16. Translations made from the user's own original (manifest `patches`)

A manifest may carry `patches: [{id, format: bps|ips, sha256, url, license, applies_to_sha256, result_sha256}]`
(`tr_bs_tantei_club_*`, `tr_waiwai_*`, `tr_yuki_no_waiwai_*`). Ship the patch files of `station/translation-patches`
that manifests reference. Rule (Go `resolve/patched.go`, Python `resolve._patch_source`): when the ROM hash
(`files[0].sha256` = `result_sha256`) is not found locally but `applies_to_sha256` is and the patch is shipped, the
programme counts as found; at prepare time apply the patch to a copy of the original (copier header stripped), keep it
only if its SHA-256 is `result_sha256`, cache it (`content/<sha256>/translated.sfc`), then apply `program_header` /
`program_blocks` as usual. Never write the user's file. Credits: docs/wiki/Translation-patches.md.

## 17. Translation credit line (manifest `translation_origin`)

Optional object on `tr_*` manifests: `origin` (`restella` | `third_party` | `third_party_derived` | `already_english`),
`credits` (short), plus `changes`, `verification`, `known_issues`, `patch`. Show one line wherever the programme's
details are shown, same strings as Go `station.Manifest.EnglishCredit` / Python `cli.english_credit`:
`restella` -> "English: reStella View machine translation (AI, unreviewed)", `third_party` -> "English: patch by
<credits>", `third_party_derived` -> "English: patch by <credits>, adapted by reStella View", `already_english` ->
"English: original release"; nothing when the field is absent. Details: docs/wiki/Translation-provenance.md.
