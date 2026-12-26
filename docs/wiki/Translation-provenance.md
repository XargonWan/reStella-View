# Translation provenance

Where the English of every translated programme comes from, so that a player who meets a broken or odd screen knows
whose work it is and where to report it. The data lives in `station/translation-patches.yml` (fields `origin`,
`our_changes`, `verification`, `known_issues`) and in each `station/catalog/tr_*.json` (`translation_origin`); both are
optional in the schemas and checked by `restella validate` (a manifest's origin must agree with the patch it names).
The clients show it as one line: the Go client under the row in **Library**, the launcher in the detail pane
("English: reStella View machine translation (AI, unreviewed)", "English: patch by X", "English: patch by X, adapted by
reStella View").

## Origins

| origin | meaning |
|---|---|
| `restella` | **Our own translation: machine translation by reStella View (AI), unreviewed.** Made by reStella View's AI agents from the Japanese (no fan English consulted); no human translator has reviewed it. Mistakes in wording are expected: please report them. |
| `third_party` | The author's patch (or the user's translated ROM) exactly as published. reStella changed nothing. Problems in the text belong to the author's release. |
| `third_party_derived` | The author's work, re-targeted by us so it runs on our dump: a BPS derived from the author's pre-patched ROM, the author's cartridge patch with the BS header and checksum restored, or a port that skips a few records (Cu-On-Pa). The words are the author's; a crash or wrong screen may be ours. |
| `already_english` | The broadcast itself was in English (or the No-Intro dump is the English one); no patch. |

## How to report a problem

Open an issue at https://github.com/XargonWan/reStella-View/issues with:

1. the **title** as shown in the Library (and its `tr_*` id if you know it),
2. the **client version** (shown on the Home update button, e.g. "reStella View v0.x.y: up to date") and the schedule (World or Japan),
3. a **screenshot** of the broken screen, and what you did just before.

For `third_party` text problems we will forward the report to the author when we can; for `restella` and
`third_party_derived` problems the fix is ours.

## Translations on air
| title | origin | author / credits | what we changed | verification | known issues |
|---|---|---|---|---|---|
| Actraiser (English) (`tr_actraiser`) | third party, derived by reStella | Aeon Genesis, Ian Kelley | The author's cartridge patch applied to our BS dump, with the BS header bytes put back and the BS checksum recomputed; the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | - |
| Albert Odyssey (English) (`tr_albert_odyssey`) | third party, derived by reStella | krom (Peter Lemon) (base translation, contained byte for byte), unknown (completion; as found: CDRomance 'Albert Odyssey (English)') | BPS derived by reStella View from our dump to the circulating 'Albert Odyssey (English)' ROM (CDRomance), header and checksum made BS-valid. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Real-BIOS run of 35,000 frames (prologue to the church): English on every text box. | krom's partial translation completed by an UNKNOWN translator (as found); the whole game was not played through. |
| BS Fire Emblem - Akaneia Senki Hen - Akai Ryuu Kishi (English) (`tr_bs_fire_emblem_akaneia_senki_hen_akai_ryuu_kishi`) | third party (as published) | Darrman | None: the user's own translated ROM, matched by hash; reStella View does not distribute it. | Matched by hash. | Patch not bundled (the author asks for permission first): plays only if you have the translated ROM. |
| BS Fire Emblem - Akaneia Senki Hen - Hajimari no Toki (English) (`tr_bs_fire_emblem_akaneia_senki_hen_hajimari_no_toki`) | third party (as published) | Darrman | None: the user's own translated ROM, matched by hash; reStella View does not distribute it. | Matched by hash. | Patch not bundled (the author asks for permission first): plays only if you have the translated ROM. |
| BS Fire Emblem - Akaneia Senki Hen - Palace Kanraku (English) (`tr_bs_fire_emblem_akaneia_senki_hen_palace_kanraku`) | third party (as published) | Darrman | None: the user's own translated ROM, matched by hash; reStella View does not distribute it. | Matched by hash. | Patch not bundled (the author asks for permission first): plays only if you have the translated ROM. |
| BS Fire Emblem - Akaneia Senki Hen - Seigi no Touzokudan (English) (`tr_bs_fire_emblem_akaneia_senki_hen_seigi_no_touzokudan`) | third party (as published) | Darrman | None: the user's own translated ROM, matched by hash; reStella View does not distribute it. | Matched by hash. | Patch not bundled (the author asks for permission first): plays only if you have the translated ROM. |
| Kid Klown no Crazy Chase (English) (`tr_bs_kid_klown_no_crazy_chase`) | **reStella (machine translation by reStella View (AI), unreviewed)** | reStella View contributors | Whole patch is ours: the five-page intro story and the ending story, rewritten in English with our own 5x9 font drawn two letters per 16x16 cell (the game's font has kana only); text maps and font recompressed with the game's LZSS. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Real-BIOS run (probe Memory Pack boot): all intro pages in English with no garbage, title screen, stage 1 under control. The ending was decoded from the patched ROM and rendered offline, not reached in a run. | Machine translation by reStella View (AI), unreviewed by a human translator. The katakana subtitle under the title logo is graphics and stays Japanese; some lines have double spaces (font cell budget). Ending not seen in a real run. |
| Wario no Mori - Futatabi (English) (`tr_bs_wario_no_mori_futatabi`) | **reStella (machine translation by reStella View (AI), unreviewed)** | reStella View contributors | Whole patch is ours: every string of the game's text routines rewritten in English; one-byte text renderers with a new glyph table; our 8x8 letters in both font streams (8-pixel lines in the lesson boxes), recompressed with the game's scheme; event and save messages in the BIOS font as fullwidth letters. | Applies to our catalog dump and gives the published output hash. Real-BIOS run (probe Memory Pack boot): title, controls, game select, lesson menu bubble, all seven lessons (explanation and practice steps), VS COM bubble and match, event menu and Round Attack, with English text and no garbage. Ending, opponent names and the event/save messages (BIOS font) were not reached in a run; checked in the patched ROM only. | Machine translation by reStella View (AI), unreviewed by a human translator. Partial: some labels drawn as graphics stay Japanese (lesson buttons, difficulty, event buttons, controls and option pages, rules page, lesson footer, win/lose plates, HUD); the game-select labels and the eight title banners are English. Controller type B button letters assume type A (type B is greyed out in this build). Ending, names and event messages not seen in a real run. |
| Konae-chan's Thrilling Penguin Family (English) (`tr_bs_konae_chan_no_dokidoki_penguin_kazoku`) | **reStella (machine translation by reStella View (AI), unreviewed)** | reStella View contributors | Whole patch is ours: title logo, pause/stage tally, results panels, Continue/Quit bar and the St.GIGA postcard. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Real-BIOS run to the results panel, postcard and back to town. | Machine translation by reStella View (AI), unreviewed by a human translator. |
| BS Radical Dreamers - Le Tresor Interdit (English) (`tr_bs_radical_dreamers_le_tresor_interdit`) | third party, derived by reStella | Demiforce (Demi, translation and hacking), MO, Loek van Kooten, Datenshi, Akujin, Radical R, MSU-1 build: author not stated in the pack | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | The .msu/.pcm MSU-1 audio is not patchable and stays user-provided; without it the game plays with no music. The MSU-1 build's author is not named in the pack. |
| Space Invaders - The Original Game (English) (`tr_bs_space_invaders_the_original_game`) | **reStella (machine translation by reStella View (AI), unreviewed)** | reStella View contributors | Whole patch is ours: the menu labels (title, game select, versus, options) redrawn with the game's own 8x8 arcade font; the arcade screens were already English. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | Machine translation by reStella View (AI), unreviewed by a human translator. |
| BS Super Mario USA Power Challenge - Part 1 (English) (`tr_bs_super_mario_usa_power_challenge_part_1`) | third party, derived by reStella | Conn, Duke Serkol, pacnsacdave | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Menus only. Attribution from the file names: probable, not hash-confirmed against the release. |
| BS Super Mario USA Power Challenge - Part 2 (English) (`tr_bs_super_mario_usa_power_challenge_part_2`) | third party, derived by reStella | Conn, Duke Serkol, pacnsacdave | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Menus only. Attribution from the file names: probable, not hash-confirmed against the release. |
| BS Super Mario USA Power Challenge - Part 3 (English) (`tr_bs_super_mario_usa_power_challenge_part_3`) | third party, derived by reStella | Conn, Duke Serkol, pacnsacdave | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Menus only. Attribution from the file names: probable, not hash-confirmed against the release. |
| BS Super Mario USA Power Challenge - Part 4 (English) (`tr_bs_super_mario_usa_power_challenge_part_4`) | third party, derived by reStella | Conn, Duke Serkol, pacnsacdave | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Menus only. Attribution from the file names: probable, not hash-confirmed against the release. |
| BS Tantei Club - Yuki ni Kieta Kako - Chuuhen (English) (`tr_bs_tantei_club_yuki_ni_kieta_kako_chuuhen`) | third party (as published) | MoonlightAegis | None: the author's patch as published. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | SoundLink music and voice are not restored; the author says not every timed event was tested. The Part 3 BPS targets another dump: Kouhen airs through bs_tantei_club_kouhen_moonlightaegis_derived. |
| BS Tantei Club - Yuki ni Kieta Kako - Kouhen (English) (`tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen`) | third party, derived by reStella | MoonlightAegis | BPS derived by reStella View from our Kouhen dump to the author's pre-patched Kouhen (the author's Part 3 BPS targets another dump); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in the real English BS-X BIOS. | Same as the other parts: SoundLink audio not restored. |
| BS Tantei Club - Yuki ni Kieta Kako - Zenpen (English) (`tr_bs_tantei_club_yuki_ni_kieta_kako_zenpen`) | third party (as published) | MoonlightAegis | None: the author's patch as published. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | SoundLink music and voice are not restored; the author says not every timed event was tested. The Part 3 BPS targets another dump: Kouhen airs through bs_tantei_club_kouhen_moonlightaegis_derived. |
| BS Zelda - Ancient Stone Tablets 1 (English) (`tr_bs_zelda_ancient_stone_tablets_1`) | third party (as published) | BS Zelda AST team (David, Euclid, Duke Serkol, Beno), MSU-1 by Conn | None: the user's own translated MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Not bundled (game-data rule): plays only if you have the pack. |
| BS Zelda - Ancient Stone Tablets 2 (English) (`tr_bs_zelda_ancient_stone_tablets_2`) | third party (as published) | BS Zelda AST team (David, Euclid, Duke Serkol, Beno), MSU-1 by Conn | None: the user's own translated MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Not bundled (game-data rule): plays only if you have the pack. |
| BS Zelda - Ancient Stone Tablets 3 (English) (`tr_bs_zelda_ancient_stone_tablets_3`) | third party (as published) | BS Zelda AST team (David, Euclid, Duke Serkol, Beno), MSU-1 by Conn | None: the user's own translated MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Not bundled (game-data rule): plays only if you have the pack. |
| BS Zelda - Ancient Stone Tablets 4 (English) (`tr_bs_zelda_ancient_stone_tablets_4`) | third party (as published) | BS Zelda AST team (David, Euclid, Duke Serkol, Beno), MSU-1 by Conn | None: the user's own translated MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Not bundled (game-data rule): plays only if you have the pack. |
| BS Zelda no Densetsu - Dai-3-wa (English) (`tr_bs_zelda_no_densetsu_dai_3_wa`) | **reStella (machine translation by reStella View (AI), unreviewed)** | reStella View contributors | Whole patch is ours, from the Japanese (no fan English consulted): 56 messages, inventory labels and the ZELDA TIME plate, with our own capitals font. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | Machine translation by reStella View (AI), unreviewed by a human translator. The SoundLink narration was audio and is not covered. |
| BS Zelda no Densetsu - Map 1 (English) (`tr_bs_zelda_no_densetsu_map_1`) | third party (as published) | author not stated in the pack | None: the user's own English MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Credits unknown: if you made it, open an issue. |
| BS Zelda no Densetsu - Map 2 (English) (`tr_bs_zelda_no_densetsu_map_2`) | third party (as published) | author not stated in the pack | None: the user's own English MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Credits unknown: if you made it, open an issue. |
| Chrono Trigger - Music Library (English) (`tr_chrono_trigger_music_library`) | third party, derived by reStella | Terminus Traduction, Neo Mithrandil | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | - |
| Cu-On-Pa SFC (English) (`tr_cu_on_pa_sfc`) | third party, derived by reStella | Aeon Genesis, Gideon Zhi, Akujin | The author's cartridge IPS ported to the BS build: 532 of 540 records at offset -512; the 8 records that land on BS code or already-English strings are skipped (tools/translate/projects/bs_cu_on_pa_sfc/build.py). | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Real-BIOS run: title, mode menu, Practice tutorial and Lesson 1 in English. | Ported by us: screens not reached in the run (later lessons) are unchecked. |
| Dynami Tracer (English) (`tr_dynami_tracer`) | third party, derived by reStella | Krokodyl | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | - |
| F-Zero Deluxe (English) (`tr_f_zero_deluxe`) | third party (as published) | author not stated in the pack | None: the user's own MSU-1 pack, matched by hash; reStella View does not distribute it. | Matched by hash. | Credits unknown: if you made it, open an issue. |
| Kaizou Choujin Shubibinman Zero (English) (`tr_kaizou_choujin_shubibinman_zero`) | third party, derived by reStella | Svambo, Anonymousse | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | - |
| Koi wa Balance - Tatoeba K-kun no Tabou na Ichinichi Hen (English) (`tr_koi_wa_balance_tatoeba_k_kun_no_tabou_na_ichinichi_hen`) | third party, derived by reStella | Krokodyl | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | - |
| Lord Monarch (English) (`tr_lord_monarch`) | third party, derived by reStella | Gan | The author's cartridge patch applied to our BS dump, with the BS header bytes put back and the BS checksum recomputed; the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | - |
| Super Aleste (English) (`tr_super_aleste`) | third party, derived by reStella | tettsui77 | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Unfinished per romhacking.net: the ending stays Japanese. |
| Super Nazo Puyo - Rulue no Roux (English) (`tr_super_nazo_puyo_rulue_no_roux`) | third party, derived by reStella | Momochi | The author's cartridge patch applied to our BS dump, with the BS header bytes put back and the BS checksum recomputed; the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | - |
| Treasure Conflix (English) (`tr_treasure_conflix`) | third party, derived by reStella | Krokodyl | BPS derived by reStella View from our Japanese dump to the author's own translated ROM (tools/derive-patches); the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | - |
| Waiwai Check 3-21 Saihousou (English) (`tr_waiwai_check_3_21_saihousou_yuki_no_waiwai_kids_3_16_ban`) | third party (as published) | Krokodyl | None: the author's patch as published. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Krokodyl's 8-26 and 11-22 patches are kept but do not air: their Japanese dumps are not in the catalog. 11-15 exists only as a pre-patched ROM (not kept). |
| Wizardry V - Saika no Chuushin (English) (`tr_wizardry_v_saika_no_chuushin`) | third party, derived by reStella | darkmoon2321 | The author's cartridge patch applied to our BS dump, with the BS header bytes put back and the BS checksum recomputed; the author's text is unchanged. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | Menus only (switch/options screen); the game text was already switchable to English. |
| Yuki no Waiwai Kids 3-16 Ban (English) (`tr_yuki_no_waiwai_kids_3_16_ban`) | third party (as published) | Krokodyl | None: the author's patch as published. | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. | Krokodyl's 8-26 and 11-22 patches are kept but do not air: their Japanese dumps are not in the catalog. 11-15 exists only as a pre-patched ROM (not kept). |


## Other patches we know of (not on air)

Kept, excluded or cartridge-only patches from `station/translation-patches.yml` that no `tr_*` airs (full reasons there
and in [Translation patches](Translation-patches)).

| patch | targets | origin | author / credits | verification / status | known issues |
|---|---|---|---|---|---|
| `bs_golf_daisuki_ob_club_dynamic_designs` | `bs_golf_daisuki_o_b_club` | third party (as published) | Dynamic-Designs | Not applied: made on another dump and grows the ROM to 1.5 MiB; the real BIOS shows 'This Memory Pack has no stored data'. | Does not air: needs its own dump or a re-based patch. |
| `bs_sutte_hakkun_bs2_sl1me` | `bs_sutte_hakkun_bs_version_2_xxxx_10_08` | third party (as published) | sl1me | With the BS checksum recomputed the patched pack boots to the controls screen in the real BIOS; the translated save/load menu was not reached. | Menus only; not wired to a translation until the translated menu is seen (the game is already language-independent). |
| `konae_penguin_vervalkon` | `bs_konae_chan_no_dokidoki_penguin_kazoku` | third party (as published) | vervalkon, LuigiBlood | Not applied. | Excluded: no patch file. Konae-chan airs our own translation instead. |
| `bs_zelda_restoration_mottzilla` | `bs_bs_zelda_no_densetsu_dai_3_wa` | third party (as published) | MottZilla, Duke Serkol, Bumpus | Not applied. | Excluded by the game-data rule (restored broadcast data); its input dump is not in the catalog. |
| `sfc_actraiser_aeon_genesis` | `bs_actraiser` | third party (as published) | Aeon Genesis, Ian Kelley | Cartridge patch: on the BS dump it airs through bs_actraiser_aeon_genesis_derived. | Targets the cartridge. |
| `sfc_albert_odyssey_krom` | `bs_albert_odyssey` | third party (as published) | krom (Peter Lemon) | Cartridge patch: base of bs_albert_odyssey_krom_derived and contained in bs_albert_odyssey_unknown_derived. | Partial: town dialogue only for the first towns. |
| `sfc_chou_aniki_stardust_crusaders` | `bs_chou_aniki_bakuretsu_rantou_hen` | third party (as published) | Stardust Crusaders: Pennywise (hacking), Ryusui (translation), sharksnack (endings), FlashPV (graphics) | Not applied: the BPS checks for the 2 MiB cartridge; the BS file is a 1 MiB dump. | Kept for credit; cartridge only. |
| `sfc_dokapon_gaiden_krokodyl` | `bs_dokapon_gaiden_honoo_no_audition` | third party (as published) | Krokodyl | Not applied: cartridge patch, no BS dump of this title in the catalog matches. | Cartridge only. |
| `sfc_kessen_dokapon_iv_krokodyl` | `bs_kessen_dokapon_oukoku_iv_densetsu_no_yuusha_tachi` | third party (as published) | Krokodyl | Not applied: cartridge patch. | Cartridge only. |
| `sfc_super_ninja_kun_diogo_ribeiro` | `bs_super_ninja_kun` | third party (as published) | Diogo Ribeiro (4lorn) | Not applied. | Excluded: the author withdrew the patch. |
| `sfc_wizardry_v_darkmoon2321` | `bs_wizardry_v_saika_no_chuushin` | third party (as published) | darkmoon2321 | Cartridge patch: on the BS dump it airs through bs_wizardry_v_darkmoon2321_derived. | Menus only (the game already has an English text switch). |
| `sfc_super_nazo_puyo_momochi` | `bs_super_nazo_puyo_rulue_no_roux` | third party (as published) | Momochi | Cartridge patch: on the BS dump it airs through bs_super_nazo_puyo_momochi_derived. | Targets the cartridge. |
| `sfc_super_famicom_wars_optiroc` | `bs_super_famicom_wars_bs_ban_tsukinowa_jima` | third party (as published) | Optiroc, Sky Yoshi | Not applied: patch for the 2 MiB Nintendo Power game; the BS Ban is a 1 MiB slice. | Needs its own patch (multi-session). |
| `sfc_lord_monarch_gan` | `bs_lord_monarch` | third party (as published) | Gan | Cartridge patch: on the BS dump it airs through bs_lord_monarch_gan_derived. | Targets the cartridge. |
| `sfc_dragon_slayer_game_translate` | `bs_dragon_slayer_eiyuu_densetsu` | third party (as published) | Game Translate | Not applied. | Excluded: the official page forbids re-uploading. |
| `sfc_sutte_hakkun_raccoon_sam` | `bs_sutte_hakkun_98_fuyu_event_version`, `bs_sutte_hakkun_bs_version_2_xxxx_06_03`, `bs_sutte_hakkun_bs_version_2_xxxx_10_08`, `bs_sutte_hakkun_event_version` | third party (as published) | Raccoon Sam, Veal Gins | Reproduces the circulating 'Sutte Hakkun (EPv1.0)' on the 3 MiB cartridge; does not apply to the 1 MiB BS versions. | Cartridge only. |
| `sfc_cu_on_pa_aeon_genesis` | `bs_cu_on_pa_sfc` | third party (as published) | Aeon Genesis | Cartridge patch: on the BS dump it airs through bs_cu_on_pa_aeon_genesis_ported. | Targets the headered cartridge. |
| `sfc_triforce_of_the_gods_relocalization` | `bs_zelda_no_densetsu_kamigami_no_triforce` | third party (as published) | oldmanoftheSEA, Monolith Traveler | Not applied. | Not obtained: HTML patcher that needs the Japanese and US cartridges. |
| `bs_fire_emblem_akaneia_darrman` | `bs_bs_fire_emblem_akaneia_senki_hen_dai_1_wa_palace_kanraku`, `bs_bs_fire_emblem_akaneia_senki_hen_dai_2_wa_akai_ryuu_kishi`, `bs_bs_fire_emblem_akaneia_senki_hen_dai_3_wa_seigi_no_touzok`, `bs_bs_fire_emblem_akaneia_senki_hen_dai_4_wa_hajimari_no_tok` | third party (as published) | Darrman | The user's v1.01 ROMs are matched by hash. | Patch not bundled: the author's licence asks for permission first. |
| `bs_zelda_ast_msu1_conn` | `bs_bs_zelda_no_densetsu_inishie_no_sekiban_dai_1_wa`, `bs_bs_zelda_no_densetsu_inishie_no_sekiban_dai_2_wa`, `bs_bs_zelda_no_densetsu_inishie_no_sekiban_dai_3_wa`, `bs_bs_zelda_no_densetsu_inishie_no_sekiban_dai_4_wa` | third party (as published) | David, Euclid, Duke Serkol, Beno, Conn (MSU-1 hack) | The user's ROMs are matched by hash. | Excluded by the game-data rule (large new data). |
| `bs_albert_odyssey_krom_derived` | `bs_albert_odyssey` | third party, derived by reStella | krom (Peter Lemon) | Applies to our catalog dump and gives the published output hash with both the Go and the Python applier. Boots in English in the real BS-X BIOS (probe Memory Pack boot). | Kept for the record; Albert Odyssey airs bs_albert_odyssey_unknown_derived (more complete). |
| `bs_zelda_3rd_quest_english_patched` | `bs_bs_zelda_no_densetsu_dai_3_wa` | third party (as published) | not stated in the file (CDRomance download) | Not applied. | Excluded by the game-data rule (rebuilt 2 MiB ROM). |


## Already English (no patch)

| title | origin | author / credits | what we changed | verification | known issues |
|---|---|---|---|---|---|
| BS F-Zero Grand Prix 2 - Practice (`bs_bs_f_zero_grand_prix_2_practice`) | already English | - | none | ROM matched by hash | - |
| Darius Force (`bs_darius_force`) | already English | - | none | ROM matched by hash | - |
| Dezaemon BSX Version - BS-X Shooting (`bs_dezaemon_bsx_version_bs_x_shooting`) | already English | - | none | ROM matched by hash | - |
| Dr. Mario (`bs_dr_mario`) | already English | - | none | ROM matched by hash | - |
| F-Zero (`bs_f_zero`) | already English | - | none | ROM matched by hash | - |
| Ikari no Yousai (`bs_ikari_no_yousai`) | already English | - | none | ROM matched by hash | - |
| Lemmings (`bs_lemmings`) | already English | - | none | ROM matched by hash | - |
| Super Bomber Man (`bs_super_bomber_man`) | already English | - | none | ROM matched by hash | - |
| Super Bomber Man 2 (`bs_super_bomber_man_2`) | already English | - | none | ROM matched by hash | - |
| Super E.D.F. (`bs_super_e_d_f`) | already English | - | none | ROM matched by hash | - |
| Wild Guns (`bs_wild_guns`) | already English | - | none | ROM matched by hash | - |
| Yoshi no Panepon - BS Ban (En,Ja) (`bs_yoshi_no_panepon_bs_ban_en_ja`) | already English | - | none | ROM matched by hash | - |


**Special Tee Shot** (`bs_special_tee_shot`) is not counted as English: in a real-BIOS run its title, menus, members
list, scorecard and SIGN HERE screen were English, but the signature's OK could not be confirmed (pen not accepted by
the scripted input), so the whole round was not seen; it stays Japanese-only until a hand run confirms it.

