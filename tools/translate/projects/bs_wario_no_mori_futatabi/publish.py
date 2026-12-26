#!/usr/bin/env python3
"""Publish a rebuilt Wario no Mori patch: copy the BPS to its three places and replace the old output/patch hashes,
sizes and CRC in the catalog manifest, translation-patches.yml and the licence notice.

    publish.py PATCHED_ROM PATCH.bps
"""
import hashlib, json, os, re, sys, zlib

REPO = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", "..", ".."))
MAN = os.path.join(REPO, "station/catalog/tr_bs_wario_no_mori_futatabi.json")
YML = os.path.join(REPO, "station/translation-patches.yml")
DIR = os.path.join(REPO, "station/translation-patches/bs_wario_restella")
NOTICE = os.path.join(DIR, "LICENSE-NOTICE.md")
BPSNAME = "Wario no Mori - Futatabi (reStella English).bps"


def main():
    rom, bps = open(sys.argv[1], "rb").read(), open(sys.argv[2], "rb").read()
    out_sha, out_sha1, out_crc = hashlib.sha256(rom).hexdigest(), hashlib.sha1(rom).hexdigest(), f"{zlib.crc32(rom):08x}"
    p_sha = hashlib.sha256(bps).hexdigest()
    man = json.load(open(MAN))
    old_out, old_p = man["files"][0]["sha256"], man["patches"][0]["sha256"]
    old_crc, old_sha1 = man["files"][0]["crc32"], man["files"][0]["sha1"]
    old_size = os.path.getsize(os.path.join(DIR, BPSNAME))
    for path in (MAN, YML, NOTICE):
        s = open(path).read()
        s = s.replace(old_out, out_sha).replace(old_p, p_sha).replace(old_sha1, out_sha1).replace(old_crc, out_crc)
        if path == YML:
            s = re.sub(r'(- name: "%s"\n\s+format: bps\n\s+size: )%d' % (re.escape(BPSNAME), old_size),
                       r"\g<1>%d" % len(bps), s)
        if path == NOTICE:
            s = s.replace(f"| {old_size} |", f"| {len(bps)} |")
        open(path, "w").write(s)
    for d in ("client/internal/fanpatch/patches", "launcher/restella_launcher/fan_patches"):
        old = os.path.join(REPO, d, old_p + ".bps")
        if os.path.exists(old):
            os.remove(old)
        open(os.path.join(REPO, d, p_sha + ".bps"), "wb").write(bps)
    open(os.path.join(DIR, BPSNAME), "wb").write(bps)
    print(f"output {out_sha} crc {out_crc}; patch {p_sha} ({len(bps)} bytes)")


if __name__ == "__main__":
    main()
