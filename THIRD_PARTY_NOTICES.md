# Third-party notices

## Runtime / build dependencies (scheduler)

| Package | License |
|---|---|
| PyYAML | MIT |
| jsonschema (+ referencing, rpds-py, attrs) | MIT |
| pytest (dev only) | MIT |

Run `uv pip list` / `uv export` to regenerate the inventory; an SBOM step is planned (see docs/decisions/0003).

## Planned: Snes9x (Libretro core)

Snes9x is **not** bundled and **not** a dependency of the code in this repository yet. Its license
(`LICENSE` in libretro/snes9x, checked 2026-12-19) is a custom license that grants use, copying and
distribution *for non-commercial purposes only* and states commercial rights are never given. It is
therefore neither GPL nor OSI-open-source. The client will load the core dynamically as a separate,
user-installed component and will not relicense it. Any redistribution of core binaries must follow
that license text. See docs/decisions/0002-snes9x-core-license.md.
