# Status: what is original, what is verified, what is ours

One page that every other page defers to. Columns:

- **Original**: what the 1995-2000 Satellaview / BS-X BIOS did (from the BIOS itself or from period sources).
- **reStella (verified)**: what reStella View implements and *how* it was checked. "Probe" = `client/cmd/probe`
  driving the real BS-X BIOS in the RetroXR snes9x core with scripted keys and screenshots; "by hand" = a person
  played it in the GUI; "goldens" = byte comparison against SatellaWave's own code.
- **Editorial / custom**: choices reStella made where no original data exists, or features that never existed.
- **Unverified / limitation**: research not confirmed, and known gaps.

If another page says more than this table, this table wins; please fix the other page.

| Feature | Original | reStella (verified) | Editorial / custom | Unverified / limitation |
|---|---|---|---|---|
| Native reception (BS-X town lists and receives broadcast files) | BIOS receives files from the satellite stream | `BSX*.bin` export (Python + Go, byte-identical to SatellaWave); buildings list programmes with windows; native games downloaded and run by hand | Only programmes on air *now* are exported (the BIOS does not enforce windows) | Destination 1 (PSRAM) "view now" failed in one probe session: unconfirmed ([PSRAM downloads](PSRAM-downloads)) |
| Program number 0 fix | BIOS never lists a file with program number 0 | Found and fixed via probe; exporters never allocate 0, SatellaWave import warns | - | - |
| Memory Pack repair | - | Core fix (`fix/bsx-memory-pack`, RetroXR/snes9x builds): pack persisted, download through any flash bank; download launch verified by hand. A pack without a valid header (Error 08) is set aside as `.corrupt-<time>` and a blank pack is used (client) | - | Clean download-close-reopen cycle not verified; Android core builds compiled only |
| Live broadcast update | BIOS re-reads the directory when the player walks back into town, only on a new revision | `livetown.Swap` verified with the real BIOS: leave a building to the town and back to see the new schedule ([Live broadcast updates](Live-broadcast-updates)) | - | Windows cannot rename the open stream file: falls back to Reset (likely the normal path there); full client loop and a download across the swap not verified |
| Extended Broadcast marker (standalone translations / MSU-1 games from a building) | Did not exist | Marker program verified end to end in probe ([Extended Broadcast](Extended-Broadcast)) | Whole feature is ours | GUI path not yet run by a person |
| Midnight window (`23:30~ 0:30`) | - | Listed and downloadable in the real BIOS list ([Midnight reception window](Midnight-reception-window)) | >= 24 h clipped to 23:59 | Stored programme's detail screen after the date change |
| NPC residents | BIOS raises people by town-status flags | Flags verified in probe; talking verified for Otakuman (6) and the cat (40) | Rosters, windows and lines are editorial reconstruction ([Original town story](Original-town-story)) | Historical schedules of residents unknown; ids 44/45 never raised |
| Mr. Money | Event person paying 500/1000/5000G | 500 and 5000G verified through the schedule (SRAM `$0970-2`); 1000G only with a forced flag | Weekly schedule (once each per week, 2 h blocks) is editorial | 1000G not seen through the schedule |
| Fisher Take (flag 46) | Event person | - | Scheduled as an event flag | Prices (500/1000/10000G) and rod rule read from the BIOS; not seen at the pond in probe runs: position unverified |
| GIGA from games | Some BS games credit GIGA to SRAM | Mario (SoundLink) credit verified only with a forced score ([GIGA feasibility](GIGA-earning-feasibility)) | The client never writes GIGA itself | Monopoly and other payers unverified |
| ROM shop | BIOS adds ROM items to shop folders by seller | Mechanism traced; Sprint Shoes purchase verified with a poked seller ([Native economy research](Native-economy-research)) | Shop contents/prices editorial | Broadcast items are RAM copies only; full shop catalogue unverified |
| Event Plaza | Periodic event buildings | Synthetic "reStella Fest" plaza verified in probe (enter, door, window) ([Event Plaza](Event-Plaza-upstream-plan)) | Art and event are ours (no Nintendo graphics) | >2 animation frames, Shift-JIS name, windows across days |
| SatellaWave import/export | - | Load/save byte-identical to SatellaWave's own code (goldens, headless harness); `sw-import` writes override events ([SatellaWave interoperability](SatellaWave-interoperability)) | Sidecar mapping is ours | SatellaWave Windows GUI not run; BIOS reception of imported edits; snapshot-only fields ([gaps](SatellaWave-gaps)) |
| Town seasons and day/night | Setup word bits 12-15 pick the season; only winter (4) snows | Each season value screenshotted in probe; snow on 22 December verified after fixing an off-by-one (December was spring); no day/night palette by clock, time channel or APU/radio bits ([Town seasons and time](Town-seasons-and-time)) | World season per player climate (auto from OS timezone, southern inverted, tropical never winter), decided locally | Zone table is rough; Windows/Android auto = northern (use the setting) |
| Ten new buildings + News Wall news stand | Buildings had their own roles in 1995-2000 | Folder texts shown in the real BIOS (Transfer Device map) ([Town buildings](Town-buildings)) | Roles of buildings without sources and the news stand fallback are editorial | News stand is a workaround until translated magazines exist |
| Schedule, variants (World / Japan), overrides | One Japanese timetable | Deterministic generator, tests, CI; an override changes only its own window in every variant | World rotation (8 h repeat, same UTC instant), English pool | English pool limited by available content |
| Satellite hardware emulation | Real satellite modem | - | - | Not implemented and not claimed |
