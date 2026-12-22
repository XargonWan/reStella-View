# Historical basis: buildings, pacing and daily layout

reStella View models the original service where it is documented and says so where it is an editorial choice.

## Sources
* Satellaview basics ("サテラビュー基本情報"), god-bird.net, compiled from *Famimaga* 1995-98 (incl. the supplement
  *Super Famicom Hōsō Kanzen Guide*), *Famitsu*, *Famicom Tsūshin*, Mainichi Shimbun listings.
* *Famicom Tsūshin*, 27 June 1995, p. 137 (building descriptions as transcribed on that page).
* SatellaWave building and character lists (LuigiBlood/sat_wave, MIT) and Project Satellaview's BS-X town map.
* Wikipedia, *Satellaview* and *List of Satellaview broadcasts* (which titles were magazines, data broadcasts, SoundLink, originals).
* Local notes in `satellaview-history` were *not* used as evidence (several unsourced claims).

## Buildings (BS-X town) and what they did
| Building | Documented role (1995 guide) | Slot id |
|---|---|---|
| Broadcast Station (放送局) | St.GIGA itself | `broadcast_station` |
| News Wall (かべ新聞社) | town news and information | `news_wall` |
| Game Factory (ゲーム工場) | broadcast of *Tamori no Picross* lessons | `game_factory` |
| Stadium (競技場) | sports-game tournaments | `stadium` |
| Game Museum (ゲーム博物館) | "everything about games" | `game_museum` |
| Event Plaza (イベント広場) | periodic events; new buildings appeared for events | `event_plaza` |
| Robot Tower (ロボットビル) | aired *Sunday Bakabon*; timetables: Jigsaw Kids, Waiwai Kids | `robot_tower` |
| Bagpotamia Temple, Police Box, Calculator Building, Department Store, Girls School, Abacus Building, Tofu Hall, Burger Shop, Private House | see [Town buildings](wiki/Town-buildings.md) (1995-97 timetables) | one slot each |
| Celebrity House, My House, Telephone Booth, Train Station, Troublesome Tree, Onion Fountain; item shops Beach House, Convenience Center, Sewerage | NPC/story/flavour or shops | not used |

Assigning an individual title to a building is **editorial** (rules in `scripts/import_romset.py`): magazines to the News Wall,
SoundLink games to the Broadcast Station (tournaments to the Stadium), puzzle and creation games to the Game Factory, sports games to the Stadium,
classic Super Famicom titles and data packs to the Game Museum, seasonal specials to the Event Plaza. The sources do not record which exact title sat in which building, except where the 1995-97 daily timetables name it: those
placements override the importer rule through `station/buildings.yml` (see docs/wiki/Town-buildings.md).

## Pacing we copy
* A day: data broadcast 12:00-16:00 and 19:00-26:00 JST; audio block 16:00-19:00 JST (the *Super Famicom Hour*). JST = UTC+9, so in UTC:
  data 03:00-07:00 and 10:00-17:00, audio 07:00-10:00. We stay 24/7 (project requirement): outside these hours the same carousel repeats.
* Data slots (from 17 July 1995): **30-minute units = 20 minutes of game + 10 minutes of magazine**. Earlier layouts were 3x20 min (April 1995) and 50+10 min (from 5 June 1995).
  Therefore games/data are 20 min, magazines and data packs 10 min.
* **SoundLink games** ran in a fixed one-hour window, same time for everybody, one episode a week for 4 weeks (e.g. *BS Zelda*, *Inishie no Sekiban*); from
  September 1995 nearly daily. Layout from March 1996: audio-linked hours 17-19 JST (and 25-26 JST), only 18-19 JST live, the others reruns. We use exactly that:
  `soundlink` (09:00-10:00 UTC, live) and two encore windows (08:00-09:00 and 16:00-17:00 UTC), plus a `radio` hour (07:00-08:00 UTC).
  SoundLink content is exclusive to those windows and nothing else airs in them.
* Data broadcasts were a **carousel**: the sample Thursday of May 1995 repeats the same three games (Picross, Wario no Mori, Jigsaw) every hour; hence the short repeat gap (2-3 h) for data items.
* Series: episodes ("Dai-N-shuu/wa") ran weekly. Our rule keeps the user's progression requirement: consecutive parts across the following weeks, one part per day in the same SoundLink window.

## Not modelled / simplifications
Shops and items, per-user state, contests with prizes, the original radio programmes, the March 1997 (18-20 JST) and March 1998 (18-19 JST only) window changes,
and the original off-air hours. Individual broadcast dates of 1995-1999 are not replayed; the anniversary event uses a pool of titles.
