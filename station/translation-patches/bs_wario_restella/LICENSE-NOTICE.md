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
`6f85fab8706f970b3f5bcd0fb2da6604092b2a46caafac4c09f4f70c13c9bedc`. No ROM, no pre-patched ROM is here.

| file | bytes | sha256 |
|---|---|---|
| `Wario no Mori - Futatabi (reStella English).bps` | 19957 | `30042da96a59e34cb98419106c0b4d0511c35885759b658d742acd1b72c5afc4` |
