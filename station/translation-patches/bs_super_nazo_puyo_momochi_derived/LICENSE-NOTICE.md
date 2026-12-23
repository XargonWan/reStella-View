# Super Nazo Puyo: Rulue's Roux (Satellaview dump, derived)

- Author(s): Momochi (translation)
- Official page: https://www.romhacking.net/translations/5563/
- Credit: English translation by Momochi. The author's own patch (`Super Nazo Puyo.ips`) is kept unchanged in
  `station/translation-patches/sfc_super_nazo_puyo_momochi/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets the Super Famicom cartridge; the
Satellaview dump in our catalog (CRC32 b9c04215) is the same program, so reStella View applied the author's patch
to it, put the dump's own BS header back and recomputed the BS checksum (without that the BS-X BIOS rejects the
pack and falls back to the town), and stored only the changed bytes (105,619 bytes, `tools/translate/bps.py`).
The user's pre-patched cartridge ROM `Super Nazo Puyo - Rulue no Roux (English v1.1).sfc` (CDRomance download) equals this result except the BS header block, which confirms the credit.
Verified in the real BS-X BIOS (probe, Memory Pack boot): the game starts with English text.
No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Super Nazo Puyo English (BS, derived).bps` | 112508 | `a99fc235c38bc7fd7a8f48534632ce9eb94d4bd629035b13837df39200132334` |
