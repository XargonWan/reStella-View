# Wario no Mori - Futatabi: reStella View English translation

- Author(s): reStella View contributors (our own work; machine translation by reStella View (AI), unreviewed).
- Licence: MIT, the repository licence (`LICENSE` at the repository root).
- Source: `tools/translate/projects/bs_wario_no_mori_futatabi/build.py` (script in `script.json`).

What it changes: all text drawn by the game's text routines (lesson menus, speech bubbles, lesson headers, rule
explanations, practice steps, opponent names, ending, event and save messages) rewritten in English. The bank-81 text
renderers read one byte per character through a new glyph table; the game's two font streams get our own 8x8 letters
(from our 5x9 font) with empty lower halves so the lesson boxes use 8-pixel lines; both streams are recompressed with
the game's own scheme. The kana glyphs no text uses any more are blanked.

The BPS holds only the bytes we changed (our text, our glyphs and tables, the font streams rebuilt from them, code
patches, pointers, checksum): source reads everywhere else. The rebuilt font streams still contain 26 original tiles
the game draws outside the text (the large lesson-menu digits and the cursor, about 0.8 KB before compression).
Input: the catalog dump `bs_wario_no_mori_futatabi` (sha256 `aa0335af...`); output sha256
`e972faa3aae1eb5efebb1b67c1708f672ff5d4256c606cb8fc02ca0485388b91`. No ROM, no pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `Wario no Mori - Futatabi (reStella English).bps` | 24989 | `b30360cb5d66a54aaea43b7ffa316d5440ef96de3d3b93d6d73634705a0f8cea` |
