# reStella View client

The standalone client: one app, one code base (Go + Ebitengine) for Windows, Linux and Android. The emulator viewport is in the middle;
the left bezel shows what is on air in every BS-X building (with its readiness and Stella's dialogue), the right bezel shows the upcoming programmes and the SoundLink panel (locked **OFF** for now).

It does not contain an emulator: it hosts the existing **Snes9x Libretro core** (no new core, see ADR 0002) through the libretro C ABI
(dlopen via purego, no cgo). The core is not bundled either: the client downloads the RetroXR/snes9x build by itself at start (GitHub releases; it persists the BS-X Memory Pack) and replaces it after every app update, deleting whatever core was in its cores folder
(RetroArch/RetroDECK cores are NOT used: stock Snes9x cannot keep the BS-X Memory Pack; `RESTELLA_CORE`/`core_path` override explicitly).

## Releases
Every push to `main` that touches `client/` or `launcher/` publishes a release: the pipeline computes the version from the conventional commit messages since the last tag (`feat` bumps the minor, `type!:` or `BREAKING CHANGE` the major, anything else the patch), builds all platforms, creates the tag and the GitHub release. Nobody tags by hand.

## Downloads
Latest release: `restella-view-windows-x64.exe`, `restella-view-linux-x86_64.AppImage`, `restella-view-android-arm64.apk` (all built by `.github/workflows/release.yml`).

## What you provide
* your own `BS-X.bin` BIOS in the `system/` folder
* your own ROMs in `roms/` (names do not matter; ZIP is fine; matched by SHA-256; nothing leaves your machine)

| System | Data folder |
|---|---|
| Linux | `~/.local/share/restella-view` |
| Windows | `%APPDATA%\reStellaView` |
| Android | ROMs and BIOS in `/sdcard/reStellaView/roms` and `/sdcard/reStellaView/system`; the core and caches stay private (see `docs/android.md`) |

`RESTELLA_DATA_DIR`, `RESTELLA_BASE_URL`, `RESTELLA_ROM_DIRS`, `RESTELLA_SYSTEM_DIR`, `RESTELLA_CORE` override the defaults.

## Updates and folders
* The client checks GitHub Releases at start (disable with `"no_update_check": true` in `config.json`) and shows an **Update vX available** button. Windows exe and AppImage replace themselves and restart; Android hands the verified APK to the system installer. Other installs (e.g. a plain binary) open the release page. Downloads are checked against `SHA256SUMS.txt` (detects corruption; it is not a signature).
* CLI: `restella-client -check-update`, `restella-client -install-update`.
* **Add folder** (ROM folders) and **Choose file** (BS-X BIOS, any file name: it is checked by its header and copied as `BS-X.bin` into the app's system folder, the original is left untouched) open an in-app browser that works with mouse, touch and keyboard; on Android it lists internal memory and SD cards. Chosen folders are stored in `config.json`.

## Controls
Arrows, Z/X = B/A, A/S = Y/X, Q/W = L/R, Enter = Start, Backspace = Select, Esc = back to the menu. Gamepads (standard mapping) and the on-screen pad on touch devices.
Menu: Up/Down building, Enter tune in, T enter the BS-X town (the original menu, with the schedule listed by building), U update.

## Build
```sh
cd client
CGO_ENABLED=0 go build -o restella-client .          # linux/windows (set GOOS=windows for the .exe)
./packaging/build_appimage.sh dev dist               # AppImage
CGO_ENABLED=0 go test ./...                          # unit tests
RESTELLA_TEST_CORE=/path/snes9x_libretro.so go test ./internal/libretro   # core host against a real core
```
Android: `ebitenmobile bind -target android -javapkg org.restella.view -o android/app/libs/restella.aar ./mobile`, then build `android/` with Gradle (CI does this).

## Layout
`internal/libretro` core host · `internal/station` schedule, catalog, dialogue · `internal/scan` hash scanner · `internal/resolve` readiness · `internal/bsx` BS-X broadcast files (port of SatellaWave export, byte-checked against the Python exporter) · `internal/town` per-building directory · `internal/ui` window.
