# GIGA earning: feasibility study and plan

How BS-X players earned GIGA (ギガ, the town currency shown as `G`), what of it reStella can
reproduce with a static broadcast and a local client, and in which order. Shops and items are on
[Native economy research](Native-economy-research). Labels: **verified** (checked here, check named),
**sourced** (external, not checked), **unknown**, **custom** (a reStella extension, not historical).

## Findings

### 1. Games add GIGA themselves (verified by ROM bytes, not yet run)

A byte scan of the local Satellaview set (203 ROMs, 2026-12-21) for 65816 long loads/stores to the
BS-X money field (`AF/8F/BF/9F 1E-23 50 10|13`, i.e. `$10:501E-5023` and its backup in bank `$13`)
finds 10 ROMs (8 titles) that read and write the player's money directly:

| ROM | What the code does (disassembled around the hit) |
|---|---|
| BS Super Mario USA Power Challenge 1-4 (SoundLink) | multiplies a game value (`$195C`) by 1000 (`#$03E8`) and ADDS it to the 48-bit money, then clamps |
| Monopoly 2 BS Red Cup / Yellow Cup | adds a game value (`$0169`) to money, writes the main and backup banks |
| Casino Bar Mokuyoubi (BS) | loads money into game variables and stores it back to both banks (betting with your G) |
| BS Nichibutsu Mahjong Mahjong Taikai | copies money to the backup bank, clamps at the maximum |
| Satella Walker 2 (two episodes, SoundLink) | saves money to WRAM `$131F` and later writes it back |

Facts that follow from the bytes: money is a 48-bit little-endian binary integer; the cap is
`0x00E8D4A50FFF` = 999,999,999,999. The eight non-Satella-Walker ROMs also store to the checksum
words `$5002-$5005` in banks `$10`/`$13` (6 such stores each), so they appear to keep the save
consistent themselves. Which value is the reward (score, coins, rank) and when it is paid is
unknown until a run. Only the money field was scanned: games that award items or use 16-bit
(bank-relative) addressing are not found by this scan.

Sourced: Satellaview+ FAQ ("you can earn money from some games").

### 2. In-town NPC rewards (sourced, native)

- **Mr. Money お金おじさん** gives 500, 1000 and 5000G once each (SRAM one-shot flags `$0970-$0972`;
  SRAM map, project.satellaview.org NPC list). He appears only when the broadcast's town status
  enables his NPC.
- **Fisher Take 釣りたけさん** at the pond pays for caught fish (NPC list; Satellaview+ FAQ "sell fish
  to a man next to the pond"). Needs a Fishing Rod (3000G). Amounts unknown.
- Red Ball flag `$0973`: meaning unknown.

### 3. Score events paid real prizes, not GIGA (sourced)

ja.wikipedia "サテラビュー": event and SoundLink games showed an encrypted password with the score;
players sent it to St.GIGA by postcard or fax, results were read in a magazine programme, and the
best players got certificates, Memory Packs or telephone cards (also watches, pens). Chrono
Compendium and Giant Bomb say the same for quizzes. There is no source that score uploads
credited in-town GIGA. The password encodings are unknown.

### 4. Unknowns

Amounts paid by each game; whether more titles credit G (bank-relative code, compressed code,
titles not in the local set); Fisher Take's prices; how ROM items were put on sale; whether the
BIOS itself re-verifies the checksum on boot after a game wrote money.

## Feasibility per mechanism

| # | Mechanism | Native? | Protocol needed | Save risk | BIOS testing needed | Verdict |
|---|---|---|---|---|---|---|
| A | Games paying GIGA (finding 1) | yes, the game's own code | none: air the title through the town (`bsx_rom`/SoundLink path), the core must map BS-X SRAM while the game runs | low: the game writes the BIOS's own format incl. checksum; only risk is a core that does not save SRAM after a game | play one title, compare money before/after with `inspect_bsx_sram.py`, reload | **feasible now**, test first |
| B | Mr. Money | yes | town status NPC flag on the scheduled day (SatellaWave `npc_flags`, already exported) | none (BIOS writes it) | find the flag bit, talk to him, check +500G and `$0970` | **feasible**, needs flag id |
| C | Fishing + Fisher Take | yes | his NPC flag; a shop or ROM sale of the rod | none | buy rod (blocked on shops), fish, sell | **feasible after shops**; rod sale is unknown (see items page) |
| D | Score passwords to prizes | historical, off-line | custom: client-side password decoder + leaderboard | none if only displayed | decode passwords (encoding unknown) | **research**; any GIGA payout would be custom |
| E | Client bridge crediting GIGA | no | client writes SRAM `$001E` + checksum + backup | high: corrupt save, Error on boot; forbidden in production by current rules | full checksum model of banks `$10-$12` | **not planned**; only as an explicit, opt-in, labelled-custom experiment on copies |
| F | Broadcast "gift" by script expansion | maybe | SatellaWave script expansion bytes | unknown | needs a decoded historical script | **research only**, no invented bytecode |

A static, global broadcast cannot pay one player: everything native (A, B, C) is per-save because
the BIOS or the game does the writing. That is the reason A-C are the core of the plan.

## Plan

### Phase 1 - verify the native payers (no code)
On disposable copies (`probe -pack COPY`, a copy of the `.srm`): run BS Super Mario USA Power
Challenge 1 and Monopoly 2 BS through the town, finish one round, save, diff the SRAM.
Accept when: money rose by the amount the game shows, checksum and backup bank are consistent
(the BIOS boots without an error in a second session), and the run (BIOS SHA-256, core commit) is
recorded here.

### Phase 2 - make the payers visible
Tag the verified manifests with a catalog note ("pays GIGA"), sourced to the Phase 1 run; let the
scheduler air them as usual (no schedule logic change). Extend the scan to bank-relative stores and
the remaining titles; list every new hit here as "bytes only" until run.
Accept when: every tagged title has a recorded run; the published catalog validates.

### Phase 3 - Mr. Money and Fisher Take
Identify their NPC flag ids (SatellaWave NPC list + probe runs), add them to town days as documented
editorial choices (historical days unknown), with a cap so Mr. Money's three gifts are spread out.
Accept when: talking to him in a probe run sets `$0970` and adds 500G on a copy; the schedule
validates; the editorial choice is written in the NPC docs.

### Phase 4 - shops (depends on the items page)
Run the broadcast-item experiment; then publish one **custom** shop folder whose items are text-only
souvenirs, priced so that Phase 1-3 income can buy them. ROM items (rod, shoes) only after the sale
mechanism is traced.
Accept when: the acceptance criteria on the items page pass.

### Phase 5 - optional custom extensions (each needs a user decision)
- D: a password decoder and an off-line leaderboard page, display only (custom).
- E: no SRAM writes by the client unless the user explicitly asks; if ever done, opt-in, on a copy,
  with a full checksum model and a two-session persistence test.

## Not done in this study

No BIOS run was made; the ROM findings are static disassembly. Scan command (run on the local set,
never in CI): search each decompressed ROM for `[\x8f\x9f\xaf\xbf][\x1e-\x23]\x50[\x10\x13]`.

## Sources

- https://wiki.superfamicom.org/bs-x-sram-map
- https://project.satellaview.org/games/bsx-npcs.html
- https://satellaview-plus.com/faq.htm
- https://ja.wikipedia.org/wiki/サテラビュー (passwords, prizes, ギガ)
- https://chronocompendium.com/wiki/index.php/Satellaview ; https://giantbomb.com/satellaview/60-98
- god-bird.net, glitterberri.com/bs-x, the atwiki page and bsx.seesaa.net gave no usable text when checked (JS-only, 403 or no economy content).
