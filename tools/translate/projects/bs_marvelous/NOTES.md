# BS Marvelous (8 courses: Camp Arnold / Time Athletic, Dai-1..4-shuu)

Catalog ids `bs_bs_marvelous_camp_arnold_course_dai_{1..4}_shuu`, `bs_bs_marvelous_time_athletic_course_dai_{1..4}_shuu`.
Status: **partial, not aired**. The menu labels are done and boot-checked; the dialogue script is not translated, so
no `tr_*` manifest exists yet (World must not air a title whose dialogue is still Japanese).

## Done: menu labels (`build.py`)

`build.py ROM OUT_ROM [--bps OUT.bps]` accepts any of the eight dumps (sha256 list in the script) and redraws, in
place, the pre-drawn labels of the BG3 2bpp label block (ROM `0x52000` = VRAM tile `0x200`, tile v at `0x50000 + v*16`
for v >= 0x200; identical position in all eight dumps) with our own 7-pixel font (`tools/translate/smallfont.py`):

| screen | Japanese | English | tiles |
|---|---|---|---|
| START status | 今日の成績 | TODAY'S / RESULTS | 0x240-0x246, 0x250-0x256 |
| START status | アイテム badge | ITEM | 0x220-0x222, 0x230-0x232 (+ tip 0x233 cleaned) |
| START status (Camp Arnold only) | カード badge | CARD | 0x200, 0x201, 0x22E, 0x210, 0x211, 0x23E |
| X menu (needs the transceiver) | 通信 / やめる / スタートへ | CALL / QUIT / RETURN | 0x249-0x24B, 0x204-0x206, 0x207-0x20B (+ row +0x10) |
| framed labels (screen not reached) | カード / アイテム | CARD / ITEM | 0x2E8-0x2EF, 0x2F8-0x2FF |

Same tile values, so no map changes; the BS checksum is recomputed. BPS size ~0.9 KB per course. Time Athletic has no
CARD badge (its tiles are blank; skipped).

Verification (real English BS-X BIOS, `boot_check.py`, 2026-12-23): all eight patched courses boot from the Memory
Pack and play; the START status screen shows only English on all eight; the X menu shows CALL / QUIT / RETURN on the
four Camp Arnold courses (Time Athletic gives no transceiver at the start, menu not reached). The framed CARD/ITEM
labels were not seen on screen.

Boot test note: the dumps are in broadcast form (block bitmap `FF FF FF FF` at `0x7FD0`): from `probe -pack` the BIOS
says "no stored data". For the test only, set `0x7FD0-0x7FD3` to the allocated-block bitmap (`FF 00 00 00` for 1 MiB)
as the BIOS does on download; never in the patch (clients send the broadcast form).

## Pending: the script (why this is not aired yet)

The dialogue is a real script, not voice only: about 98 KB at `0xC0000-0xD7F93` (LoROM `$98:8000`; location from
LuigiBlood's research notes, github.com/LuigiBlood/Translate `SNES/Marvelous/Camp Arnold/doc.txt`), 1-byte kana plus
2-byte kanji (`F4xx`, ...) with control codes (`[nl2]`, `[nl3]`, `[np]`, `[scl]`, `[en1]`, `[FE]..` choices). A
character table close to the SFC Marvelous one decodes most of it; a few kanji differ. A random 7-minute walk showed no
text box: the dialogue opens when talking to characters/objects.

What an English script needs: a Latin font in the text renderer (the box is laid out for 16 px kanji/kana cells, so a
variable-width font routine is needed to fit English), the full translation of the course scripts (the four Camp Arnold weeks carry a byte-identical script at
`0xC0000`; the Time Athletic weeks share almost none of it, their script is elsewhere and not yet located), pointer repointing, and a real-BIOS check of the dialogue boxes. Translate
from the Japanese only; LuigiBlood's notes are used for the script location, not for any English text.
