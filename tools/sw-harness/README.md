# SatellaWave headless harness

Builds the real `Program.cs` / `ChannelClass.cs` of the `tools/satellawave` submodule (LuigiBlood/sat_wave) against
stub WinForms types and exports the BS-X channel files (`BSX<LCI>-<n>.bin`) of a SatellaWave repository XML without a GUI.
It gives golden output to compare the Go and Python exporters byte for byte.

```sh
git submodule update --init tools/satellawave
dotnet build tools/sw-harness -c Release -o /tmp/swh
restella-launcher town --out py --xml town.xml          # reStella exports + the equivalent SatellaWave XML
dotnet /tmp/swh/SwHarness.dll town.xml sw 0             # SatellaWave's own export (3rd arg: export ID)
diff -r sw py                                           # only message word-wrapping and the BIOS copy differ
```

`SwHarness.dll in.xml out.xml` (second argument ending in `.xml`) loads and saves the repository with SatellaWave's
own `LoadBSXRepository`/`SaveBSXRepository` instead of exporting: what SatellaWave keeps, drops or rewrites on save.
It exits 2 when SatellaWave rejects the file (its dialog text goes to stderr).

SatellaWave interoperability fixtures (`tests/fixtures/satellawave/`, synthetic content only):
`uv run python tools/sw-harness/make_fixtures.py --harness /tmp/swh/SwHarness.dll`.

The same folder can be run in the real BIOS: `client/cmd/probe -town sw ...` (needs `BS-X Town.sfc` next to the files).

Event Plaza goldens (`client/internal/bsx/testdata/plaza/`) come from this harness: `uv run python tools/plaza/make_goldens.py`.
