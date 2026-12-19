# Copyright policy

reStella View never distributes: commercial ROMs, BIOS files, Memory Packs with protected content, original
protected audio, or patches that embed protected material. It never links to ROM sites.

* Commercial games: manifests list the exact name, region, revision and SHA-256/SHA-1/CRC32 of what the user must own.
  The client reports *what* is missing, never *where* to get it.
* Local files (including any private collection kept under `local-content/`) are git-ignored and CI fails if ROM-like
  or archive files are tracked.
* The only data derived from private files that may enter the repo is hashes in manifests.
