# Space Invaders - The Original Game: reStella View English translation

- Author(s): reStella View contributors (our own work).
- Licence: MIT, the repository licence (`LICENSE` at the repository root).
- Source: `tools/translate/projects/bs_space_invaders_the_original_game/build.py` (+ `tools/translate/gfxlabel.py`).

What it changes: the menus, which the game keeps as pre-drawn tile graphics (title menu, game select, versus match
length, versus player panels, options). Each label is redrawn in English with the game's own 8x8 arcade font and its
map cells are rewritten; the arcade screens were already in English. The BS header checksum is recomputed.

The BPS holds only the bytes we changed (new tiles drawn from the English text, map words, checksum): source reads
everywhere else, no original game data. Input: the catalog dump `bs_space_invaders_the_original_game` (sha256
`a7ce2926...`); output sha256 `3f3f11b1a9eb42b57b5b3e4d211a23fbe3f49e08097e0c393429a924a763d802`. No ROM, no
pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `Space Invaders - The Original Game (reStella English).bps` | 4307 | `98477f183acd56772fe91b9977d1376dac4bb7fde8b27065a544890d74107b09` |