## Known gaps

- **Albert Odyssey** airs a completion of krom's partial translation by an **unknown translator** (as found on
  CDRomance, 'Albert Odyssey (English)'); if you made it, open an issue so we can credit you.
- **Super Aleste**: the ending is still Japanese (unfinished release). **BS Super Mario USA**: menus only; the
  Conn/pacnsacdave attribution is from the file names, not hash-confirmed.
- **Wizardry V**: only the switch/options screen is patched (the game already had an English text mode).
- **BS Zelda MSU-1 packs, F-Zero Deluxe, BS Fire Emblem**: not bundled; they play only from the user's own files, and
  the MSU-1 packs name no author.
- All `restella` titles are unreviewed machine translations.

## Patch audit (2026-12-24)

Every `tr_*` with `patches` (25 manifests, 24 patch files) was rebuilt from the user's own Japanese dumps with both
appliers (Go `biospatch.ApplyBPS/ApplyIPS` on the embedded copy, Python `fan_patch.apply` on the launcher copy): all 25
give their `result_sha256`. Every referenced patch is in `station/translation-patches/`, `client/internal/fanpatch/patches/`
and `launcher/restella_launcher/fan_patches/`; the client copies hold nothing else (plus the BIOS patch). The 11
patch-less `tr_*` (BS Fire Emblem x4, BS Zelda MSU-1 x6, F-Zero Deluxe) are matched against the user's files by hash.

