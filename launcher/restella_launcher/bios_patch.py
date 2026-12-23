"""In-memory BIOS text fixes: the project's small IPS patches (bios_patches/, a copy of station/bios-patches/).

A patch is applied only when the BIOS's SHA-256 equals its target_sha256 and the result equals result_sha256; the
user's own file is never written, only the copy booted as content. Same rules as the Go client's biospatch package.
"""
from __future__ import annotations

import hashlib
import json
from importlib import resources


class IPSError(ValueError):
    pass


def apply_ips(data: bytes, ips: bytes) -> bytes:
    """Return a patched copy of data (plain IPS: records, RLE records, optional truncation size after EOF)."""
    if len(ips) < 8 or ips[:5] != b"PATCH":
        raise IPSError("not an IPS patch")
    out = bytearray(data)
    i = 5
    while True:
        if i + 3 > len(ips):
            raise IPSError("IPS patch ends without EOF")
        if ips[i:i + 3] == b"EOF":
            i += 3
            break
        if i + 5 > len(ips):
            raise IPSError("truncated IPS record")
        off = int.from_bytes(ips[i:i + 3], "big")
        n = int.from_bytes(ips[i + 3:i + 5], "big")
        i += 5
        if n == 0:
            if i + 3 > len(ips):
                raise IPSError("truncated IPS RLE record")
            chunk = ips[i + 2:i + 3] * int.from_bytes(ips[i:i + 2], "big")
            i += 3
        else:
            if i + n > len(ips):
                raise IPSError("truncated IPS record data")
            chunk = ips[i:i + n]
            i += n
        if off + len(chunk) > len(out):
            raise IPSError(f"IPS record at 0x{off:X} runs past the end of the file")
        out[off:off + len(chunk)] = chunk
    if len(ips) == i + 3:
        size = int.from_bytes(ips[i:i + 3], "big")
        if size <= len(out):
            del out[size:]
    return bytes(out)


def _files():
    return resources.files("restella_launcher").joinpath("bios_patches")


def manifest() -> list[dict]:
    return json.loads(_files().joinpath("patches.json").read_text(encoding="utf-8"))["patches"]


