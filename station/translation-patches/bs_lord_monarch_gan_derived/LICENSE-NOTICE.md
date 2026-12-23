# Lord Monarch (English Translation) (Satellaview dump, derived)

- Author(s): Gan
- Official page: https://romhackplaza.org/translations/lord-monarch-english-translation-super-nintendo
- Credit: English translation by Gan. The author's own patch (`Lord Monarch_English.ips`) is kept unchanged in
  `station/translation-patches/sfc_lord_monarch_gan/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets the Super Famicom cartridge; the
Satellaview dump in our catalog (CRC32 d3dedfcc) carries the same program, so reStella View applied the author's patch
to it, put the dump's own BS header back and recomputed the BS checksum (without that the BS-X BIOS rejects the
pack and falls back to the town), and stored only the changed bytes (17,713 bytes, `tools/translate/bps.py`).
Verified in the real BS-X BIOS (probe, Memory Pack boot, 2026-12-23): the title screen credits '2025 GAN', the New Game / Edit Map menu and the English name-entry keyboard.
No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Lord Monarch English (BS, derived).bps` | 23996 | `7efdb1ebd1f3e19b74eb1664b41c0768ef35350f62fa9eb0ff2f1bf5c17d298f` |
