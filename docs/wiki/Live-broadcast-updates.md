# Live broadcast updates (no reset)

Status: implemented in the Go client (`client/internal/livetown`, `client/internal/ui/live.go`). The core needs no change.

## Evidence (real BS-X BIOS, RetroXR snes9x core, `client/cmd/liveswap`)

`liveswap` builds town A (2026-12-22 10:00 UTC: Kirby no Omochabako, Super Volley II) and town B (16:00 UTC: Dr. Mario,
Super Volley II, plus the non-home Spriggan), boots A, opens *Receive Program* from the home menu, then at frame 7400
renames the broadcast folder away and town B's folder into its place, without a reset.

| Run | After the swap | Receive Program list |
| --- | --- | --- |
| B at revision 2, player stays in the home menu (out and back into the list, up to ~70 s) | no directory read | A (unchanged) |
| B at revision 2, player walks out into town and back home | core opens `BSX0126-0.bin` (directory) again, from B | **B** (Dr. Mario 17:00) |
| B at the SAME revision as A, same walk | core opens B's directory again | A (unchanged) |
| `livetown.Swap` (the client's code path) at frame 7400, same walk | revision 2 exported and exchanged | **B** (Dr. Mario 17:00) |

The first three runs use `liveswap -raw -rev2 N` (two plain renames); the last is the default mode.

`strace -e openat,renameat` of the second run: the directory channel was opened at boot and again 0.4 s after the swap,
when the player left the home; the town-status channel `BSX0125-0.bin` is reopened all the time; the channel map
`BSX0124` and `BSX0120` only at boot.

What this shows:

- **Core**: `S9xBSXSetStream1/2` (bsx.c) build the path `BSX<LCI>-<n>.bin` from the load directory and `rfopen` it on
  every new request. Nothing is cached in the core, so replaced files are picked up at the next request.
- **BIOS**: it reads the directory again when the player enters the town, and keeps its cached list when the
  directory revision is the one it already holds. A new list therefore needs a new revision (the client always
  advances it), and the player sees it after walking out of the home and back in, not inside the open menu.
- The channel map is read only at boot: the swap keeps the same LCIs for the fixed channels (welcome, town,
  directory), which `bsx.NextLCI` already guarantees.

## How the client does it

When the schedule key (`broadcastKey`) of the running town differs from the one exported:

1. `town.Build` with the current schedule; a fingerprint (the broadcast without its revision) is compared to the
   `.generation` marker of the running folder: same broadcast = nothing is written.
2. Export the next generation into `cache/town.next` with the next revision (`cache/town-revision`, shared with
   `town.PrepareBroadcast`; never the revision the folder already holds) plus the BIOS copy and the marker.
3. A programme never gets an LCI the running generation used for different data (it is moved to a fresh LCI), and the
   running generation's programmes the new one drops are hard-linked into it, unlisted, for one generation: a download
   that started before the swap keeps reading fragments of the same data, never a mix of two programmes.
4. Exchange the folders: one `renameat2(RENAME_EXCHANGE)` on Linux/Android, so the core never sees a missing or mixed
   folder; elsewhere two renames (for an instant the folder is missing: the core finds no file and the BIOS retries,
   never a mix). On Windows the rename fails while the core holds a broadcast file open: the old generation stays and
   the client says "Reset to refresh".
5. The BS-X RECEIVER panel shows the new list and a message tells the player to walk out to town and back home.

A failed update is not retried for the same schedule; Reset (two presses) still rebuilds everything and stays the fallback.

## Verified / not verified

- Verified with the real BIOS: core re-reads swapped files; BIOS takes the new directory only with a new revision and
  after a town re-entry (`liveswap` runs above).
- Verified with the real BIOS through `livetown.Swap` itself (last row of the table).
- Verified by tests: `livetown` (whole generation replaced, no stale file, no LCI reused for other data, the dropped
  programme carried over, revision advanced and never repeated, a failed export leaves the running generation intact) and `ui` (running town gets the next generation once).
- Not verified: the full client loop end to end with the real BIOS (the swap is triggered by the schedule clock);
  a real download running across the swap (the carry-over is designed for it and unit-tested, not run
  with the BIOS); Windows behaviour (expected: falls back
  to Reset); buildings walked into by hand rather than the home list.
