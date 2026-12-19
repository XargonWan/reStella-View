# 0002 - Snes9x core license

**Finding (2026-12-19, libretro/snes9x `LICENSE`).** Custom license: permission for non-commercial use and
distribution, "Under no circumstances will commercial rights be given"; commercial users must ask the
copyright holders. Not GPL.

**Decision.** Original reStella code is MIT. The Snes9x core is treated as a separate, user-supplied binary
loaded through the Libretro API; it is never linked into libreStella, never relicensed, and release artifacts
will not bundle it unless the license is re-checked at that time. Other cores can be added later via the manifest's
`core.id`.
