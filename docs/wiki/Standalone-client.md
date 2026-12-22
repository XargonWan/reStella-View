# Standalone client

`client/` is one Go + Ebitengine code base for **Windows, Linux and Android**: the emulator viewport in the middle, the schedule and SoundLink on the bezels at both sides (SoundLink is locked **OFF** for now).
It hosts the existing Libretro Snes9x core through the libretro C ABI (purego `dlopen`, `CGO_ENABLED=0` on desktop). No emulator is written and the core is not bundled.

## Install
Latest release assets: `restella-view-windows-x64.exe`, `restella-view-linux-x86_64.AppImage` (`chmod +x`), `restella-view-android-arm64.apk` (allow installing unknown apps), plus `SHA256SUMS.txt`.
The core: The client downloads the RetroXR/snes9x build from its GitHub releases by itself, invisibly, when missing and after every app update (any core in its own cores folder is deleted and replaced; it persists the BS-X Memory Pack). Stock Snes9x cores from RetroArch/RetroDECK are not picked up automatically (they cannot keep the Memory Pack); set `core_path` / `RESTELLA_CORE` to force one.

## What you provide
* your own BS-X BIOS: **Choose file** (any file name, 1 MiB, header checked) copies it as `BS-X.bin` into the app's system folder; the original stays untouched;
* your own ROMs: **Add folder** (any number of folders; matched by SHA-256, names do not matter, ZIP is fine).
The in-app browser works with mouse, touch and keyboard. On Android it lists internal memory and every SD card/USB volume.

## Data and configuration
| System | Data folder |
|---|---|
| Linux | `~/.local/share/restella-view` (`$XDG_DATA_HOME/restella-view`) |
| Windows | `%APPDATA%\reStellaView` |
| Android | private app folder for the core and caches; ROMs/BIOS can be anywhere you pick (default `/sdcard/reStellaView/{roms,system}`) |

`config.json` keys: `base_url`, `rom_dirs[]`, `system_dir`, `core_path`, `lang` (`en|it`), `no_update_check`.
Environment overrides: `RESTELLA_DATA_DIR`, `RESTELLA_BASE_URL`, `RESTELLA_ROM_DIRS` (path list), `RESTELLA_SYSTEM_DIR`, `RESTELLA_CORE`, `RESTELLA_GITHUB_TOKEN` (optional, only sent to `api.github.com`), `RESTELLA_TOUCH=1` (force the touch pad, for testing).

## Controls
Arrows, `Z`/`X` = B/A, `A`/`S` = Y/X, `Q`/`W` = L/R, `Enter` = Start, `Backspace` = Select, `Esc` = menu. Standard-mapping gamepads work. On touch devices an on-screen pad appears on the bezels whenever **no gamepad is connected**.
Menu: Up/Down building, Enter tune in, `T` enter the BS-X town, `U` update.

While a game runs: **Reset** restarts what is running (a console reset: the game itself, or, in the town, the BS-X with
a broadcast rebuilt from the current schedule). With a standalone game (translation, MSU-1 pack) **To town** saves its
SRAM and returns to a town rebuilt from the current schedule; **Menu (Esc)** leaves it (back to the town when it was
started from a town marker). A ready standalone card reads *In town or tap* when the Extended Broadcast bridge puts its
marker in the building, *Standalone only* when the core cannot carry the bridge.

Some games use Select where you might expect the d-pad. BS Zelda no Densetsu Map 1 (English, MSU-1), checked with the
real core: on the SELECT screen `Backspace` (Select) moves the heart and `Enter` (Start) confirms, the d-pad does
nothing; start with *REGISTER YOUR NAME*: first choose the character (Select, then Start), then the letter grid
appears. The empty-looking character screen is the game's own design: Mesen2 shows the same frames.
`RESTELLA_PERF=1` prints the real tick/frame rate and the slowest Update/Draw every 2 s (lag reports);
`-autostart content:<catalog id>` starts a standalone game directly; `client/cmd/smoke -keys/-shots` drives a ROM by
script and prints the core's time per frame.

## Layouts
* **Desktop**: fixed 1600x900 logical canvas, 300 px bezels.
* **Compact** (Android, or any window smaller than 1100x620): sized in density-independent pixels so text stays readable. The menu is a single scrolling column (drag); while a game runs the 4:3 viewport is centred and the bezels hold the schedule or the touch pad.

## Updates
At start the client asks GitHub Releases for the latest release (disable with `no_update_check`). A newer version shows **Update vX available**:
* Windows exe and AppImage: download, verify SHA-256 against `SHA256SUMS.txt`, replace itself (old file kept as `.old`), restart.
* Android: download the APK, verify, hand it to the system `PackageInstaller` (the system asks for confirmation).
* Other installs open the release page.
CLI: `restella-client -check-update`, `-install-update`, `-version`, `-autostart town|now`, `-fullscreen`.
The check is a corruption/mix-up guard, not a signature: a compromised release would carry matching sums.

## Android specifics
* The APK targets API 28 on purpose: from API 29 Android forbids executing code from app storage, and the user-installed core is a `.so` loaded with `dlopen`. Recent phones show an "older Android version" notice.
* Release APKs are signed with a stable key stored in the repository secrets so in-app updates work; v0.2.0 used a throwaway debug key and must be uninstalled once.
* Not yet exercised on a physical device by the author; treat as experimental.

## Source map
`internal/libretro` core host | `internal/station` schedule, catalog, dialogue, fallback | `internal/scan` hash scanner | `internal/resolve` readiness | `internal/bios` BIOS check/install |
`internal/bsx` BS-X broadcast files | `internal/town` per-building directory | `internal/corefind` core location/install | `internal/update` self-update | `internal/ui` window, bezels, browser |
`mobile/` Android entry (ebitenmobile) | `android/` Gradle shell (`MainActivity` provides storage roots and the APK installer).

## RomM (your own server: ROMs and BIOS)
Settings, **RomM, Connect**: type the server address (or paste RomM's pairing link), then the pairing code from RomM's web
UI (Client API Tokens, Pair device; the code works once, for 5 minutes). The client trades it at
`POST /api/client-tokens/exchange` for a client token and stores it in `config.json` (mode 0600). Plain `http` is accepted
only for a server on your own network (localhost, private ranges, `*.local`); anything else needs `https`.

Library shows what the next 12 hours need. **Get N missing file(s) from RomM** fetches them one at a time:
- ROMs: RomM's `by-hash` and search only propose *candidates*. Each download is opened, the ROM inside is hashed (ZIP member
  by member, decompressed, copier header removed) and kept only if that SHA-256 is the one the station published. The hash of
  an archive is never used: it changes with the compression level. A different dump is deleted. `.7z` cannot be opened, so
  it is never accepted.
- BIOS: taken from RomM's firmware list and installed as `BS-X.bin` only if its SHA-256 is in the station's `bios` table
  (so its language is known); the World/Japan choice decides which language is tried first.
Files land in `<data>/roms/romm/`. Nothing is uploaded and no token is ever sent to anything but your server.
