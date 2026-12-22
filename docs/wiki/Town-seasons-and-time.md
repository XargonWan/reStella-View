# Town seasons and time of day

What decides how the BS-X town looks (snow, autumn leaves, day/night), measured in the real BIOS, and what
reStella View sends.

## The town-status setup word

The Town Status channel carries a 16-bit setup word: bits 0-11 = fountain (month 1-12), bits 12-15 = season, one bit
each, SatellaWave numbering `1 << (season - 1) << 12`:

| season value | bit | SatellaWave label | Real BIOS (probe screenshot) |
|---|---|---|---|
| 0 (no bit) | - | Default | spring look (green grass, flowers): identical to 1 |
| 1 | 12 | Spring | green grass, flowers |
| 2 | 13 | Summer | brighter green, yellow-green trees |
| 3 | 14 | Autumn | ochre/brown ground and trees |
| 4 | 15 | Winter | **snow**: white ground, snowy trees |

Our Go and Python exporters already wrote exactly SatellaWave's bits. Method: `client/cmd/probe -season N` (test
flag) on a saved game, 22 December 2026 12:00 JST, screenshot on the town map after loading; one run per value, every
other input equal. Values 0 and 1 gave byte-identical frames, 2/3/4 each differed.

## The bug: December was spring

The generator, the Go client and the Python launcher all computed `season = 1 + month % 12 / 3`, which gives 1 (spring)
for December-February, 2 for March-May and so on: off by one season, so winter (4) never aired and the town never
snowed. Fixed rule (meteorological seasons):

| months | northern (Japan) | southern | tropical |
|---|---|---|---|
| Dec-Feb | winter (4) | summer (2) | spring (1) |
| Mar-May | spring (1) | autumn (3) | spring (1) |
| Jun-Aug | summer (2) | winter (4) | summer (2) |
| Sep-Nov | autumn (3) | spring (1) | summer (2) |

Verified after the fix: the unmodified client at 2026-12-22 shows snow for Japan and for World on a northern machine,
and the summer town for World with `TZ=Australia/Sydney`.

## Seasons per player (client side)

The schedule stays global; the season is chosen by each client when it builds the town (`station.CurrentTown`,
launcher `Station.current_town`), overriding the published value:

- **Japan schedule**: always Japan's seasons, by the JST month.
- **World schedule**: by the player's climate and local month. Setting `climate` = `auto` (default), `northern`,
  `southern`, `tropical`:
  - Go client: Settings > TOWN SEASONS button (cycles), config `climate`, env `RESTELLA_CLIMATE`.
  - Launcher: `--climate`, config `climate`, env `RESTELLA_CLIMATE`.
  - `auto` reads the OS timezone name locally (`$TZ`, else the `/etc/localtime` link) and looks it up in a rough
    table (`station/season.go`, `launcher/restella_launcher/season.py`, kept identical): e.g. `Australia/*`,
    `Pacific/Auckland`, `America/Sao_Paulo`, `America/Argentina/*`, `Africa/Johannesburg` = southern;
    `Pacific/Honolulu`, `Asia/Singapore`, `Asia/Bangkok`, `America/Panama`, `Africa/Nairobi`, `Indian/*` = tropical;
    anything else (or an unknown zone: Windows and Android give no IANA name here) = northern. Use the setting there.
- **Tropical** never shows winter or autumn: summer Jun-Nov, spring Dec-May. This alternation is our editorial choice
  (no original rule existed; the original service was Japan only).

**Privacy**: no geolocation, no network lookup; the climate never leaves the device and is not part of any request.

The generator publishes the northern value (Japan) in the schedule files for reference; clients do not rely on it.

## Day and night: the BIOS does not change the town palette

Tested with fixed residents (`-npcs 63`, so NPC changes do not hide palette changes), same save, frame 2250 on the town
map:

| what varied | values | result |
|---|---|---|
| Broadcast time (`-at`: directory, windows, residents) | 02:00, 06:00, 12:00, 18:00, 22:00 JST | byte-identical frames (without `-npcs` only the scheduled residents differed) |
| Core clock (Snes9x BS-X satellite time is the host `localtime`, set with `TZ`) | local 02, 06, 12, 18, 22 | byte-identical |
| APU setup bits | 0-3 | byte-identical |
| Radio setup bits | 0-3 | byte-identical |

So in this BIOS the town map has no day/night palette driven by the clock, by the time channel, or by the APU/radio
setup bits; the only map colour change is the season. Nothing to implement. Not tested: the remaining unused bytes
of the town status (always 0 in SatellaWave), and indoor scenes.
