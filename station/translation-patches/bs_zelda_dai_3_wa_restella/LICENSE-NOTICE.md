# BS Zelda no Densetsu - Dai-3-wa: reStella View English translation

- Author(s): reStella View contributors (our own work, translated from the Japanese ROM text).
- Licence: MIT, the repository licence (`LICENSE` at the repository root).
- Source: `tools/translate/projects/bs_bs_zelda_no_densetsu_dai_3_wa/` (`build.py`, `script.en.yml`, `NOTES.md`),
  fonts `tools/translate/boldfont.py`, `smallfont.py`, `tinyfont.py` (all drawn by us).
- No existing fan translation was used or consulted (the MottZilla/BS Zelda restoration is excluded, see
  `station/translation-patches.yml`).

What it changes: every in-game message (56 boxes: old men, shops, hints), drawn with our own bold 8x8 capitals placed
over kana tiles of the game's font; the inventory labels (TRIFORCE, B BUTTON / ITEM) and the ZELDA TIME plate of the
HUD, redrawn in place. The SoundLink narration was broadcast audio and is not part of the ROM (not covered). The BS
header checksum is recomputed.

The BPS holds only the bytes we changed (our glyphs, the English message cells, one map word in each of the three
inventory map copies, the checksum): source reads everywhere else, no original game data. Input: the catalog dump
`bs_bs_zelda_no_densetsu_dai_3_wa` (sha256 `51202594...`); output sha256
`0404477f3e1bea7360f950d8336f7cf81313296a8fcd24ad191f87b7d2881454`. No ROM, no pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `BS Zelda no Densetsu - Dai-3-wa (reStella English).bps` | 5195 | `6f49a71270bd21b72668bdd5c392c777c57094f5d6b99dab95a14e8c1bf8c952` |
