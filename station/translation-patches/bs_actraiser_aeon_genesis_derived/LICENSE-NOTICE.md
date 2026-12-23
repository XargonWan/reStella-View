# ActRaiser (Aeon Genesis) (Satellaview dump, derived)

- Author(s): Aeon Genesis, Ian Kelley
- Official page: https://www.romhacking.net/translations/1063/
- Credit: English translation by Aeon Genesis (Ian Kelley). The author's own patch (`actraiser.ips`) is kept unchanged in
  `station/translation-patches/sfc_actraiser_aeon_genesis/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets the Super Famicom cartridge; the
Satellaview dump in our catalog (CRC32 6b5f9845) carries the same program, so reStella View applied the author's patch
to it, put the dump's own BS header back and recomputed the BS checksum (without that the BS-X BIOS rejects the
pack and falls back to the town), and stored only the changed bytes (59,219 bytes, `tools/translate/bps.py`).
Verified in the real BS-X BIOS (probe, Memory Pack boot, 2026-12-23): the Aeon Genesis splash, the title screen and the opening line 'Now you will pick the name of the Holy Father.' in English.
No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Actraiser English (BS, derived).bps` | 61377 | `047421cd482a5c9ede8dfc95c5c8eefd80dcfb8caf599b252fc25b63117025c9` |
