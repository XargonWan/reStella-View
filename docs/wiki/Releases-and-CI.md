# Releases and CI

| Workflow | Trigger | Does |
|---|---|---|
| `ci.yml` | push to `main`, PRs | Python tests, `restella validate`, `check_no_roms.py`, Go `gofmt` + tests |
| `schedule.yml` | cron Sat/Sun 03:17 UTC, manual | tests, `generate`, `apply-overrides`, `validate`, optional Discord announcement, commit published weeks, deploy Pages |
| `pages.yml` | push to `main`, called by `schedule.yml` | `validate`, `build`, deploy the site and the API |
| `release.yml` | push to `main` touching `client/`, `launcher/`, `scripts/build_launcher.sh` or the workflow; manual | computes the version, builds all platforms, tags and publishes the release |
| `reminders.yml` | cron | broadcast reminders (no-op without the Discord secret) |

Commits made by the schedule bot do not start other workflows (GitHub rule), which is why `schedule.yml` calls the Pages workflow itself.

## Automatic versioning
The `version` job of `release.yml` reads the conventional commits since the last `v*` tag: `type!:` or `BREAKING CHANGE` -> major, `feat` -> minor, anything else -> patch. It passes the result to every build (`-X main.version`, Android `versionName`),
then the `release` job creates the tag on the commit and the GitHub release (notes = commit subjects touching the client/launcher). If `HEAD` is already tagged it rebuilds and re-uploads that version. Nobody tags by hand; manual runs on other branches only do a dry build.

## What each job builds
| Job | Output | Checks |
|---|---|---|
| launcher | `restella-launcher.pyz` | `pytest` |
| linux | `restella-view-linux-x86_64.AppImage` | `go test` with the **real Snes9x core** downloaded from libretro's buildbot (it must load through our host), AppImage runs `-version` and `-check-update` |
| windows | `restella-view-windows-x64.exe` | `go test` with the real core DLL, console build `-version` |
| android | `restella-view-android-arm64.apk` | `ebitenmobile bind` AAR + Gradle `assembleRelease`, `apksigner verify`, `aapt2 dump badging` |
| release | `SHA256SUMS.txt` + GitHub release | checksums of all four files |

## Signing the Android APK
`ANDROID_KEYSTORE_B64` and `ANDROID_KEYSTORE_PASSWORD` are repository secrets (alias `restella`). Without them the build falls back to the debug key and warns, and such an APK cannot update an install signed with the stable key. **Back up the keystore**: losing it forces every user to uninstall to update.

## Optional secrets
`DISCORD_WEBHOOK_URL` (announcements). The update check inside the CI uses the workflow token through `RESTELLA_GITHUB_TOKEN` to avoid the anonymous API rate limit.

## Client update contract
Release assets keep fixed names (`restella-view-windows-x64.exe`, `restella-view-linux-x86_64.AppImage`, `restella-view-android-arm64.apk`, `SHA256SUMS.txt`) because the in-app updater and the website's `releases/latest/download/<name>` links depend on them.
