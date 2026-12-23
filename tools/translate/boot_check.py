#!/usr/bin/env python3
"""Boot a BS ROM from the Memory Pack in the real BS-X BIOS (client/cmd/probe) and take screenshots.

    boot_check.py ROM OUTDIR [--frames N] [--keys EXTRA] [--shots a,b,c]

Needs a named BS-X save (made once with --make-save) and the BIOS in a system dir.
Env: RESTELLA_PROBE (probe binary), RESTELLA_CORE, RESTELLA_SYSTEM (dir with BS-X.bin).
"""
import argparse, os, subprocess, sys, tempfile

SCRATCH = os.environ.get("TMPDIR", "/tmp")
PROBE = os.environ.get("RESTELLA_PROBE", os.path.join(SCRATCH, "probe"))
CORE = os.environ.get("RESTELLA_CORE", os.path.expanduser("~/.local/share/restella-view/cores/snes9x_libretro.so"))
SYSTEM = os.environ.get("RESTELLA_SYSTEM", os.path.join(SCRATCH, "bsx-system"))
SAVE = os.path.join(SCRATCH, "translate-save")


def run(args, out):
    os.makedirs(out, exist_ok=True)
    env = dict(os.environ, RESTELLA_DATA_DIR=tempfile.mkdtemp(prefix="trdata", dir=SCRATCH))
    cmd = [PROBE, "-core", CORE, "-system", SYSTEM, "-roms", tempfile.mkdtemp(prefix="trroms", dir=SCRATCH),
           "-base", os.environ.get("RESTELLA_BASE", "https://xargonwan.github.io/reStella-View/api/v1"), "-out", out] + args + os.environ.get("PROBEARGS", "").split()
    return subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=900)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom", nargs="?")
    ap.add_argument("out")
    ap.add_argument("--make-save", action="store_true")
    ap.add_argument("--frames", type=int, default=9000)
    ap.add_argument("--keys", default="")
    ap.add_argument("--shots", default="")
    a = ap.parse_args()
    if a.make_save:
        keys = ",".join(f"{f}:A" for f in range(120, 1081, 120)) + ",1200:UP,1260:LEFT,1320:A," + \
               ",".join(f"{f}:A" for f in range(1440, 1801, 120))
        r = run(["-frames", "2000", "-keys", keys, "-keep", SAVE, "-shots", "1990"], a.out)
        print(r.stdout[-2000:], r.stderr[-2000:])
        return
    # from the named save: town, walk UP into the house, A through its menu, B = load the Memory Pack program,
    # one A to confirm; the program then runs from about frame 2700 (verified with the English BS-X BIOS)
    keys = ",".join(f"{f}:A" for f in range(120, 1000, 120)) + "," + \
           ",".join(f"{f}:UP" for f in range(1100, 1401, 100)) + "," + \
           ",".join(f"{f}:A" for f in range(1460, 2001, 60)) + ",2300:B/10,2600:A"
    if a.keys:
        keys += "," + a.keys
    kf = os.path.join(a.out, "keys.txt")
    os.makedirs(a.out, exist_ok=True)
    open(kf, "w").write(keys)
    shots = a.shots or ",".join(str(f) for f in range(2700, a.frames + 1, 600))
    r = run(["-frames", str(a.frames), "-keys", "@" + kf, "-srm", os.path.join(SAVE, "probe.srm"),
             "-pack", a.rom, "-shots", shots], a.out)
    print(r.stdout[-3000:], r.stderr[-3000:])


if __name__ == "__main__":
    main()
