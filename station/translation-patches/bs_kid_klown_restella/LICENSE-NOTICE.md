# Kid Klown no Crazy Chase: reStella View English translation

- Author(s): reStella View contributors (our own work; machine translation by reStella View (AI), unreviewed).
- Licence: MIT, the repository licence (`LICENSE` at the repository root).
- Source: `tools/translate/projects/bs_kid_klown_no_crazy_chase/build.py`.

What it changes: Whole patch is ours: the five-page intro story and the ending story, rewritten in English with our own 5x9 font drawn two letters per 16x16 cell (the game's font has kana only); text maps and font recompressed with the game's LZSS.

The BPS holds only the bytes we changed (our text, our glyphs and the data rebuilt from them, pointers, checksum):
source reads everywhere else, no original game data. Input: the catalog dump `bs_kid_klown_no_crazy_chase` (sha256 `fa4e1f40...`);
output sha256 `a06e09f0b50e6856d034eccfd2e6a20ac537bb89f6ccd0d01354a4403237409a`. No ROM, no pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `Kid Klown no Crazy Chase (reStella English).bps` | 6633 | `8517f49fcceb1f55ffff49a30c9c286ff0f2b7fa24e600aca7d1a0d2049b7293` |
