# reStella View wiki

**Bringing the stars back on air.** One station. One sky. One community.

reStella View is an open source, serverless revival of the Satellaview broadcast for the SNES: one global station, one shared UTC schedule, content prepared locally by every client.
This wiki is the technical documentation. The user-facing overview is the [README](https://github.com/XargonWan/reStella-View#readme) and the [website](https://xargonwan.github.io/reStella-View/).

| Page | What it covers |
|---|---|
| [Status](Status) | what is original, verified, editorial or unverified, feature by feature |
| [Architecture](Architecture) | components, data flow, design decisions, privacy and safety model |
| [Protocol](Protocol) | the public HTTP/JSON API (v1), resources, client rules |
| [Data formats](Data-formats) | `station.json`, manifests, schedules, events, seasonal rules |
| [Scheduler](Scheduler) | how the weekly schedule is generated (determinism, slots, dayparts, series, seasons) |
| [Station data and contributing](Station-data-and-contributing) | adding content and events, validation, pull requests |
| [SatellaWave and the BS-X town](SatellaWave) | configuring the town broadcast, SatellaWave interoperability, what is and is not supported |
| [Build your own client](Build-your-own-client) | step-by-step guide and a runnable reference client |
| [Standalone client](Standalone-client) | the Go client (Windows, Linux, Android): layout, config, updates, Android notes |
| [Launcher CLI](Launcher-CLI) | `restella-launcher`, JSON mode and exit codes for RetroXR / RetroDECK |
| [Releases and CI](Releases-and-CI) | pipelines, automatic versioning, signing, the update mechanism |
| [Copyright policy](Copyright-policy) | what is never distributed and how that is enforced |

## Ground rules in one paragraph
There is a single station and a single schedule. Everything the service publishes is static JSON on GitHub Pages. ROMs, BIOS files, Memory Packs and emulator cores are **never** distributed:
the client matches the files you own by SHA-256, entirely offline from the station's point of view, and never uploads anything about your files.

## Status
Working: scheduler (World / Japan variants), protocol v1, website, Python launcher, standalone Go client (Linux tested; Windows built and unit-tested in CI; Android built, not tried on a device), in-app updates, native BS-X town reception (programmes listed, downloaded and run).
The feature-by-feature matrix, separating original behaviour, verified reStella work, editorial choices, unverified research and known limitations, is on [Status](Status).
