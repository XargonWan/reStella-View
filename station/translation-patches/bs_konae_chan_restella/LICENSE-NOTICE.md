# Konae-chan no Dokidoki Penguin Kazoku: reStella View English translation

- Author(s): reStella View contributors (our own work).
- Licence: MIT, the repository licence (`LICENSE` at the repository root).
- Source: `tools/translate/projects/bs_konae_chan_no_dokidoki_penguin_kazoku/build.py (+ tools/translate/bgpaint.py, boldfont.py, smallfont.py)`.

What it changes: the title logo (BG), the pause/stage tally sprite labels, the stage results 'PTS', the 'today's results' sprite panel (glyphs and its sprite list), the Continue/Quit bar and the St.GIGA postcard after Quit (address, form labels, score/password box), all redrawn in English. The BS header checksum is recomputed.

The BPS holds only the bytes we changed (glyphs drawn from the English text with reStella View's own fonts, maps,
sprite lists, checksum): source reads everywhere else, no original game data. Input: the catalog dump `bs_konae_chan_no_dokidoki_penguin_kazoku`
(sha256 `c0b0e30d...`); output sha256 `30c37b7d8fabe1f48a32249fc6d529d4afff6682555a81c6f926b727fba1f937`. No ROM, no pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `Konae-chan no Dokidoki Penguin Kazoku (reStella English).bps` | 15658 | `385b32945e62d23cab909b9bc76ee4d36e9b1503b8f5fb84cf8506f451ba82fe` |
