# Translation patches

What English fan translations already exist for the Japanese-only programmes of the catalog, and which titles have
none. The data is `station/translation-patches.yml` (schema `protocol/schemas/translation-patches.schema.json`,
checked by `restella validate`): author, version, official page, format, input ROM hashes, licence and, under `bundle`,
what reStella keeps. By the user's decision the patch files themselves are kept in `station/translation-patches/<id>/`
(only patch files, never ROMs or pre-patched ROMs), each with the author's own readme and a `LICENSE-NOTICE.md`.
Patches already imported as translations (`station/translations.yml`, `tr_*.json`) are not repeated here.

**Where each aired English comes from** (ours = machine translation by reStella View, unreviewed; third party;
derived by us), what we changed, how it was verified and how to report a broken game:
[Translation provenance](Translation-provenance).

## Bundled patches and credits

Every patch below is the author's unchanged work. **No licence was found for any of them**; each folder's
`LICENSE-NOTICE.md` says so and carries the notice below.

> **Notice to authors.** Anyone who can prove authorship of one of these patches may open a GitHub issue at
> https://github.com/XargonWan/reStella-View/issues to confirm the inclusion, set the terms it is offered under, or
> have the file withdrawn. We will comply.

| title (catalog) | patch | author(s) | official page | licence |
|---|---|---|---|---|
| BS Tantei Club - Yuki ni Kieta Kako (Zenpen, Chuuhen, Kouhen) | BS Detective Club ~Memories Lost in the Snow~ English Patch 1.0.0 (3 BPS) | MoonlightAegis | https://github.com/MoonlightAegis/BS-Detective-Club-Memories-Lost-in-the-Snow---English-Patch | No licence found |
| Waiwai Check 3-21 Saihousou + Yuki no Waiwai Kids 3-16 Ban | WaiWai Check 3-21 + WaiWai Kids 3-16 - English 1.0 (BPS) | Krokodyl | https://github.com/Krokodyl/waiwai-check | No licence found |
| Dokapon Gaiden - Honoo no Audition (cartridge) | Dokapon Gaiden: Fiery Audition 1.0 (BPS) | Krokodyl | https://github.com/Krokodyl/dokapon-gaiden | No licence found |
| Kessen! Dokapon Oukoku IV (cartridge) | Kessen! Dokapon Kingdom IV - English 1.0 (BPS) | Krokodyl | https://github.com/Krokodyl/kessen-english | No licence found |
| Super Famicom Wars (Nintendo Power cartridge) | Super Famicom Wars English translation 1.1 (BPS) | Optiroc, Sky Yoshi | https://github.com/Optiroc/SuperFamicomWars-Translation | No licence found |
| Albert Odyssey (cartridge) | Albert Odyssey Japanese To English Translation (IPS, partial) | krom (Peter Lemon) | https://github.com/PeterLemon/SNES/tree/master/Translate/Albert%20Odyssey | No licence found |
| Lord Monarch (cartridge) | Lord Monarch (English Translation) 1.0 (IPS) | Gan | https://romhackplaza.org/translations/lord-monarch-english-translation-super-nintendo | No licence found |
| Wizardry V - Saika no Chuushin (cartridge) | Wizardry V: Heart of the Maelstrom, English uncensored 1.1 (IPS) | darkmoon2321 | https://romhackplaza.org/translations/wizardry-v-heart-of-the-maelstrom-english-translation-super-nintendo/ | No licence found |
| ActRaiser (cartridge) | ActRaiser English Translation 1.00 (IPS) | Aeon Genesis: Gideon Zhi, Ian Kelley | https://www.romhacking.net/translations/1063/ | No licence found |
| Chou Aniki - Bakuretsu Rantou Hen (cartridge) | Cho Aniki: Buff Battle Ballad 1.01 (BPS) | Stardust Crusaders: Pennywise, Ryusui, sharksnack, FlashPV | https://www.romhacking.net/translations/7047/ | No licence found |
| Cu-On-Pa SFC (cartridge, headered) | Cu-On-Pa SFC English Translation 1.00 (IPS) | Aeon Genesis: Gideon Zhi, Akujin | https://www.romhacking.net/translations/303/ | No licence found |
| Super Nazo Puyo - Rulue no Roux (cartridge) | Super Nazo Puyo: Rulue's Roux (IPS) | Momochi | https://www.romhacking.net/translations/5563/ | No licence found |
| Sutte Hakkun (3 MiB cartridge) | Sutte Hakkun English Translation 1.0 (IPS) | Raccoon Sam, Veal Gins | https://www.romhacking.net/translations/3280/ | No licence found |
| Golf Daisuki! O.B. Club (another BS dump) | I Love Golf! - Out of Bounds Club 1.00 (IPS) | Dynamic-Designs: Bongo`, Phioxuesle, Taskforce, Draken | https://www.romhacking.net/translations/2583/ | No licence found (readme: not to be sold) |
| Sutte Hakkun BS Version 2 10-08 (another dump) | BS Suck and Blow 2 menu patch (IPS, menus only) | sl1me | https://www.romhacking.net/translations/293/ | No licence found |
| BS-X BIOS (Japanese Rev 1) | BS-X BIOS English Patch 2016 v1.3, English + Anti-DRM (BPS) | LuigiBlood (BS-X Project) | https://project.satellaview.org/downloads.htm | No licence found |

Every kept file was inspected: all BPS (source-copy based, fine by construction); the IPS files have no literal
record over 64 KiB (largest: Lord Monarch 11,109 bytes, Wizardry V 12,199, Albert Odyssey 1,396) and are far smaller
than their ROMs. `scripts/check_no_roms.py` (CI) allows patch files only in these folders and the client copies, with
size limits (BPS 512 KiB, IPS/UPS/xdelta 256 KiB, IPS record 64 KiB) and still blocks every ROM, save and archive.

### Applied automatically with your own files

A patch whose input is a catalog file becomes a translation manifest (`tr_*`, with `translation_of` and `patches`:
patch sha256, `applies_to_sha256` = our catalog dump, `result_sha256` = the output we computed on the user's own
dump; outputs are never committed). The clients carry these patches (Go `internal/fanpatch`, launcher
`fan_patches/`, kept identical to the station files by tests). When the translated ROM is not in the user's folders but
the original is, the programme counts as found; when it airs, the client applies the patch to a copy, keeps it only if
its SHA-256 is `result_sha256` and caches it (`cache/content/<sha256>/translated.sfc`). The World schedule airs the
translation in place of the Japanese programme, like every other `tr_*`. Side effect worth knowing: the World News Wall
had no English issue before (it showed the news-stand fallback text); now its rotation has only these two WaiWai
programmes, so in week 2026-W52 they alternate there every 10 minutes (504 airings each) until more English
magazines exist.

| catalog original | translation manifest | source sha256 | output sha256 |
|---|---|---|---|
| BS Tantei Club - Zenpen | `tr_bs_tantei_club_yuki_ni_kieta_kako_zenpen` | `3aa00fe6...5c2fab` | `3a1bf8b6...ab14a3` |
| BS Tantei Club - Chuuhen | `tr_bs_tantei_club_yuki_ni_kieta_kako_chuuhen` | `0779a32b...5e459e69` | `36db1b60...ce821b` |
| Waiwai Check 3-21 Saihousou | `tr_waiwai_check_3_21_saihousou_yuki_no_waiwai_kids_3_16_ban` | `362775bf...24d0a5` | `f16df436...4054ba` |
| Yuki no Waiwai Kids 3-16 Ban | `tr_yuki_no_waiwai_kids_3_16_ban` (same file, `program_header`) | `362775bf...24d0a5` | `f16df436...4054ba` |

Verified on the user's dumps: both BS Tantei Club parts boot from a Memory Pack in the real English BIOS
(`client/cmd/probe -pack`) and show English text ("[BS Detective Club Part 1] The next start time is in ..."), and
the World town built by `probe` exports the English Zenpen and Kids from the patched copies. **BS Tantei Club Kouhen
stays Japanese**: MoonlightAegis' part 3 was made on another dump (source CRC32 `834055a7`; ours is `b5fd446d`, no 1-2
byte header difference explains it), so it does not apply to the catalog file. **Kouhen is English now too**: the
user supplied MoonlightAegis' pre-patched Kouhen (CRC32 `8f9cb6a8`, the target CRC32 of the author's Part 3 BPS), so a
BPS from our dump to it was derived (`bs_tantei_club_kouhen_moonlightaegis_derived`, 58,654 bytes, 35,868 new) and wired
as `tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen` (`3a9f819c...89c835` -> `a6f21223...47ad01`); it boots from a
Memory Pack in the real English BIOS ("[BS Detective Club Part 3] The next start time is in ..."). The cartridge patches are kept for
credit and as material for BS ports; none applies to a broadcast dump as is.

### Derived from the user's translated ROMs

The translations imported from the user's collection (`tr_*` with `translation_of`) used to need the translated ROM
itself. For each of them we derived a BPS from our catalog dump of the Japanese original to the user's translated ROM
(`tools/derive-patches/`, a small stdlib BPS encoder: unchanged and moved original data become source reads/copies,
only bytes not found in the original are stored), checked that both the Python and the Go applier rebuild the exact
translated ROM hash, and wired it into the manifest like the patches above. A user with only the Japanese original now
gets the English version. These BPS are **not** files published by the authors; each folder's `LICENSE-NOTICE.md`
says so, credits the translators and carries the notice above.

| translation manifest(s) | patch folder | author(s) | patch bytes | new bytes | output size |
|---|---|---|---|---|---|
| `tr_bs_radical_dreamers_le_tresor_interdit` | `bs_radical_dreamers_demiforce_msu1` | Demiforce et al. (v1.4); MSU-1 build author not stated | 348,809 | 103,352 | 3 MiB |
| `tr_bs_super_mario_usa_power_challenge_part_1`..`_4` | `bs_super_mario_usa_conn_pacnsacdave` | Conn, Duke Serkol (hack 1.1), pacnsacdave (T-En; attribution by file name, CRC not in the DAT) | 4,094 / 4,854 / 4,221 / 4,515 | 1,246-1,771 | 1 MiB |
| `tr_chrono_trigger_music_library` | `bs_chrono_trigger_music_library_terminus` | Terminus Traduction, Neo Mithrandil | 3,191 | 2,179 | 512 KiB |
| `tr_dynami_tracer` | `bs_dynami_tracer_krokodyl` | Krokodyl | 85,450 | 67,400 | 1 MiB |
| `tr_kaizou_choujin_shubibinman_zero` | `bs_shubibinman_zero_svambo` | Svambo, Anonymousse | 65,834 | 14,638 | 1.5 MiB |
| `tr_koi_wa_balance_tatoeba_k_kun_no_tabou_na_ichinichi_hen` | `bs_koi_wa_balance_krokodyl` | Krokodyl | 52,137 | 45,231 | 1 MiB |
| `tr_super_aleste` | `bs_super_aleste_tettsui77` | tettsui77 (romhacking.net: Unfinished) | 970 | 533 | 1 MiB |
| `tr_treasure_conflix` | `bs_treasure_conflix_krokodyl` | Krokodyl | 51,480 | 48,106 | 1 MiB |
| `tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen` | `bs_tantei_club_kouhen_moonlightaegis_derived` | MoonlightAegis (from the author's pre-patched Kouhen, supplied by the user) | 58,654 | 35,868 | 1 MiB |

"New bytes" = the TargetRead data, the only content not taken from the original. `analyze.py` found none of it in
the other ROMs of the collection except 448 bytes for Radical Dreamers (its 3 MiB output re-uses the original through
1.4 MB of source copies; the new 103 KB is the English script, entropy 6.0 bits/byte). MSU-1 companions (`.msu`,
`.pcm`) are not patchable and stay user-provided. Boot-checked in the real core (snes9x fork, English BS-X BIOS):
Treasure Conflix from a Memory Pack through the BIOS ("Now loading program..." then the English intro), Shockman Zero
standalone (title screen "Fan translation by Svambo and Anonymousse", then gameplay), Radical Dreamers standalone
(English save-slot screen).

Not derived: **BS Fire Emblem: Akaneia Saga** (Darrman; the repository's `LICENCE.TXT` asks for permission before
any use, so it is excluded until he grants it; derived BPS were 7.0-8.0 KB each), **BS Zelda - Ancient Stone Tablets
1-4 (MSU-1)** (game-data rule: 415-490 KB of high-entropy new data per chapter that cannot be shown to be the
translators' own, patches 785-857 KB, over the 512 KiB limit), and BS Zelda Map 1/2 and F-Zero Deluxe (no linked
Japanese original in the catalog). Their translated ROMs stay user-provided.

### Excluded (not in the repository)

| patch | reason | title is now |
|---|---|---|
| Super Ninja-kun - English Translation (Diogo Ribeiro) | the author withdrew it (2023) | to translate (ours) |
| Dragon Slayer: The Legend of Heroes English Patch (Game Translate) | the page forbids re-uploading without written permission | to translate (ours) |
| BS Zelda restoration v0.95 (MottZilla et al.) | game-data rule: the 400 KB IPS writes 343,055 literal bytes (8,726 records) to build a 2 MiB ROM, i.e. restored broadcast data from other weeks; its input dump is not in the catalog either | to translate (ours) |
| KONAE's Penguin Family Frenzy (vervalkon, LuigiBlood) | the download is only a pre-patched ROM plus a 32-byte info file: no patch to take | to translate (ours) |

### Kept for credit, not applicable to our dumps

The user supplied the romhacking.net patches that were not reachable (2026-12-23). They are kept unchanged with their
readmes, but none turns a catalog dump English, so no manifest uses them. Each was boot-tested in the real core with the
English BS-X BIOS (`client/cmd/probe -pack`), against the unpatched dump booting with the same recipe:

| patch | why it does not apply |
|---|---|
| ActRaiser (Aeon Genesis) | now aired (2026-12-23) through the derived BPS `bs_actraiser_aeon_genesis_derived`: with the BS header block 0x7FB0-0x7FDF put back AND the checksum recomputed it boots in English (the earlier run had kept a stale checksum) |
| Cho Aniki (Stardust Crusaders) | BPS for the 2 MiB cartridge (CRC32 `70f5d440`) writing 2.5 MiB; the BS file is a different 1 MiB dump |
| Cu-On-Pa SFC (Aeon Genesis) | now aired (2026-12-23) through the ported BPS `bs_cu_on_pa_aeon_genesis_ported`: 532 of 540 records apply at offset -512 (graphics banks 0x05-0x07); the seven lesson-name records (the BS build already reads TECHNIC 1..5) and 'UNUSED ' at 0x20240 (code in the BS build, the cause of the black screen) are left out (`tools/translate/projects/bs_cu_on_pa_sfc/`) |
| Super Nazo Puyo (Momochi) | cartridge patch; patched the pack falls back to the town (unpatched: title and play) |
| Sutte Hakkun (Raccoon Sam, Veal Gins) | 3 MiB cartridge vs 1 MiB broadcasts; on the cartridge it rebuilds the circulating pre-patched `Sutte Hakkun (EPv1.0).sfc` exactly |
| I Love Golf! O.B. Club (Dynamic-Designs) | made on another BS dump and grows the ROM to 1.5 MiB, more than a 1 MiB Memory Pack ("no stored data") |
| Sutte Hakkun BS2 menu patch (sl1me) | made on another 10-08 dump; with the checksum recomputed it boots (rechecked 2026-12-23), not wired until the translated save/load menu is seen in a run |

They are the base for our own BS ports (same script, new offsets). Largest IPS literal records: ActRaiser 22,386 bytes,
Golf 24,406, Super Nazo Puyo 19,162, Sutte Hakkun 12,480, Cu-On-Pa 496, sl1me 95 (all under the 64 KiB rule). Triforce
of the Gods is an HTML patcher needing two cartridge ROMs, with no standalone patch file: still not obtained.

Also checked in the same downloads and not added: the BS Tantei Club Zenpen/Chuuhen pre-patched ROMs (identical to the
existing outputs), Super Famicom Wars `mb-sfwe-v1.1` (identical to the bundled copy), `Chrono Trigger - Character
Zukan (Japan)` and `SD Gundam G-Next - Unit & Map Collection (Japan) (BS)` (Japanese dumps: the first differs from the
catalog file only at 0xFFD6-7, the second is the catalog file), and the standalone `Satellaview Super Mario Bros. 2
(English v1.0) (MSU-1)` by LuigiBlood and team (one 2 MiB ROM combining all four episodes with new English voice
audio: no patch, and a BPS from one episode would carry the other three, so it stays a user-provided ROM).

## Coverage (checked 2026-12-23)

The scope is every `station/catalog/bs_*.json` whose `languages` lacks `en` and that has no link in
`station/translations.yml`: **173 titles**.

| | titles |
|---|---|
| a patch exists (any kind) | 25 (20 patches) |
| ... made for a Satellaview dump or restoration | 9 |
| ... complete and made for a Satellaview dump or restoration | 8 |
| ... published input hash equals the catalog file (applies as is) | 2 (one combined dump) |
| ... only for the Super Famicom cartridge release of the same game | 16 |
| no patch found | 148 |
| ... of which already playable without the language (language-independent.yml) | 36 |
| ... left for our own patches (text heavy / medium / light / unknown) | 112 (70 / 21 / 15 / 6) |

Outside that scope, the programmes linked in `station/translations.yml` (19 links, 23 `translation_of` manifests
with the bundled-patch ones): **11 now turn English from the Japanese original alone** with a derived patch, 4 from
the bundled third-party patches (BS Tantei Club 1-2, the two WaiWai programmes); BS Fire Emblem 1-4 and BS Zelda
Ancient Stone Tablets 1-4 still need the user's translated ROM (excluded above).

How to read it:

- **Cartridge patches do not make a broadcast English.** Sixteen titles are Super Famicom games the Satellaview
  re-broadcast. Their patches target the cartridge ROM (No-Intro SNES hashes); the broadcast file has a BS header, often a
  different size and sometimes different content, and none of the published hashes equals a catalog file. They are listed
  because the script, tables and tools are reusable for a BS port of the same patch, not because a client can apply them.
- **Hash-verified against our catalog**: Krokodyl's WaiWai Check 3-21 + WaiWai Kids 3-16 (SHA-1 `fe67f409...` equals
  our combined dump, which airs as two programmes) and, from the BPS footers, BS Detective Club parts 1 and 2 (part 3
  targets another Kouhen dump; it is covered by a BPS derived from the author's pre-patched ROM). Golf Daisuki and the 1999 Sutte Hakkun menu patch were made on older dumps whose
  hashes differ from ours.
- **No patch carries a licence.** 19 of 20 have no licence file or statement (romhacking.net shows "License N/A"); one
  (Super Ninja-kun) was withdrawn by its author, and Game Translate forbids re-uploads of Dragon Slayer. The ones kept
  here carry the notice above.
- **No MSU-1 patch exists for any of these titles.** The MSU-1 packs in the user's collection (Radical Dreamers, BS
  Zelda, BS Super Mario USA) are already linked translations.

## Patches found

`match` = the published input hash equals the catalog file (`yes`), is of another file (`no`) or is not stated
(`unknown`). `base` = what the patch was made for (see the yml header).

| catalog id(s) | patch | version | author(s) | format | base | match | completeness | redistribution | MSU-1 |
|---|---|---|---|---|---|---|---|---|---|
| `bs_bs_tantei_club_yuki_ni_kieta_kako_zenpen`, `bs_bs_tantei_club_yuki_ni_kieta_kako_chuuhen`, `bs_bs_tantei_club_yuki_ni_kieta_kako_kouhen` | [BS Detective Club ~Memories Lost in the Snow~ English Patch](https://github.com/MoonlightAegis/BS-Detective-Club-Memories-Lost-in-the-Snow---English-Patch) | 1.0.0 | MoonlightAegis | bps | bs_dump | yes (parts 1-2) | complete | not_stated | no |
| `bs_waiwai_check_3_21_saihousou_yuki_no_waiwai_kids_3_16_ban`, `bs_yuki_no_waiwai_kids_3_16_ban` | [WaiWai Check 3-21 + WaiWai Kids 3-16 - English](https://github.com/Krokodyl/waiwai-check) | 1.0 | Krokodyl | bps | bs_dump | yes | complete | not_stated | no |
| `bs_golf_daisuki_o_b_club` | [I Love Golf!: Out of Bounds Club](https://www.romhacking.net/translations/2583/) | 1.00 | Dynamic-Designs | unknown | bs_dump | no | complete | not_stated | no |
| `bs_sutte_hakkun_bs_version_2_xxxx_10_08` | [Sutte Hakkun BS Version 2 menu patch](https://www.romhacking.net/translations/293/) | beta menu patch | sl1me | unknown | bs_dump | no | menus_only | not_stated | no |
| `bs_konae_chan_no_dokidoki_penguin_kazoku` | [KONAE's Penguin Family Frenzy](https://project.satellaview.org/games/konaepenguin.html) | - | vervalkon, LuigiBlood | unknown | bs_dump | unknown | complete | not_stated | no |
| `bs_bs_zelda_no_densetsu_dai_3_wa` | [BS Legend of Zelda, The (restoration, T-En)](https://bszelda.zeldalegends.net/rh.shtml) | 0.95 | MottZilla, Duke Serkol, Bumpus | unknown | bs_combined_restoration | no | complete | not_stated | no |
| `bs_actraiser` | [ActRaiser](https://www.romhacking.net/translations/1063/) | 1.00 | Aeon Genesis, Ian Kelley | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_albert_odyssey` | [Albert Odyssey Japanese To English Translation](https://github.com/PeterLemon/SNES/tree/master/Translate/Albert%20Odyssey) | - | krom (Peter Lemon) | ips | sfc_cartridge | unknown | partial | not_stated | no |
| `bs_chou_aniki_bakuretsu_rantou_hen` | [Cho Aniki: Buff Battle Ballad](https://www.romhacking.net/translations/7047/) | 1.01 | Stardust Crusaders | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_dokapon_gaiden_honoo_no_audition` | [Dokapon Gaiden: Fiery Audition](https://github.com/Krokodyl/dokapon-gaiden) | 1.0 | Krokodyl | bps | sfc_cartridge | no | complete | not_stated | no |
| `bs_kessen_dokapon_oukoku_iv_densetsu_no_yuusha_tachi` | [Kessen! Dokapon Kingdom IV - English](https://github.com/Krokodyl/kessen-english) | 1.0 | Krokodyl | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_super_ninja_kun` | [Super Ninja-kun - English Translation](https://romhack.ing/database/content/entry/jtNv5JQBNs8FWu0C-4kD/super-ninja-kun-english-translation) | 1.0 | Diogo Ribeiro (4lorn) | ips | sfc_cartridge | no | complete | withdrawn | no |
| `bs_wizardry_v_saika_no_chuushin` | [Wizardry V: Heart of the Maelstrom (switch screen translation)](https://romhackplaza.org/translations/wizardry-v-heart-of-the-maelstrom-english-translation-super-nintendo/) | 1.1 | darkmoon2321 | unknown | sfc_cartridge | no | menus_only | not_stated | no |
| `bs_super_nazo_puyo_rulue_no_roux` | [Super Nazo Puyo: Rulue's Roux](https://www.romhacking.net/translations/5563/) | 1.1 | Momochi | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_super_famicom_wars_bs_ban_tsukinowa_jima` | [Super Famicom Wars English translation](https://www.romhacking.net/translations/3354/) | 1.1 | Optiroc, Sky Yoshi | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_lord_monarch` | [Lord Monarch (English Translation)](https://romhackplaza.org/translations/lord-monarch-english-translation-super-nintendo) | 1.0 | Gan | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_dragon_slayer_eiyuu_densetsu` | [Dragon Slayer: The Legend of Heroes English Patch](https://gametranslate.us/translations/dragon-slayer-legend-of-heroes-english-patch/) | 1.1 | Game Translate | unknown | sfc_cartridge | unknown | complete | not_stated | no |
| `bs_sutte_hakkun_98_fuyu_event_version`, `bs_sutte_hakkun_bs_version_2_xxxx_06_03`, `bs_sutte_hakkun_bs_version_2_xxxx_10_08`, `bs_sutte_hakkun_event_version` | [Sutte Hakkun English translation](https://www.romhacking.net/translations/3280/) | 1.0 | Raccoon Sam, Veal Gins | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_cu_on_pa_sfc` | [Cu-On-Pa SFC](https://www.romhacking.net/translations/303/) | 1.00 | Aeon Genesis | unknown | sfc_cartridge | no | complete | not_stated | no |
| `bs_zelda_no_densetsu_kamigami_no_triforce` | [The Legend of Zelda - Triforce of the Gods English re-localization](https://retro-replay.com/romhacking/hacks/the-legend-of-zelda-triforce-of-the-gods-english-re-localization/) | 1.0 | oldmanoftheSEA, Monolith Traveler | html_patcher | sfc_cartridge | no | complete | not_stated | no |

Notable:

- **BS Tantei Club - Yuki ni Kieta Kako** (all three parts), MoonlightAegis, December 2026: the first English version of
  the biggest text-heavy Satellaview adventure in the catalog. BPS per part, needs the BS-X BIOS, music and voice not
  restored. Parts 1 and 2 are now applied automatically to the user's dumps (see above); part 3 needs the dump it was
  made on.
- **Wizardry V**: the Japanese game already has an English text mode behind a Japanese switch screen (that is what
  darkmoon2321's patch translates), so the broadcast may be playable in English as it is. Worth an in-game check.
- **Special Tee Shot** (not a patch): Project Satellaview says the game is already in English. The catalog has it as
  Japanese and `language-independent.yml` excludes it for "Japanese golf menus"; if confirmed in-game, its manifest
  should gain `en`.
- **BS Zelda Dai-3-wa**: the MottZilla restoration is one ROM for all four weeks built from the Dai-1-wa rerun dump,
  which the catalog lacks; the user's collection already has an English "Map 1" (`tr_bs_zelda_no_densetsu_map_1`),
  deliberately not linked to a broadcast.
- **BS Marvelous** (Camp Arnold, Time Athletic): LuigiBlood started a translation in 2020 (tools and research in
  `LuigiBlood/Translate`, no release). All four courses of each share one script, so one translation covers eight
  catalog titles.
- **Super Famicom Wars**: Optiroc published the whole source of the cartridge translation, the best starting point for
  an English BS Ban (Tsukinowa-jima).
- Not listed for lack of a page: a BS-specific "T-En by SeafarersWind" for Kamigami no Triforce named by a LaunchBox
  community list; partial cartridge patches for Super Puyo Puyo Tsuu (J2e, 2001) and Panel de Pon, whose BS versions are
  language-independent anyway.

## No patch found, ranked for our own English patches

### To translate (ours): the existing patch is excluded

These titles have an English patch we cannot keep (see "Excluded" above), so they go on our own list, ahead of the
ranking (`status: to_translate_ours` in the yml).

| catalog id | title | text | why the existing patch is excluded |
|---|---|---|---|
| `bs_bs_zelda_no_densetsu_dai_3_wa` | BS Zelda no Densetsu - Dai-3-wa | heavy | MottZilla restoration carries ~343 KB of restored game data and needs a dump the catalog lacks |
| `bs_dragon_slayer_eiyuu_densetsu` | Dragon Slayer - Eiyuu Densetsu | heavy | Game Translate forbids re-uploading the patch |
| `bs_konae_chan_no_dokidoki_penguin_kazoku` | Konae-chan no Dokidoki Penguin Kazoku | light | published only as a pre-patched ROM |
| `bs_super_ninja_kun` | Super Ninja-kun | light | withdrawn by the author (already language-independent) |

### Ranking

Heaviest reading first. `text`: heavy = story, dialogue or articles; medium = menus and rules over a game that can be
learnt; light = a few menu words; unknown = genre not checked. This is a judgement by game type, **not checked in-game**,
the same caveat as `language-independent.yml`. Within a level, games come before digital magazines (magazines are pages
of text tied to a date, games air again and again). The 36 titles already in `language-independent.yml` are left out
of the ranking (`text: none` in the yml).

| # | catalog id | title | text | official English release | notes |
|---|---|---|---|---|---|
| 1 | `bs_bs_marvelous_camp_arnold_course_dai_1_shuu` | BS Marvelous - Camp Arnold Course - Dai-1-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 2 | `bs_bs_marvelous_camp_arnold_course_dai_2_shuu` | BS Marvelous - Camp Arnold Course - Dai-2-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 3 | `bs_bs_marvelous_camp_arnold_course_dai_3_shuu` | BS Marvelous - Camp Arnold Course - Dai-3-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 4 | `bs_bs_marvelous_camp_arnold_course_dai_4_shuu` | BS Marvelous - Camp Arnold Course - Dai-4-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 5 | `bs_bs_marvelous_time_athletic_course_dai_1_shuu` | BS Marvelous - Time Athletic Course - Dai-1-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 6 | `bs_bs_marvelous_time_athletic_course_dai_2_shuu` | BS Marvelous - Time Athletic Course - Dai-2-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 7 | `bs_bs_marvelous_time_athletic_course_dai_3_shuu` | BS Marvelous - Time Athletic Course - Dai-3-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 8 | `bs_bs_marvelous_time_athletic_course_dai_4_shuu` | BS Marvelous - Time Athletic Course - Dai-4-shuu | heavy |  | Adventure; LuigiBlood started a translation in 2020 (github.com/LuigiBlood/Translate, research and tools only, no release). |
| 9 | `bs_bs_shin_onigashima_dai_1_wa_kataribe_no_koya` | BS Shin Onigashima - Dai-1-wa - Kataribe no Koya | heavy |  | Text adventure (Famicom Mukashibanashi series) driven by narration and SoundLink voice. |
| 10 | `bs_bs_shin_onigashima_dai_2_wa_kataribe_no_koya` | BS Shin Onigashima - Dai-2-wa - Kataribe no Koya | heavy |  | Text adventure (Famicom Mukashibanashi series) driven by narration and SoundLink voice. |
| 11 | `bs_bs_shin_onigashima_dai_3_wa_kataribe_no_koya` | BS Shin Onigashima - Dai-3-wa - Kataribe no Koya | heavy |  | Text adventure (Famicom Mukashibanashi series) driven by narration and SoundLink voice. |
| 12 | `bs_bs_shin_onigashima_dai_4_wa_kataribe_no_koya` | BS Shin Onigashima - Dai-4-wa - Kataribe no Koya | heavy |  | Text adventure (Famicom Mukashibanashi series) driven by narration and SoundLink voice. |
| 13 | `bs_chrono_trigger_character_zukan` | Chrono Trigger - Character Zukan | heavy |  | Character encyclopaedia; an English script FAQ exists (GameFAQs, kobun2), no patch. |
| 14 | `bs_daibakushou_jinsei_gekijou` | Daibakushou Jinsei Gekijou | heavy |  | Life board game: event squares are text. |
| 15 | `bs_gambler_jiko_chuushinha_2_dorapon_quest` | Gambler Jiko Chuushinha 2 - Dorapon Quest | heavy |  | Mahjong RPG with story text. |
| 16 | `bs_jewel_of_live` | Jewel of Live | heavy |  | RPG made with RPG Tsukuuru Super Dante. |
| 17 | `bs_kodomo_chousadan_mighty_pockets_chousa_1_junk_ya_black_no` | Kodomo Chousadan Mighty Pockets - Chousa 1 - Junk-ya Black no Ie | heavy |  | Detective board game with clues to read. |
| 18 | `bs_kodomo_chousadan_mighty_pockets_chousa_2_hanzai_toshi_big` | Kodomo Chousadan Mighty Pockets - Chousa 2 - Hanzai Toshi Big Apple | heavy |  | Detective board game with clues to read. |
| 19 | `bs_kodomo_chousadan_mighty_pockets_chousa_3_kyakusen_queen_p` | Kodomo Chousadan Mighty Pockets - Chousa 3 - Kyakusen Queen Patra no Nazo | heavy |  | Detective board game with clues to read. |
| 20 | `bs_logos_panic_goaisatsu_bs_ban` | Logos Panic Goaisatsu BS Ban | heavy |  | Word puzzle built on reading Japanese kana. |
| 21 | `bs_satella_walker_2_dai_1_wa_mokumoku_kemuri_panic` | Satella Walker 2 - Dai-1-wa - Mokumoku Kemuri Panic | heavy |  | SoundLink adventure with story text. |
| 22 | `bs_satella_walker_2_sate_bou_o_sukuidase` | Satella Walker 2 - Sate Bou o Sukuidase! | heavy |  | SoundLink adventure with story text. |
| 23 | `bs_sound_journal_for_lovers_valentine_special_vol_1` | Sound Journal for Lovers - Valentine Special Vol. 1 | heavy |  | Audio/text programme (SoundLink). |
| 24 | `bs_3_ji_no_wide_shou_5_gatsugou` | 3-ji no Wide Shou - 5 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 25 | `bs_3_ji_no_wide_shou_6_gatsugou` | 3-ji no Wide Shou - 6 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 26 | `bs_b_dash_2_gatsugou` | B Dash - 2 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 27 | `bs_b_dash_3_gatsugou` | B Dash - 3 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 28 | `bs_bakushow_mondai_no_silicon_chounaikai` | Bakushow Mondai no Silicon Chounaikai | heavy |  | Digital magazine: pages of text. |
| 29 | `bs_bakushow_mondai_no_silicon_chounaikai_2_8` | Bakushow Mondai no Silicon Chounaikai (2-8) | heavy |  | Digital magazine: pages of text. |
| 30 | `bs_bs_nintendo_hp_5_17_gou` | BS Nintendo HP - 5-17 Gou | heavy |  | Digital magazine: pages of text. |
| 31 | `bs_bs_nintendo_hp_5_31_gou` | BS Nintendo HP - 5-31 Gou | heavy |  | Digital magazine: pages of text. |
| 32 | `bs_bs_st_giga_pg_10_gatsugou` | BS St. Giga PG - 10 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 33 | `bs_cheap_de_gorgeous_vol_1` | Cheap de Gorgeous Vol. 1 | heavy |  | Digital magazine: pages of text. |
| 34 | `bs_columbus_no_tamagoyaki_dai_1_kai` | Columbus no Tamagoyaki - Dai-1-kai | heavy |  | Digital magazine: pages of text. |
| 35 | `bs_columbus_no_tamagoyaki_dai_2_kai` | Columbus no Tamagoyaki - Dai-2-kai | heavy |  | Digital magazine: pages of text. |
| 36 | `bs_columbus_no_tamagoyaki_dai_3_kai` | Columbus no Tamagoyaki - Dai-3-kai | heavy |  | Digital magazine: pages of text. |
| 37 | `bs_dandan_belt_conveyor_gyuunyuu_no_maki` | Dandan Belt Conveyor - Gyuunyuu no Maki | heavy |  | Digital magazine: pages of text. |
| 38 | `bs_digital_magazine_busters_bs_4_12_gou` | Digital Magazine Busters BS - 4-12 Gou | heavy |  | Digital magazine: pages of text. |
| 39 | `bs_digital_magazine_busters_bs_5_10_gou` | Digital Magazine Busters BS - 5-10 Gou | heavy |  | Digital magazine: pages of text. |
| 40 | `bs_digital_magazine_busters_bs_5_24_gou` | Digital Magazine Busters BS - 5-24 Gou | heavy |  | Digital magazine: pages of text. |
| 41 | `bs_digital_magazine_busters_bs_8_23_gou` | Digital Magazine Busters BS - 8-23 Gou | heavy |  | Digital magazine: pages of text. |
| 42 | `bs_do_re_mi_de_faa_2_5_10_gou` | Do-Re-Mi de Faa 2~! - 5-10 Gou | heavy |  | Digital magazine: pages of text. |
| 43 | `bs_do_re_mi_de_faa_2_5_25_gou` | Do-Re-Mi de Faa 2~! - 5-25 Gou | heavy |  | Digital magazine: pages of text. |
| 44 | `bs_do_re_mi_de_faa_volume_6_5_4_gou` | Do-Re-Mi de Faa Volume 6 - 5-4 Gou | heavy |  | Digital magazine: pages of text. |
| 45 | `bs_famitsu_magazine_karara_ban_4_27` | Famitsu Magazine Karara Ban (4-27) | heavy |  | Digital magazine: pages of text. |
| 46 | `bs_fenek_6_gatsugou` | Fenek - 6 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 47 | `bs_freud_no_chousenjou_dai_1_gou` | Freud no Chousenjou - Dai-1-gou | heavy |  | Digital magazine: pages of text. |
| 48 | `bs_freud_no_chousenjou_dai_2_gou` | Freud no Chousenjou - Dai-2-gou | heavy |  | Digital magazine: pages of text. |
| 49 | `bs_freud_no_chousenjou_dai_3_gou` | Freud no Chousenjou - Dai-3-gou | heavy |  | Digital magazine: pages of text. |
| 50 | `bs_freud_no_chousenjou_dai_4_gou` | Freud no Chousenjou - Dai-4-gou | heavy |  | Digital magazine: pages of text. |
| 51 | `bs_freud_no_chousenjou_dai_5_gou` | Freud no Chousenjou - Dai-5-gou | heavy |  | Digital magazine: pages of text. |
| 52 | `bs_freud_no_chousenjou_dai_6_gou` | Freud no Chousenjou - Dai-6-gou | heavy |  | Digital magazine: pages of text. |
| 53 | `bs_game_tora_no_taikoban_5_17_gou` | Game Tora no Taikoban - 5-17 Gou | heavy |  | Digital magazine: pages of text. |
| 54 | `bs_game_tora_no_taikoban_5_31_gou` | Game Tora no Taikoban - 5-31 Gou | heavy |  | Digital magazine: pages of text. |
| 55 | `bs_gekkan_coin_toss_deck_1` | Gekkan Coin Toss - Deck 1 | heavy |  | Digital magazine: pages of text. |
| 56 | `bs_goodspress_3_gatsugou` | GoodsPress - 3 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 57 | `bs_goodspress_6_gatsugou` | GoodsPress - 6 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 58 | `bs_goodspress_7_gatsugou` | GoodsPress - 7 Gatsugou | heavy |  | Digital magazine: pages of text. |
| 59 | `bs_media_strawberry_volume_12` | Media Strawberry Volume 12 | heavy |  | Digital magazine: pages of text. |
| 60 | `bs_nintendo_power_magazine_107` | Nintendo Power Magazine 107 | heavy |  | Digital magazine: pages of text. |
| 61 | `bs_pokekame_magazine` | Pokekame Magazine | heavy |  | Digital magazine: pages of text. |
| 62 | `bs_satespo_dx_dai_4_gou` | Satespo DX - Dai-4-gou | heavy |  | Digital magazine: pages of text. |
| 63 | `bs_satespo_hachi_gatsu_itsuka_gou` | Satespo Hachi-gatsu Itsuka Gou | heavy |  | Digital magazine: pages of text. |
| 64 | `bs_sousa_sentai_wappers_mission_01` | Sousa Sentai Wappers - Mission 01 | heavy |  | Digital magazine: pages of text. |
| 65 | `bs_sousa_sentai_wappers_mission_02` | Sousa Sentai Wappers - Mission 02 | heavy |  | Digital magazine: pages of text. |
| 66 | `bs_sousa_sentai_wappers_soushuuhen` | Sousa Sentai Wappers - Soushuuhen | heavy |  | Digital magazine: pages of text. |
| 67 | `bs_tora_maga_daisakusen_12_21_1997` | Tora Maga Daisakusen (12-21-1997) | heavy |  | Digital magazine: pages of text. |
| 68 | `bs_waiwai_check_3_7_gou` | Waiwai Check - 3-7 Gou | heavy |  | Digital magazine: pages of text. |
| 69 | `bs_yung_hakase_no_shinsatsushitsu_dai_1_gou` | Yung Hakase no Shinsatsushitsu - Dai-1-gou | heavy |  | Digital magazine: pages of text. |
| 70 | `bs_yung_hakase_no_shinsatsushitsu_dai_2_gou` | Yung Hakase no Shinsatsushitsu - Dai-2-gou | heavy |  | Digital magazine: pages of text. |
| 71 | `bs_bokujou_monogatari_dai_2_wa` | Bokujou Monogatari - Dai-2-wa | medium | Harvest Moon (SNES) is the related English cartridge game | Farming sim built on Harvest Moon: menus and townsfolk dialogue. |
| 72 | `bs_bokujou_monogatari_dai_4_wa` | Bokujou Monogatari - Dai-4-wa | medium | Harvest Moon (SNES) is the related English cartridge game | Farming sim built on Harvest Moon: menus and townsfolk dialogue. |
| 73 | `bs_bs_fuurai_no_shiren_surara_o_sukue_dai_2_shuu` | BS Fuurai no Shiren - Surara o Sukue - Dai-2-shuu | medium |  | Roguelike: item names, messages and story; gameplay itself is learnable. |
| 74 | `bs_bs_fuurai_no_shiren_surara_o_sukue_dai_4_shuu` | BS Fuurai no Shiren - Surara o Sukue - Dai-4-shuu | medium |  | Roguelike: item names, messages and story; gameplay itself is learnable. |
| 75 | `bs_bs_nichibutsu_mahjong_mahjong_taikai` | BS Nichibutsu Mahjong - Mahjong Taikai | medium |  | Mahjong: tiles are universal, menus and yaku names Japanese. |
| 76 | `bs_bs_nichibutsu_mahjong_renshuu_mahjong_ichimantou` | BS Nichibutsu Mahjong - Renshuu Mahjong - Ichimantou | medium |  | Mahjong: tiles are universal, menus and yaku names Japanese. |
| 77 | `bs_bs_nichibutsu_mahjong_renshuu_mahjong_nimantou` | BS Nichibutsu Mahjong - Renshuu Mahjong - Nimantou | medium |  | Mahjong: tiles are universal, menus and yaku names Japanese. |
| 78 | `bs_firemen_the` | Firemen, The | medium | The Firemen (SNES, Europe 1994) | Story and mission text. |
| 79 | `bs_heisei_gunjin_shougi` | Heisei Gunjin Shougi | medium |  | Military shogi: piece names are kanji. |
| 80 | `bs_monopoly_2_bs_red_cup` | Monopoly 2 BS - Red Cup | medium |  | Board game: rules known, but cards, trades and menus are Japanese; said to be online versus only. |
| 81 | `bs_monopoly_2_bs_yellow_cup` | Monopoly 2 BS - Yellow Cup | medium |  | Board game: rules known, but cards, trades and menus are Japanese; said to be online versus only. |
| 82 | `bs_new_3d_golf_simulation_waialae_no_kiseki` | New 3D Golf Simulation - Waialae no Kiseki | medium | True Golf Classics: Waialae Country Club (SNES) | Golf menus. |
| 83 | `bs_ryouma_de_yuku_data_pack` | Ryouma de Yuku (Data Pack) | medium |  | Data pack for a cartridge game. |
| 84 | `bs_sd_gundam_g_next_unit_map_collection_bsrom` | SD Gundam G Next - Unit & Map Collection (BSROM) | medium |  | Unit and map data for the SD Gundam G Next cartridge. |
| 85 | `bs_super_fire_pro_wrestling` | Super Fire Pro Wrestling | medium |  | Wrestling: menus and wrestler edit in Japanese; matches playable. |
| 86 | `bs_super_mahjong_taikai` | Super Mahjong Taikai | medium |  | Mahjong with character creation in Japanese. |
| 87 | `bs_super_nazo_puyo_tsuu_rulue_no_tetsuwan_hanjouki` | Super Nazo Puyo Tsuu - Rulue no Tetsuwan Hanjouki | medium |  | Puzzle with story and rules text (the first game has a patch, this sequel none found). |
| 88 | `bs_super_tsumeshougi_1000` | Super Tsumeshougi 1000 | medium |  | Shogi problems: kanji pieces. |
| 89 | `bs_table_game_daisyugo_shougi_mahjong_hanafuda` | Table Game Daisyugo!! Shougi Mahjong Hanafuda | medium |  | Shogi, mahjong, hanafuda collection. |
| 90 | `bs_zootto_mahjong_event_version` | Zootto Mahjong! - Event Version | medium |  | Mahjong. |
| 91 | `bs_zootto_mahjong_preview_ban` | Zootto Mahjong! - Preview Ban | medium |  | Mahjong. |
| 92 | `bs_bakushow_mondai_no_houkago_ousama_kayoubi` | Bakushow Mondai no Houkago Ousama - Kayoubi | unknown |  | Second programme of a combined dump with Tamori no Picross; not identified. |
| 93 | `bs_cock_a_doodle_do` | Cock-A-Doodle-Do | unknown |  | Genre not checked. |
| 94 | `bs_gal_kan_bazooka_dai_5_kan` | Gal Kan Bazooka - Dai-5-kan | unknown |  | Not identified. |
| 95 | `bs_maria_part_1` | MARIA - Part 1 | unknown |  | Not identified. |
| 96 | `bs_nintama_rantarou_2` | Nintama Rantarou 2 | unknown |  | Licensed anime game, genre not checked. |
| 97 | `bs_yuuki_nae_no_ge_mu_no_tsubo` | Yuuki Nae no GE-MU no Tsubo | unknown |  | Not identified. |
| 98 | `bs_bs_parlor_parlor_dai_2_shuu` | BS Parlor! Parlor! - Dai-2-shuu | light |  | Pachinko/slot. |
| 99 | `bs_casino_bar_mokuyoubi` | Casino Bar Mokuyoubi | light |  | Poker; menus Japanese. |
| 100 | `bs_ikari_no_yousai` | Ikari no Yousai | light | Operation Logic Bomb (SNES, 1993) | already English: catalog `en` since 2026-12-23 |
| 101 | `bs_let_s_pachinko_nante_gindama_1` | Let's Pachinko Nante Gindama 1 | light |  | Pachinko. |
| 102 | `bs_let_s_pachinko_nante_gindama_2` | Let's Pachinko Nante Gindama 2 | light |  | Pachinko. |
| 103 | `bs_let_s_pachinko_nante_gindama_3` | Let's Pachinko Nante Gindama 3 | light |  | Pachinko. |
| 104 | `bs_let_s_pachinko_nante_gindama_4` | Let's Pachinko Nante Gindama 4 | light |  | Pachinko. |
| 105 | `bs_mario_paint_bs_ban` | Mario Paint - BS Ban | light | Mario Paint (SNES, 1992) | Paint tool; few words. |
| 106 | `bs_mario_paint_yuushou_naizou_ban` | Mario Paint - Yuushou Naizou Ban | light | Mario Paint (SNES, 1992) | Paint tool; few words. |
| 107 | `bs_pico_pico_pirates` | Pico Pico Pirates | light |  | Mini-game; a community list calls it playable without Japanese. |
| 108 | `bs_same_game_chara_cassette_bsrom` | Same Game - Chara Cassette (BSROM) | light |  | Character data for the Same Game cartridge. |
| 109 | `bs_same_game_chara_data_shuu_bsrom` | Same Game - Chara Data Shuu (BSROM) | light |  | Character data for the Same Game cartridge. |
| 110 | `bs_space_invaders_the_original_game` | Space Invaders - The Original Game | light | Space Invaders (SNES, 1997) | done: our patch `bs_space_invaders_restella` |
| 111 | `bs_special_tee_shot` | Special Tee Shot | light | game text reported as English | Project Satellaview says the game is already in English (not checked here): if true, its catalog languages should gain 'en'. |
| 112 | `bs_wild_guns` | Wild Guns | light | Wild Guns (SNES, 1995) | already English: catalog `en` since 2026-12-23 |

Language-independent titles with no patch (no work needed for World): 36, listed in the yml under `untranslated` with
`text: none`; ten of them also had an official English cartridge release (`official_english`).

## Our translations: progress

Our own English patches ("reStella View translation") are built with `tools/translate/` (BPS writer, BS checksum fix,
real-BIOS boot check, graphics-text locators; see its README). Order (user decision): famous titles and missing
chapters first, then light-text titles, then complex ones, language-independent titles last. SoundLink titles whose
content depends on the lost voice/audio are deferred (they need voice/audio models). Status on 2026-12-23:

| title (catalog id) | status | detail |
|---|---|---|
| BS Tantei Club Kouhen (`bs_bs_tantei_club_yuki_ni_kieta_kako_kouhen`) | done (derived BPS, see above) | Covered by `tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen` (BPS derived from the author's pre-patched ROM). Why the author's own part 3 BPS cannot simply be retargeted: our dump is the 1998-06-22 rerun (`b5fd446d`), the BPS targets the 1997-02-24 premiere (`834055a7`, No-Intro); applied leniently + checksum fixed it drops to the BIOS at the first script (the rerun relocates script and bank-0 tables). Notes: `tools/translate/projects/bs_bs_tantei_club_yuki_ni_kieta_kako_kouhen/NOTES.md`. |
| Space Invaders - The Original Game (`bs_space_invaders_the_original_game`) | done (ours) | `tr_bs_space_invaders_the_original_game`, BPS `station/translation-patches/bs_space_invaders_restella` (4.3 KB, only our tiles/maps). Menus (pre-drawn graphics) redrawn with the game's own 8x8 font: title, game select, versus, player panels, options. Boot-checked in the real BIOS on every screen; airs in World at the Game Museum. Notes in `tools/translate/projects/bs_space_invaders_the_original_game/NOTES.md`. |
| BS Marvelous, 8 courses (`bs_bs_marvelous_*`) | partial, not aired | Menu labels done and real-BIOS checked on all eight (status screen TODAY'S RESULTS / ITEM / CARD, X menu CALL / QUIT / RETURN; `tools/translate/projects/bs_marvelous/build.py`, our own 7 px font `tools/translate/smallfont.py`). The dialogue is a real ~98 KB script (`0xC0000`, shared by the four Camp Arnold weeks; Time Athletic has its own) that needs a variable-width English font routine and a full translation: no `tr_*` until then, so World does not air a half-Japanese title. Notes: `tools/translate/projects/bs_marvelous/NOTES.md`. |
| Cu-On-Pa SFC (`bs_cu_on_pa_sfc`) | done (port of Aeon Genesis' patch, credited) | `tr_cu_on_pa_sfc`, BPS `station/translation-patches/bs_cu_on_pa_aeon_genesis_ported` (39 KB). Real-BIOS checked: title, mode menu, Practice tutorial, Lesson 1 playable. Notes: `tools/translate/projects/bs_cu_on_pa_sfc/NOTES.md`. |
| Chrono Trigger - Character Zukan (`bs_chrono_trigger_character_zukan`) | started, not aired | Menu (Character / Monster / Explanation / EXIT) plus a name and a 3-4 line kanji description per entry, drawn by a 12x12 font renderer into a 128x128 2bpp bitmap at VRAM $7000 (plane 1 = glyph, plane 0 = shadow; map words $0801+ at $69AA). Text is not Shift-JIS/EUC/UTF-16 nor a gojuon or Unicode-ordered relative table, and the 12x12 glyphs were not found raw in the ROM (1bpp, 12-bit packed, 16-bit rows, tile order): font and script are probably compressed. Next step: a CPU trace of the renderer (probe has none) to find the decompressor. |
| SD Gundam G-Next - Unit & Map Collection (`bs_sd_gundam_g_next_unit_map_collection_bsrom`) | blocked | A data pack (`GNEXT DATA 2`) read by the SD Gundam G-Next cartridge, not a program: from the Memory Pack the BIOS stays in town. Translating and verifying it needs the cartridge game (not in the collection) and its own English patch first. |
| BS Zelda no Densetsu - Dai-3-wa (`bs_bs_zelda_no_densetsu_dai_3_wa`) | done (ours) | `tr_bs_zelda_no_densetsu_dai_3_wa`, BPS `station/translation-patches/bs_zelda_dai_3_wa_restella` (5.2 KB). Translated independently from the Japanese: all 56 in-game messages (our bold 8x8 capitals over kana tiles), inventory labels and the ZELDA TIME plate. The SoundLink narration was audio, not ROM text (not covered). Real-BIOS checked: first message, inventory, HUD, walking out onto the overworld. Notes in `tools/translate/projects/bs_bs_zelda_no_densetsu_dai_3_wa/NOTES.md`. |
| Konae-chan no Dokidoki Penguin Kazoku (`bs_konae_chan_no_dokidoki_penguin_kazoku`) | done (ours) | `tr_bs_konae_chan_no_dokidoki_penguin_kazoku`, BPS `station/translation-patches/bs_konae_chan_restella` (15.7 KB, only our tiles/maps/sprite list). Title logo, pause tally, stage results, today's results panel (sprites: glyphs + sprite list found with `probe -oam`/`-trace`), Continue/Quit bar and the St.GIGA postcard redrawn in English. Real-BIOS checked on every screen; airs in World. Notes in `tools/translate/projects/bs_konae_chan_no_dokidoki_penguin_kazoku/NOTES.md`. |
| Special Tee Shot (`bs_special_tee_shot`) | checked, not changed | Title, menus (1 PLAYER STROKE, MEMBERS LIST, NEW MEMBER, ERASE, RANKING) and the score card (PLAYER, TOTAL, SIGN HERE, CLR/OK, ERASE/WRITE) are English in the real BIOS; the scripted pad could not confirm the signature (OK does not accept the joypad, probably mouse input), so no hole was played and `languages` stays `ja`. |
| Mario Paint BS Ban, Yuushou Naizou Ban (`bs_mario_paint_*`) | blocked | The game needs the SNES Mouse past its title screen; probe drives only the joypad. |
| Super Famicom Wars BS Ban, BS Fuurai no Shiren, Firemen, other "to translate" titles | not started | Ranked list below. Super Famicom Wars: Optiroc's cartridge source is the base (no Super Famicom Wars cartridge dump in the user's collection to diff against). |
| Wild Guns, Ikari no Yousai (`bs_wild_guns`, `bs_ikari_no_yousai`) | done: already English, catalog `languages: [en]` | Real-BIOS runs (2026-12-23): Wild Guns title, SELECT PLAYER, GOOD LUCK!, first stage under control, GAME OVER, CONTINUE? 1P/2P START; Ikari no Yousai title, first area under control, HUD and the map window ("NO DATA"): all English (only the logos carry a katakana/kanji subtitle). Not played to the end. Both air in World as English titles. |
| Dr. Mario, F-Zero, BS F-Zero Grand Prix 2 Practice, Super E.D.F., Super Bomber Man 2, Darius Force (`bs_dr_mario`, `bs_f_zero`, `bs_bs_f_zero_grand_prix_2_practice`, `bs_super_e_d_f`, `bs_super_bomber_man_2`, `bs_darius_force`) | done: already English, catalog `languages: [en]` | Real-BIOS runs (2026-12-24, 24,000 frames each, `tools/translate/TRIAGE.md`): title, menus, play, pause, GAME OVER/CONTINUE/YOU LOST/RANKED OUT/GIVE UP?, options (Darius Force) all English, no garbage. No patch. |
| Kid Klown no Crazy Chase (`bs_kid_klown_no_crazy_chase`) | done (ours) | `tr_bs_kid_klown_no_crazy_chase`, BPS `station/translation-patches/bs_kid_klown_restella` (6.5 KB). Intro (5 pages) and ending story in English, our 5x9 font two letters per 16x16 cell, LZSS streams rebuilt. Real-BIOS checked through the intro into stage 1; ending rendered offline only. Airs in World. Notes in `tools/translate/projects/bs_kid_klown_no_crazy_chase/NOTES.md`. |
| Wario no Mori - Futatabi (`bs_wario_no_mori_futatabi`) | partial (ours) | `tr_bs_wario_no_mori_futatabi`, BPS `station/translation-patches/bs_wario_restella` (12.8 KB). All text of the game's text routines in English (lessons, bubbles, rules, practice steps, names, ending, event/save messages): one-byte renderers, our 8x8 glyphs in both font streams, the game's compression rebuilt. Graphic menu labels still Japanese. Real-BIOS checked through all lessons, VS COM and Round Attack. Airs in World. Notes in `tools/translate/projects/bs_wario_no_mori_futatabi/NOTES.md`. |
| Pico Pico Pirates (`bs_pico_pico_pirates`) | not checked | Did not start from the Memory Pack with the default recipe. |
| SoundLink titles (Shin Onigashima, Satella Walker 2, Sound Journal, ...) | deferred | Need the lost broadcast voice/audio. |
| BS Fire Emblem Akaneia Senki 1-4, BS Zelda Ancient Stone Tablets 1-4 | end of the queue (user decision) | Existing fan translations need the author's permission (Darrman, Fire Emblem) or would embed unprovable data (Zelda MSU-1). When we do them we translate independently from the Japanese originals and never copy or consult those fan translations' English text. |

Queue order (user decision, 2026-12-23): famous titles and missing chapters first, then simple, then complex, then
language-independent titles; SoundLink deferred; the two titles above last. After each finished translation (`tr_*`
wired and boot-verified) run `uv run restella generate`, `validate`, pytest, and commit the re-derived
`station/schedules/world/*.json` with it, so World airs it at once.

## Sources

Searched on 2026-12-23. romhacking.net (translations, read through the Wayback Machine because the live site shows a
bot check), romhack.ing (its successor database), Romhack Plaza, CDRomance, Retro Replay, Game Translate,
Project Satellaview (project.satellaview.org, LuigiBlood), Satellablog (superfamicom.org), the English Satellaview
Wiki, GitHub (Krokodyl, MoonlightAegis, LuigiBlood/Translate, PeterLemon/SNES, Optiroc), the
videogame-archive/romhack-archive database (its Satellaview rows are the titles already linked plus BS Zelda) and the
LaunchBox "Nintendo Satellaview Organised & Functional Games List" (2025). Every hash in the yml is copied from the
patch page; `match` was computed by us against `station/catalog/*.json` (SHA-1, CRC32, MD5, SHA-256).

To add a patch: append an entry to `patches` (move its ids out of `untranslated`), fill `checked` with the day you read
the page, run `uv run restella validate`.
