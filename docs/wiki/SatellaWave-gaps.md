# SatellaWave compatibility gaps

This register separates confirmed upstream behaviour from reStella implementation gaps. Native historical features
must not be excluded only because an editor lacks support. Upstream revision audited:
52910801677b4c9a370989187adf763df2a4b8cf (`tools/satellawave`), run headless through `tools/sw-harness`.

## Confirmed upstream behaviour (SatellaWave's own load/save code, run)

- **Include files lose their own usage/price/oneuse on save.** `SaveBSXRepository` writes the parent file's
  `usage`, `price` and `oneuse` on each include (the include loop reads `_filenode` instead of `_fileinclnode`).
  Fixture `tests/fixtures/satellawave/full` shows it; reStella's writer keeps the include's own values. Possible
  upstream fix: use `_fileinclnode` in those three lines. Effect is small (those fields only matter for shop items),
  but it breaks field preservation.
- **Unknown elements and attributes are ignored silently**, and an unknown channel body is loaded as a plain channel
  and dropped on the next save. reStella reports these as `unsupported` instead.
- **The channel map lists shop items** as type-5 entries (usually `1.3.0.0`, LCI 0000). The Python exporter now does
  the same (byte-identical golden); see the Go gap below.
- The channel `type` attribute is not read back: SatellaWave derives it from the body element.

From source reading only (not run): an include path starting with `.` becomes `GetDirectoryName(xml) + path` with no
separator (`/dir` + `./x.bin` = `/dir./x.bin`), and main file paths are not resolved against the XML at all. Use
absolute paths, or paths relative to the working directory, in XML meant for SatellaWave.

## reStella implementation gaps

- **Patch channels and script expansions** are parsed, validated, preserved and written back byte for byte, but
  neither exporter encodes them (`to_channels` refuses and names them). Patch type 0 embeds SatellaWave's own
  `latestBSXUpdatePatchData` resource, which reStella does not ship. Scripts and patches are never executed or read.
- **Go exporter** (`client/internal/bsx`) does not yet add shop items to the channel map, so for repositories with
  shops Python and Go differ in `BSX0124-0.bin`. The station's own town has no shop folder, so published broadcasts
  are not affected; RetroXR's export fixture would need regenerating after the Go change.
- **Snapshot-only edits** (descriptions, autostart, At home, destination, folder text, mugshots, NPC flags, shop
  items, welcome text, Event Plaza art) have no field in the schedule or events: `sw-import` reports them and writes
  nothing for them. A removed file cannot be expressed either (events add or replace).
- **No recurrence from a snapshot**: one XML is one instant; recurring rules stay in `station/seasonal.yml`.
- **Time zone**: the sidecar stores the UTC offset at export time; an edit across a DST change is converted with
  that offset.
- **Message word-wrapping** in welcome/folder text binaries still differs from SatellaWave on real station text
  (known, `tools/sw-harness/README.md`); the synthetic goldens happen to wrap identically.
- Not verified: the SatellaWave Windows GUI (only its load/save/export code ran) and BIOS reception of a schedule
  imported this way.

## Include files: implementation notes

Upstream `ExportBSX` counts nested files separately, adds one directory folder when includes exist, and emits a hidden
"Include" folder with purpose/type byte 0x04. Python reproduces this byte for byte (fixture `native`). Only one level
of includes exists, as in SatellaWave's XML. Includes are not scheduled as programmes of their own.
