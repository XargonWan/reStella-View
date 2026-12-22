# Midnight reception window

A programme whose window crosses local midnight (e.g. 23:30-00:30 UTC+1) used to be exported "until 23:59". Both
exporters (Go `town.EndClock`, launcher `town.end_clock`) now write the real end clock time, so the BS-X shows
`23:30~ 0:30`. A window of 24 hours or more, which a clock time cannot express, is still clipped to 23:59.

## Real-BIOS evidence

`client/cmd/probe -town` with the real BS-X BIOS and the RetroXR Snes9x core, one folder with five files (same ROM,
start/end written raw), the home menu *Receive Program* list opened by scripted keys, host clock set with `TZ=` to
local 23:45 and to 00:15:

| File | Start-end bytes | Listed as |
|---|---|---|
| F1 | 20:00-21:00 | `20:00~21:00` |
| F2 | 23:30-0:30 (end earlier than start) | `23:30~ 0:30` |
| F3 | 23:30-23:59 (old clipping) | `23:30~23:59` |
| F4 | 23:30-24:30 (hour 24, "next-day" form) | `23:30~24:30` |
| F5 | 0:00-1:00 | `0:00~ 1:00` |

- All five are listed at 23:45 and at 00:15: the list is sorted by start time and nothing is hidden or rejected.
- F2 was selected at 23:45: "is TRANSMITTING", then "transmission is complete".
- The BIOS does not enforce the window (already known), so the encoding changes only what the player reads.

The `24:30` form (Japanese TV style) is also accepted; we chose the plain clock time because World players read
local times and 0:30 is what their clock shows. Month/day stay those of the start.

Not verified: how the stored programme's detail screen shows the window after the date changes.
