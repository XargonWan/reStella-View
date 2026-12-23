# Albert Odyssey Japanese To English Translation (Satellaview dump, derived)

- Author(s): krom (Peter Lemon) (translation)
- Official page: https://github.com/PeterLemon/SNES/tree/master/Translate/Albert%20Odyssey
- Credit: English translation by krom (Peter Lemon). The author's own patch (`Albert Odyssey.ips`) is kept unchanged in
  `station/translation-patches/sfc_albert_odyssey_krom/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets the Super Famicom cartridge; the
Satellaview dump in our catalog (CRC32 0e89fa41) is the same program, so reStella View applied the author's patch
to it, put the dump's own BS header back and recomputed the BS checksum (without that the BS-X BIOS rejects the
pack and falls back to the town), and stored only the changed bytes (6,538 bytes, `tools/translate/bps.py`).
Verified in the real BS-X BIOS (probe, Memory Pack boot): the game starts with English text.
No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Albert Odyssey English (BS, derived).bps` | 7958 | `e8d0966998f491d2fe8194525955c7101ce4c32cb0242b745ca3506a49ecc887` |