Every file the user supplied (`satella/ips`, `satella/satellaview`) is accounted for. Not applied, and why:

| file / patch | why not applied |
|---|---|
| BS Tantei Club Part 3 BPS (MoonlightAegis) | targets another Kouhen dump; Kouhen airs the BPS we derived from the author's pre-patched Kouhen |
| Albert Odyssey: krom's patch on the BS dump (`bs_albert_odyssey_krom_derived`) | superseded: the aired patch contains it and translates more |
| WaiWai Check 8-26 / 11-22 BPS (Krokodyl) | needs the Japanese 8-26 / 11-22 dumps, which we lack |
| WaiWai Check 11-15 (English).bs | pre-patched ROM only, and we lack its Japanese original |
| I Love Golf! O.B. Club IPS (Dynamic-Designs) | made on another dump and grows the ROM to 1.5 MiB: the BIOS shows "no stored data" |
| BS Suck and Blow 2 menu IPS (sl1me) | boots after a checksum fix, but its only change (save/load menu) was not reached in a run yet |
| ActRaiser, Lord Monarch, Wizardry V, Super Nazo Puyo, Cu-On-Pa, Albert Odyssey cartridge patches | applied through their derived/ported BS patches (on air); the cartridge files are kept for credit |
| Chou Aniki BPS/IPS/xdelta, Sutte Hakkun (Raccoon Sam), Super Famicom Wars (Optiroc), Dokapon Gaiden, Kessen Dokapon IV | cartridge-only (different ROM size/layout from the BS file) |
| Panel de Pon (Zuqkeo), Super Puyo Puyo Tsuu v1.1, Sutte Hakkun EPv1.0, Bounty Sword, Chaos Seed, Ihatovo Monogatari, Lord Monarch/Wizardry/Super Nazo Puyo/Albert Odyssey (English) .sfc | pre-patched cartridge ROMs: a BPS from our BS dumps would carry too much original data (or the title is not a broadcast); credited as bases only |
| BS Zelda 3rd Quest (English Patched), BS Zelda AST MSU-1 | too much original/restored data (game-data rule) |
| Satellaview Super Mario Bros. 2 (MSU-1) combo | a combined rebuilt ROM, not our per-week dumps |
| Super Ninja-kun (English) | withdrawn by the author |
| BS Fire Emblem (Darrman) | licence asks permission: the user's ROMs play, no patch is bundled |
| Chrono Trigger Character Zukan, SD Gundam G-Next, Ihatov Monogatari, Sutte Hakkun (Japan) | Japanese originals, no translation |
