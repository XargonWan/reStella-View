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

- **Mr. Money お金おじさん** gives 500, 1000 and 5000G (SRAM flags `$0970-$0972`; SRAM map,
  project.satellaview.org NPC list). He appears only when the broadcast's town status raises his
  flag. **Verified in the real BIOS (probe, December 2026):** town-status flags **56 / 57 / 58**
  (SatellaWave NPC checklist index, same bit layout as our exporter's `TownNPC`) each show him
  walking the street east of the start; talking to him says "There, 500G for you!" and adds
  500 / 1000 / 5000G, then sets `$0970` / `$0971` / `$0972` to 1 (frame trace: money first, flag 7
  frames later). With all three raised, the first conversation paid 500G (further
  conversations not tried). The flag is **not one-shot
  forever**: as soon as a town status arrives that does not raise that flag, the BIOS clears its
  byte (seen at frame ~830 of the next session), and the next time the flag is raised he pays
  again (5500 -> 6000 on a copy). A session that raises the same flag again does not pay twice.
  So the schedule, not the save, decides how often he pays. Recipe (with a save, schedule NPC 6
  near the start): A every 120 to 1900, `2600:RIGHT/1300`, `3950:DOWN/60`, A every 15 frames.
- **Fisher Take 釣りたけさん** at the pond pays for caught fish (NPC list; Satellaview+ FAQ "sell fish
  to a man next to the pond"). Needs a Fishing Rod (3000G). His town-status flag is **46**
  (SatellaWave checklist). What the BIOS code says (static reading of the user's BIOS, December 2026;
  details in [Fisher Take in the BIOS](#fisher-take-in-the-bios)): he pays **500G**, **1000G** or
  **10000G** per fish (by the order of the texts the 10000G line goes with the biggest fish, which breaks the rod), refuses a player
  without a rod, and his conversation state is WRAM `$126A`, cleared whenever a town status lacks
  flag 46 (like Mr. Money). He was still not seen on screen: see the section below.
- Red Ball flag `$0973`: meaning unknown.

### 3. Score events paid real prizes, not GIGA (sourced)

ja.wikipedia "サテラビュー": event and SoundLink games showed an encrypted password with the score;
players sent it to St.GIGA by postcard or fax, results were read in a magazine programme, and the
best players got certificates, Memory Packs or telephone cards (also watches, pens). Chrono
Compendium and Giant Bomb say the same for quizzes. There is no source that score uploads
credited in-town GIGA. The password encodings are unknown.

### 4. Unknowns

Amounts paid by each game (Mario: score x 1000, verified with a poked score; Monopoly: prize tables
decoded, prize screen not reached); whether more titles credit G (bank-relative code, compressed code,
titles not in the local set); Fisher Take's location and prices. (How ROM items were put on sale is now traced: see the items
page.) (The BIOS accepted a
game-written balance in a second session: see the verification runs.)

## Feasibility per mechanism

| # | Mechanism | Native? | Protocol needed | Save risk | BIOS testing needed | Verdict |
|---|---|---|---|---|---|---|
| A | Games paying GIGA (finding 1) | yes, the game's own code | none: air the title through the town (`bsx_rom`/SoundLink path), the core must map BS-X SRAM while the game runs | low: the game writes the BIOS's own format incl. checksum; only risk is a core that does not save SRAM after a game | play one title, compare money before/after with `inspect_bsx_sram.py`, reload | **feasible now**, test first |
| B | Mr. Money | yes | town status NPC flag on the scheduled day (SatellaWave `npc_flags`, already exported) | none (BIOS writes it) | find the flag bit, talk to him, check +500G and `$0970` | **verified** (flags 56/57/58); scheduled once a week per amount (event table), verified via the real town export |
| C | Fishing + Fisher Take | yes | his NPC flag; a Convenience Center shop folder (building 8, >= 1 broadcast item) sells the ROM rod | none | buy rod, fish, sell | **feasible after shops**; rod sale traced in the BIOS (items page), not yet bought in a run |
| D | Score passwords to prizes | historical, off-line | custom: client-side password decoder + leaderboard | none if only displayed | decode passwords (encoding unknown) | **research**; any GIGA payout would be custom |
| E | Client bridge crediting GIGA | no | client writes SRAM `$001E` + checksum + backup | high: corrupt save, Error on boot; forbidden in production by current rules | full checksum model of banks `$10-$12` | **not planned**; only as an explicit, opt-in, labelled-custom experiment on copies |
| F | Broadcast "gift" by script expansion | maybe | SatellaWave script expansion bytes | unknown | needs a decoded historical script | **research only**, no invented bytecode |

A static, global broadcast cannot pay one player: everything native (A, B, C) is per-save because
the BIOS or the game does the writing. That is the reason A-C are the core of the plan.

## Verification runs in the real BIOS (December 2026)

All runs: `client/cmd/probe` with the real BIOS `BS-X (En) (DRM-Free).bin` (SHA-256
`35a2a862...a88e`), core retroxr-snes9x v0.15.0 (`1.63 dd3c80a`), on disposable copies of a pack
and SRAM made by a first probe session (player "AAA", 5000G). Money is read with `-watch` (frame
and value whenever `$001E` or `$0970-$0973` changes) and compared with `scripts/inspect_bsx_sram.py`.
Download and launch are scripted through the home menu (*Receive Program*, then *Load Stored
Data*); `-athome` lists SoundLink files there too. Key recipe with an existing save, the
programme first in the list: A every 120 frames to 5000, UP at 5100-5400, A every 60 to 6000,
`6400:DOWN/8,6500:DOWN/8,6600:A/8` (Receive Program), `6800:A/8,7000:A/8` (select, confirm
overwrite), download done by ~9900, `10200:A/8` (back), `10600:A/8,10900:A/8,11200:A/8` (Load
Stored Data, pick, run). SoundLink games read the host clock: run probe under `TZ=` set to a
fixed offset to choose the minute.

| Title | What ran | Result | Status |
|---|---|---|---|
| BS Super Mario USA Power Challenge 1 (SoundLink) | download, launch, play to the end of the broadcast | The game ends from the **clock**: it reads the broadcast minute into `$7F:FFFF` (the core takes it from the host local time) and at minute >= 53 (`0x35`) shows the end screen and runs the payout routine `$80:A64B`: money += `$195C` x 1000, clamp, both banks, checksum. With the scripted play the score `$195C` was 0, so it paid 0G. With the score set to 7 by `-poke` just before the end, the game itself credited **+7000G** (5000 -> 12000); a second session booted into the town with no error and kept 12000G. | **credit path verified** (amount = in-game score x 1000); a real non-zero score by play is not verified (not retried in the December 22 session: no scripted route earns points) |
| Monopoly 2 BS Red Cup | download, launch, ~15 min of scripted play | The game **took 1000G** at the start of the cup (5000 -> 4000, written by the game, frame 16934). The credit code (`CLC; ADC $0169`) was not reached: the scripted player went bankrupt in a mortgage menu. | debit verified, **credit not verified** |

Monopoly prize, decoded from the ROM (Red Cup, not run; December 2026 trace): money changes go
through `$81:FADA` (credit) and `$81:FB19` (debit), both called with A = player index and acting only
for player 0 (the BS-X owner); the amount is in `$0169`. Three amount tables are read by index:
`$81:FA6C` -> 500, 500, 1000, 2500, 5000, 5000G; `$81:FA87` -> 5000, 5000, 10000, 25000, 50000,
50000G; `$81:FAA2` -> 1000, 1000, 2000, 5000, 10000, 10000G. The prize is paid at `$86:8D17`: index
= byte table `$86:8CA4` (`ff ff 00 01 02 03 04 05`) at `$0599`; if the result byte `$016D` is 0 the
amount comes from `$81:FA87`, if it is 1 from `$81:FAA2`, if it is 2 or more nothing is paid. Which
table set the observed 1000G fee, what `$0599` and the results 0/1 mean (likely 1st/2nd place) is
not verified, so the net gain of a cup is unknown. Five other callers of `$81:FADA` in bank `$87`
only call it with a non-zero value, so it returns at once (no credit). A played or poked run to the
prize screen was not done (no scripted route through a whole cup was found).

Consequences:
- A SoundLink game pays only when the host clock passes minute 53 of the hour while it runs.
  reStella airs them in 10-60 min windows at arbitrary minutes and the BIOS does not enforce the
  window, so a player who starts one at :20 and plays to :53 is paid. To make the payout reachable
  inside the aired window, SoundLink payers should air in windows that contain minute 53 (an
  editorial schedule rule; not implemented).
- Monopoly charges a fee, so it is not a net "earn" until its prize is seen.
- No catalog flag was added: the manifest schema is closed and owned by the protocol, and only
  the Mario credit path (not a played score) is verified. Proposed field: `pays_giga` with the
  evidence above.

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
Status: **scheduled and verified through the real town export** (December 2026). The event table
`town.Events`/`EVENTS` lets the clients raise 46/56/57/58 without a folder; the generator places each
Mr. Money amount once a week in one 2-hour block (rule in Original-town-story.md). Probe runs with the
World W52 schedule from `build/site` (no `-npcs`/`-flags`, chained `-srm/-keep` copies, `-watch`):
- 12-25 08:30 UTC (block with 56): +500G (5000 -> 5500), `$0970` = 1 at frame 4172.
- same block, next session (09:10): no payment, `$0970` stays 1.
- 10:30 (no Mr. Money): `$0970` cleared at frame 832, no money change.
- 12-23 02:30 (block with 58): +5000G (5500 -> 10500), `$0972` = 1.
- 12-26 06:30 (block with 57, guide MIO): the scripted walk did not reach him (no payment in 6 walk
  variants); with the same flags but Otakuman as guide (`-npcs 6,36,24,33,57`) the same walk got +1000G.
  The walk recipe depends on the guide near the start, not on the schedule.
Fisher Take is scheduled but still not seen in town (three more walks north/east of the start, then the pond
walks and the BIOS reading in [Fisher Take in the BIOS](#fisher-take-in-the-bios)).

### Phase 4 - shops (depends on the items page)
Broadcast-item experiment done and the ROM sale mechanism traced (December 2026, items page): ROM
items appear by themselves in a shop folder exported for their seller (Convenience Center 8, Beach
House 6, Sewerage 20, Dr. Hiroshi NPC 1). Next: export those seller folders with one **custom**
text-only souvenir each (a building shop with 0 items opens nothing); proposal on the items page.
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

## Fisher Take in the BIOS

Static reading of the user's BS-X BIOS (LoROM addresses; tiny disassembler in scratch) plus probe runs.

- Flag test: `$81:A8B2` takes a person id in A and tests its bit in the town-status copy at `$7E:A226`
  (`AND $7EA226,X` with the bit table at `$81:A8D5`); carry set = raised. The live flags land at WRAM `$9A48`
  (flag 46 = `$9A4C` bit 6, verified with `-flags 46 -dump`: only `$9A4C`, `$A22B`, `$A32B` change).
- `$81:A828` runs after each town status: `LDA #$002E; JSL $81A8B2; BCS +; clear low byte of $126A`. So without
  flag 46 his state byte is reset, with it the byte is kept. The script callback at `$93:E86A` sets bit 0 of
  `$126A` (`ORA #$0001`) after his conversation step; script data near `$93:E51A` also reads `$126A` with mask 2 (meaning not traced).
- His texts at `$93:E6CF`..`$93:E845` (English BIOS):
  - "You there! I'll buy the fish you'll [catch] in this pond"
  - "You there! You can't go fishing without a fishing [rod]" (no rod)
  - "That's too bad! It got away"
  - "Oh! You caught a really good one! Let me buy it right now!"
  - "Wow! You really caught the biggest one! Your fishing rod broke, but I'll buy it."
  - "All right! You got 500G!" / "All right! You got 1000G!" / "All right! You got 10000G!"
  The rod (3000G, Convenience Center ROM item) is lost on the 10000G fish (net +7000G on that catch); the text does
  not say that the 500G/1000G catches break it.
- Where: "in this pond" = the pond east of Bagpotamia Temple (pier, benches). Probe runs: Transfer Device to the
  temple (`-poke 1990:s962=1`, `2000:X`, `UP` x3, `RIGHT`, `A`), then walking to the pier, along its north and
  south shore, at ten times of day (12-21 19:30 to 12-22 17:30 UTC), each run once with and once without
  `-flags 46`: the screenshots are **identical**, and the WRAM diff at the pier holds no new object. Either he
  stands outside the part of the shore reached (the pier blocks the way east), or a condition not found yet
  (season, time channel, an item) keeps him off. Position and spawn condition stay unverified; prices and
  behaviour above come from the BIOS text and code, not from a conversation.
