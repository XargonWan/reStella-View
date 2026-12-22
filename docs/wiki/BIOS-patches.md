# BIOS patches

The clients can fix text that an English BS-X BIOS dump still shows in Japanese. The fix is a tiny IPS patch that
holds **only English text written by this project**, applied **in memory** to the copy of the user's own BIOS the
client boots (`BS-X Town.sfc` in the town cache). The user's `BS-X.bin` is never written, and no BIOS data is in the
repository.

## Rules

- A patch applies only when the BIOS's SHA-256 equals its `target_sha256`, the patch file matches `patch_sha256` and
  the result matches `result_sha256`. Any other BIOS boots unchanged.
- Patch payloads are our text only (printable ASCII plus `0x00`), checked by tests in Go and Python; `scripts/check_no_roms.py`
  (CI) fails on any tracked `.ips` over 4 KiB.
- Settings toggle, default **on**: Go client Settings "BIOS TEXT FIXES" (config `no_bios_patches`), Python launcher
  Settings checkbox "BIOS text fixes" (config `bios_patches`). The change takes effect the next time the town is entered.
- Canonical files: `station/bios-patches/` (`patches.json` + `.ips`). Copies the clients ship:
  `client/internal/biospatch/patches/` (embedded) and `launcher/restella_launcher/bios_patches/`; tests fail when a
  copy differs from the canonical files.
- Code: Go `internal/biospatch` (`ApplyIPS`, `Apply`), `town.BootBIOS` (used by `PrepareBroadcastWith` and the live
  swap); Python `bios_patch.py` (`apply_ips`, `apply`), used by `cmd_town`.

## bsx-en-drmfree-viewnow

| | |
|---|---|
| Target | BS-X (En) (DRM-Free), SHA-256 `35a2a8620c63019bde530c24603431e851185248a93d1b92e23fb5f8c869a88e` |
| Result | `a9f32dab3f705097c60e3dc16b6851ff4e3caa92b869263f79325ef9e6a1705d` |
| Patch | 141 bytes, three records: `0x42C48` (LoROM `$88:AC48`, 46 bytes), `0x448F3` and `0x44982` (36 bytes each); 118 bytes at most change |
| Generator | `tools/bios-patches/make_bsx_en_viewnow.py` (reads no BIOS) |

**What it fixes.** After a download inside a building (Receive program? -> Yes -> download), the translated BIOS asked
`すぐにご覧になりますか？` with `はい / いいえ` ("View it now?" Yes / No): the fan translation missed this one string.

**Where it lives.** A Shift-JIS string in the BIOS script at `0x42C48`, terminated by `0x00` at `0x42C76`. The
translation's own dialogs in the same bank are plain ASCII with literal escape text: e.g. at `0x42A0F`
`Receive program?  \n\n\x04Yes\x12No ` (the characters `\`, `n`, `\`, `x`, `0`, `4` ... are in the ROM; `\x04` and `\x12`
place the two choices). Our string uses the same encoding: `View it now?\n\n\x04Yes\x12No` (29 bytes), then `0x00`
up to the original 46 bytes. Padding with spaces (as the translation does elsewhere) was tried first: the trailing spaces
wrapped and pushed the Yes/No line half out of the box, so the string ends early instead.

**Verified with the real BIOS** (`client/cmd/probe`, real RetroXR snes9x core, 22 December 2026): Transfer Device into
the Stadium, receive BS F-Zero Grand Prix 2. Without the patch the dialog shows the Japanese text; through the Go client
path (`town.PrepareBroadcastWith`, unpatched `BS-X.bin` in the system folder) it shows "View it now?" with Yes / No,
both choices work: Yes -> "Now loading program..." -> the F-Zero title screen (no Error 09), No -> back to the town.
The Python launcher's `town` command writes a content copy with the result hash and leaves `BS-X.bin` unchanged.
Probe recipe (fresh named save, `-poke 1990:s962=1`): A every 120 to 1500, `2000:X/8,2150:RIGHT/8,2300:A/8,2700:UP/30,3000:A/8`,
A at 3500, 3900, 4300, 4700, 5100, 5500 (dialog on screen from ~7500), then A (Yes) or RIGHT + A (No).

**Second fix in the same patch: Dr. Hiroshi's item descriptions.** Bought Sprint Shoes showed `?????` as their
description in the shop and in the inventory (Y, item list, Use/Drop). ROM items are records in the BIOS (name 20+1,
`0x79`, description 36+1, use message 70+1, price, one-use byte; lists in [Native economy research](Native-economy-research)).
A dump of all 17 ROM item records (Convenience Center 8, Beach House 3 baits, Sewerage 4, Dr. Hiroshi 2) shows English
descriptions in every record except **Sprint Shoes** (`$88:C8DD`) and **Soap Shoes** (`$88:C96C`): their description
is five `F0 43` placeholder characters followed by full-width spaces, which the translation's font draws as `?`. It is
not a broken pointer: the names and use messages beside it are translated, only the description was never filled in
(whether the Japanese original also showed a mystery `？？？？？` is unknown: no Japanese dump here). Our records
overwrite the description field (record + 22) with `Hold B to dash a while.` and `Keeps your feet fresh.` (plain ASCII
like the other descriptions), ended with `0x00` up to 36 bytes; the BIOS's own terminator at +36 stays. Both are at most
25 columns so they stay on one line in the shop box beside the mugshot (25 columns, wraps) and in the inventory box.

Verified with the real BIOS (probe through the Go client path, 22 December 2026; save with 5000G, `-npcs 6 -shop
"npc:6:Lab Notes=100" -poke 3250:19AE=1` as in Native-economy-research, Otakuman recipe, then `3600:DOWN,3750:UP` to show
both shop entries, buy the first, `B` x3, `5300:Y`): unpatched the shop and the inventory show `?????`; patched the shop
shows "Hold B to dash a while." / "Keeps your feet fresh." and the inventory (Sprint Shoes, Use/Drop) "Hold B to dash a
while.". The booted copy had the result hash above. The other 15 descriptions were read from the BIOS data only (the
building shops cannot be reached by scripted keys); the Bus Ticket description fills all 37 bytes with spaces and has
no terminator of its own (the next field's `0x00` ends it), not checked on screen.

## Other Japanese strings left in this BIOS (not patched)

A scan for Shift-JIS kana runs in the same dump found these; whether each is still reachable in the English BIOS (or was
replaced by a translated copy elsewhere) is **not verified in-game**:

| Offset | Text | Meaning |
|---|---|---|
| `0x08E58` | エラーが起きました / スタートボタンでメニューに戻ります | An error occurred / press Start to return to the menu |
| `0x104C5` | 建物の外に出る / サービスの表紙に戻る | Leave the building / back to the service cover |
| `0x42472` | ぅ・・・ / 入り口が見あたりません。 | Uh... / I can't find the entrance. |
| `0x42494` | 催し物の予定はありません。 | No events are scheduled. |
| `0x424AF` | ただいま休館中です。 | Closed at the moment. |
| `0x424C4`, `0x424D9` | カギがかかってます。 | It's locked. |
| `0x424EE` | ただいま使用できません。 | Can't be used right now. |
| `0x45322`, `0x45429` | …で使ってね。 / 海岸で使ってね。 | Use it at … / use it at the beach. |

(The rest of the scan is the staff credits and the name-entry kana table, which are not dialog.) The town's own
"closed at the moment" door text shows in English in probe runs, so some of these are probably dead copies; each needs a
probe screenshot before a patch.