def _sha(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def apply(bios: bytes) -> tuple[bytes, list[str]]:
    """Patch bios with every patch whose target hash matches; returns (bytes to boot, ids applied)."""
    cur, applied = bios, []
    for p in manifest():
        if _sha(cur) != p["target_sha256"]:
            continue
        ips = _files().joinpath(p["file"]).read_bytes()
        if _sha(ips) != p["patch_sha256"]:
            continue
        try:
            out = apply_ips(cur, ips)
        except IPSError:
            continue
        if _sha(out) == p["result_sha256"]:
            cur, applied = out, applied + [p["id"]]
    return cur, applied


# --- Fan translations (bios_patches/fan-translations.json): third-party patches turning a Japanese BS-X BIOS into the
# English one. The patch is bundled (fan_patches/, from station/translation-patches with its licence notice); the
# download from the author's site stays as a fallback, every hash checked. Same rules as Go biospatch.Translate.

class TranslationError(RuntimeError):
    pass


def translations() -> list[dict]:
    return json.loads(_files().joinpath("fan-translations.json").read_text(encoding="utf-8"))["translations"]


def translation_for(sha: str) -> dict | None:
    return next((t for t in translations() if t["source_sha256"] == sha), None)


def translation_on(setting: str, variant: str | None) -> bool:
    """auto (or empty) = on for the World schedule, off for Japan; on / off are explicit."""
    if setting in ("on", "off"):
        return setting == "on"
    return variant == "world"


def bios_language(bios: dict | None, setting: str) -> str | None:
    """Language the BIOS speaks when booted: a Japanese one with a known fan translation counts as English unless the
    translation is off."""
    if not bios:
        return None
    if bios.get("language") == "ja" and setting != "off" and translation_for(bios.get("sha256", "")):
        return "en"
    return bios.get("language")


def fetch(url: str) -> bytes:
    import urllib.request
    with urllib.request.urlopen(url, timeout=30) as r:  # noqa: S310 (fixed https URL from our table)
        return r.read(8 << 20)


def _num(p: bytes, i: int) -> tuple[int, int]:
    r, s = 0, 1
    while True:
        if i >= len(p):
            raise TranslationError("truncated BPS number")
        x = p[i]; i += 1
        r += (x & 0x7F) * s
        if x & 0x80:
            return r, i
        s <<= 7; r += s


def apply_bps(src: bytes, p: bytes) -> bytes:
    """Apply a BPS patch (beat), checking its source, target and patch CRC32s."""
    import zlib
    if len(p) < 16 or p[:4] != b"BPS1":
        raise TranslationError("not a BPS patch")
    foot = len(p) - 12
    sc, tc, pc = (int.from_bytes(p[foot + k:foot + k + 4], "little") for k in (0, 4, 8))
    if zlib.crc32(p[:-4]) != pc:
        raise TranslationError("BPS patch is damaged")
    if zlib.crc32(src) != sc:
        raise TranslationError("BPS patch is for another file")
    ss, i = _num(p, 4); ts, i = _num(p, i); ms, i = _num(p, i)
    if ss != len(src) or ts > 64 << 20 or i + ms > foot:
        raise TranslationError("BPS header does not match")
    i += ms
    out = bytearray(ts); o = srel = trel = 0
    while i < foot:
        n, i = _num(p, i)
        a, ln = n & 3, (n >> 2) + 1
        if o + ln > ts:
            raise TranslationError("BPS writes past the target")
        if a == 0:
            if o + ln > len(src):
                raise TranslationError("BPS reads past the source")
            out[o:o + ln] = src[o:o + ln]
        elif a == 1:
            if i + ln > foot:
                raise TranslationError("truncated BPS data")
            out[o:o + ln] = p[i:i + ln]; i += ln
        else:
            d, i = _num(p, i)
            off = -(d >> 1) if d & 1 else d >> 1
            if a == 2:
                srel += off
                if srel < 0 or srel + ln > len(src):
                    raise TranslationError("BPS source copy out of range")
                out[o:o + ln] = src[srel:srel + ln]; srel += ln
            else:
                trel += off
                if trel < 0 or trel >= o:
                    raise TranslationError("BPS target copy out of range")
                for k in range(ln):  # may overlap
                    out[o + k] = out[trel]; trel += 1
        o += ln
    if o != ts or zlib.crc32(out) != tc:
        raise TranslationError("BPS result does not match the patch's target")
    return bytes(out)


def fix_checksum(rom: bytes) -> bytes:
    """Copy of a LoROM image with the SNES header checksum (0x7FDC complement, 0x7FDE sum) set to the real sum."""
    out = bytearray(rom)
    if len(out) < 0x8000:
        return bytes(out)
    out[0x7FDC:0x7FE0] = b"\xff\xff\x00\x00"
    s = sum(out) & 0xFFFF
    out[0x7FDC:0x7FE0] = (s ^ 0xFFFF).to_bytes(2, "little") + s.to_bytes(2, "little")
    return bytes(out)


def _patch_file(t: dict, cache: str) -> bytes:
    import io
    import os
    import zipfile
    from . import fan_patch
    bundled = fan_patch.get(t["patch_sha256"])   # kept in the repo (station/translation-patches), credited to the author
    if bundled:
        return bundled
    cached = os.path.join(cache, "fan-patches", t["patch_sha256"] + ".bps")
    try:
        b = open(cached, "rb").read()
        if _sha(b) == t["patch_sha256"]:
            return b
    except OSError:
        pass
    try:
        zb = fetch(t["url"])
    except OSError as exc:
        raise TranslationError(f"download failed: {exc}") from exc
    if _sha(zb) != t["archive_sha256"]:
        raise TranslationError("the downloaded patch archive has an unexpected hash")
    try:
        b = zipfile.ZipFile(io.BytesIO(zb)).read(t["member"])
    except (KeyError, zipfile.BadZipFile) as exc:
        raise TranslationError(f"{t['member']} not found in the archive") from exc
    if _sha(b) != t["patch_sha256"]:
        raise TranslationError("the patch inside the archive has an unexpected hash")
    try:
        os.makedirs(os.path.dirname(cached), exist_ok=True)
        open(cached + ".tmp", "wb").write(b)
        os.replace(cached + ".tmp", cached)
    except OSError:
        pass
    return b


def translate(bios: bytes, cache: str) -> tuple[bytes, dict | None, str | None]:
    """(bytes to boot, translation, error). On any failure or hash mismatch the original bios comes back with the
    reason; the caller boots it and tells the user."""
    t = translation_for(_sha(bios))
    if not t:
        return bios, None, "no fan translation is known for this BIOS"
    try:
        out = apply_bps(bios, _patch_file(t, cache))
        if _sha(out) != t["output_sha256"]:
            raise TranslationError("the translated BIOS has an unexpected hash")
        if t.get("checksum_fixed_sha256"):
            out = fix_checksum(out)
            if _sha(out) != t["checksum_fixed_sha256"]:
                raise TranslationError("the translated BIOS has an unexpected hash after the checksum fix")
    except TranslationError as exc:
        return bios, t, str(exc)
    return out, t, None
