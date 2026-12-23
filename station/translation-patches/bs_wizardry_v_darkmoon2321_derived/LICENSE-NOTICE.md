# Wizardry V: Heart of the Maelstrom (switch screen translation) (Satellaview dump, derived)

- Author(s): darkmoon2321 (translation)
- Official page: https://romhackplaza.org/translations/wizardry-v-heart-of-the-maelstrom-english-translation-super-nintendo/
- Credit: English translation by darkmoon2321. The author's own patch (`WizardryVEnglishUncensored1.1.ips`) is kept unchanged in
  `station/translation-patches/sfc_wizardry_v_darkmoon2321/`.
- Licence: **No licence found.** (same terms situation as the author's patch, see its LICENSE-NOTICE.md)

This BPS is NOT a file published by the author. The author's patch targets the Super Famicom cartridge; the
Satellaview dump in our catalog (CRC32 a04f1544) is the same program, so reStella View applied the author's patch
to it, put the dump's own BS header back and recomputed the BS checksum (without that the BS-X BIOS rejects the
pack and falls back to the town), and stored only the changed bytes (27,882 bytes, `tools/translate/bps.py`).
The user's pre-patched cartridge ROM `Wizardry V - Saika no Chuushin (English).sfc` (CDRomance download) equals this result except the BS header block, which confirms the credit.
Verified in the real BS-X BIOS (probe, Memory Pack boot): the game starts with English text.
No ROM, no pre-patched ROM is here.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `Wizardry V Uncensored English 1.1 (BS, derived).bps` | 29599 | `04914a50b11bf739f1a9d7a411b5612a4d92054428aa3f4655df2132ed7bea4f` |
