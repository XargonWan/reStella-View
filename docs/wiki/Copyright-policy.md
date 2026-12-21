# Copyright policy

reStella View is independent from Nintendo. It never distributes:
* commercial ROMs, BIOS files (including `BS-X.bin`), Memory Packs with protected content, original protected audio, or patches embedding protected material;
* the Snes9x core (non-commercial license): the client downloads the RetroXR/snes9x build from its GitHub releases on the user's request, or uses a copy the user already has.

It never links to ROM sites or searches for commercial copies. The client reports **what** is missing (title, region, revision, hashes), never **where** to get it.
Local files, including any private collection kept under `local-content/`, are git-ignored; CI fails if ROM-like or archive files are tracked; the only data derived from private files that may enter the repository is hashes in manifests.
A patch format (IPS/BPS) does not make a patch distributable: contributions are reviewed for redistribution rights (`license`, `provenance` in the manifest).
Original code and data are MIT; third-party components keep their licenses (`THIRD_PARTY_NOTICES.md`; SatellaWave is MIT).
