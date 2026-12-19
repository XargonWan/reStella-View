# Android notes

* The APK targets API 28 on purpose. From API 29 on, Android forbids executing code from app storage, and the Libretro core (a `.so` the user installs) has to be loaded with `dlopen` from there.
  The consequence is the "built for an older version of Android" notice on recent devices. A future option is to ship the core inside the APK (needs a decision about the Snes9x license, see ADR 0002).
* The APK is signed with a stable release key kept in the repository secrets (`ANDROID_KEYSTORE_B64`, `ANDROID_KEYSTORE_PASSWORD`), so updates install over the previous version. Releases up to v0.2.0 used a throwaway debug key: install the first signed release after uninstalling v0.2.0 once. Keep a backup of the keystore: if it is lost, users must uninstall to update.
* In-app updates: the client checks GitHub Releases, downloads the APK, verifies it against `SHA256SUMS.txt` and hands it to the system installer (Android asks for confirmation and, the first time, the permission to install from this app).
* Folder picker: the in-app browser lists internal memory and every SD card / USB volume (`/storage/<id>`), so any ROM folder can be chosen. It needs the storage permission requested at start.
* ROMs and BIOS are read from `/sdcard/reStellaView/{roms,system}` (storage permission requested at start); the core and caches live in the app's private folder.
* Status: the build is produced by CI. It has **not** been run on a real device by the author yet; treat it as experimental.
* Layout: on Android (and any window smaller than 1100x620) the client uses a compact layout sized in density-independent pixels. The menu is a single scrolling column (drag to scroll); while a game runs the 4:3 viewport is centred and the schedule and the on-screen pad sit on the bezels either side.
