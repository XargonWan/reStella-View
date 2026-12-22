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

The same folder can be run in the real BIOS: `client/cmd/probe -town sw ...` (needs `BS-X Town.sfc` next to the files).

Event Plaza goldens (`client/internal/bsx/testdata/plaza/`) come from this harness: `uv run python tools/plaza/make_goldens.py`.
