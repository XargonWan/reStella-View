# Satellaview / BS-X emulation notes

Only facts verified from source are listed; everything else is explicitly unverified.

## Verified (libretro/snes9x `libretro/libretro.cpp`, master, 2026-12-19)

* Defines `RETRO_GAME_TYPE_BSX` (0x101|0x1000) and `RETRO_GAME_TYPE_BSX_SLOTTED`, and memory types
  `RETRO_MEMORY_SNES_BSX_RAM` / `RETRO_MEMORY_SNES_BSX_PRAM`.
* When a single ROM whose header matches BS-X is loaded from memory, the core loads the BIOS file `BS-X.bin`
  (1 MiB, from the frontend system directory) and runs a multi-cart load of BIOS + ROM.
* With `RETRO_GAME_TYPE_BSX` and 2 content items, the first is copied into `Memory.BIOSROM` and the second is the cart.
* `bsx.c`/`bsx.h` exist in the core.

## Unverified / to research

* Whether the core emulates any broadcast *reception* (satellite data registers, time/clock feeds, SoundLink). Nothing is
  assumed; level 2 is therefore **not implemented and not claimed**.
* Exact subsystem info exposed to frontends and Memory Pack save behaviour - to be tested with real hardware-dumped
  files supplied locally by the maintainer.

## Level 2 (BS-X town) - partially working
See [satellawave.md](satellawave.md): the libretro Snes9x core reads `BSX*-*.bin` broadcast files from the content directory; generated files make the BS-X town list the schedule (verified up to the building listing).

## Scope
No new emulator core is built. The existing Libretro core is used as-is; the service only prepares files and launches them.

## Plan for level 1
Prepare content in a cache dir (never touching the user's originals), start the core with the BS-X BIOS from the
user's system dir, keep persistent Memory Pack/saves separate from the temporary cache.
