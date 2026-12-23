# BS Tantei Club - Yuki ni Kieta Kako - Kouhen (`bs_bs_tantei_club_yuki_ni_kieta_kako_kouhen`)

Status: **done another way**: `tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen` uses a BPS derived from the author's
pre-patched Kouhen (supplied by the user; `station/translation-patches/bs_tantei_club_kouhen_moonlightaegis_derived`).
The notes below explain why the author's part 3 BPS itself cannot be retargeted by a small fix; the port plan is only
needed if a pure-translation patch on the rerun is ever wanted.

## Facts (checked 2026-12-23 on the user's dump)

- Catalog dump = No-Intro "Kouhen (Japan) (1998-6-22) (SoundLink)", CRC32 `b5fd446d` (the 1998 **rerun**).
  MoonlightAegis' part 3 BPS was made on "Kouhen (Japan) (Premiere) (1997-2-24) (SoundLink)", CRC32 `834055a7`
  (No-Intro, SHA-1 `d61bfb81...`). They are different broadcasts, not two dumps of one file.
- The BPS uses only SourceRead + TargetRead (965,525 bytes kept from the source, 83,051 written). Applied leniently to
  the rerun: the timer bypass in bank 0 (`0xEE54-0xF02E`, identical in all three parts) applies cleanly; the header
  checksum it writes is the premiere's, so the BIOS gives Error 09 until `bs_checksum.py` fixes it (`0x8F07`).
- With the checksum fixed, the program loads, reaches the in-game clock screen and drops back to the BIOS. The rerun
  with ONLY the bank-0 bypass (no text) runs (Japanese intro, scenery, the first narration), so the bypass is fine and
  the breakage is in the text banks: bisecting by region, `0x20000-0x2FFFF` alone breaks it.
- Why: the rerun lays the script out differently. The premiere's script at `0x2004B` sits at `0x3A96B` in the rerun
  (same bytecode, e.g. `18 BB 62 C4 01 FF FF 18 EF 62 C4`), bank 0 is episode code whose data tables moved (the
  English text calls `19 xx xx C0` entry points shifted by `+0x87` in the rerun near `$C0:7B2E`), and 3-byte script
  pointers (`$C2-$C8`) differ throughout. The English blocks are laid out for the premiere's pointers.

## Review of the derived BPS's new data (2026-12-23)

Question: do the derived patch's 35,868 TargetRead bytes carry original first-broadcast (premiere) data? Method
(scratch script, rerun dump + both BPS): apply the derived BPS and the author's Part 3 BPS with a command trace and
compare the target offsets written by TargetRead. 32,804 of the 35,868 bytes sit at offsets the author's own BPS
writes (translator data, 83,051 bytes in that BPS). The other **3,064 bytes (8.5%)** are premiere bytes that the
author's BPS copies unchanged from the premiere and that our rerun lacks: 769 separate runs, the longest 45 bytes,
mostly 16-bit pointer tables in bank 0 (`0x7A33-0x7AA1`), script pointers (`0x2E0A0`) and scattered tile-data
differences in `0x38000-0x39FFF`. Verdict: a small amount (0.3% of the ROM, no block of game data), so the derived
patch stays; replacing it with a relocated port of the author's BPS (plan below) would remove these 3 KB.

## Port plan

1. Tokenise the script bytecode (opcode lengths from the interpreter in bank 0; `0x19` = call with 3-byte pointer,
   `0x0E nn 00`, `0x0B`, `0x0C nn 00`, `0x18 ptr3 nn FF FF`, `0x10 nn 00 00` seen so far).
2. Align the premiere English stream with the rerun Japanese stream command by command (non-text commands are
   identical apart from pointers), keep the rerun's pointers for everything outside the rewritten text, map the
   English strings onto the rerun's text slots, relocate into free space, fix pointers.
3. Reinsert, fix checksum, boot-check (timer bypass + intro + first investigation), BPS from the rerun, credit
   MoonlightAegis' translation in the LICENSE-NOTICE, `tr_bs_tantei_club_yuki_ni_kieta_kako_kouhen`.
