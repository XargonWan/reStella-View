# Android notes

* The APK targets API 28 on purpose. From API 29 on, Android forbids executing code from app storage, and the Libretro core (a `.so` the user installs) has to be loaded with `dlopen` from there.
  The consequence is the "built for an older version of Android" notice on recent devices. A future option is to ship the core inside the APK (needs a decision about the Snes9x license, see ADR 0002).
* The APK is signed with the debug key (no release keystore is stored in the project). Updating over a previous install may require uninstalling first.
* ROMs and BIOS are read from `/sdcard/reStellaView/{roms,system}` (storage permission requested at start); the core and caches live in the app's private folder.
* Status: the build is produced by CI. It has **not** been run on a real device by the author yet; treat it as experimental.
