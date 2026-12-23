# ActRaiser English Translation 1.00

- Author(s): Aeon Genesis (Gideon Zhi: project lead, hacking, translation); Ian Kelley (Japanese translation)
- Official page: https://www.romhacking.net/translations/1063/ (also https://aeongenesis.net/projects/actraiser)
- Copy taken from: the archive `actraiser.zip` (patch + readme, 2006-10-21) supplied by the user, 2026-12-23
- Licence: **No licence found.** The readme says 'Copyright 2006 by Aeon Genesis' and states no distribution terms.

This patch file is the author's unchanged work, kept in reStella View so the clients can turn a user's own ROM into
the English version on their machine (only patch files are here: no ROM, no pre-patched ROM). The original readme or
credits file is kept next to it when the author shipped one.

It was made for the Super Famicom cartridge release, not for the Satellaview broadcast: it does NOT apply to the
catalog's BS dump (checked on the user's dump: the IPS rewrites the BS header at 0x7FB0 and the 0xFFB0 block; with or without the BS header restored the patched pack starts and falls back to the BS-X town in the real BIOS). It is kept for credit and as the starting point for a
BS port; no client applies it.

**Notice to the author:** anyone who can prove authorship of this patch may open a GitHub issue at
https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

| file | bytes | sha256 |
|---|---|---|
| `actraiser.ips` | 59317 | `9797fc320ff3778c84ea11193c0270d81c34bee57c60ee4cefae20343129a6c5` |
