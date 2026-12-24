"""Kid Klown (BS) LZSS, decoder at 9F:EDDF. Stream: u16 token count, then flag bytes (LSB first, 1 = literal byte),
copy token = 2 bytes: len = (b0 & 0xF) + 3, dist = (u16 >> 4) + 1 (back from the output position)."""
import struct


def decompress(rom, off):
    n = struct.unpack_from("<H", rom, off)[0]
    p = off + 2
    out = bytearray()
    while True:
        flags = rom[p]; p += 1
        for _ in range(8):
            if flags & 1:
                out.append(rom[p]); p += 1
            else:
                w = struct.unpack_from("<H", rom, p)[0]; p += 2
                ln = (w & 0xF) + 3
                d = (w >> 4) + 1
                for _ in range(ln):
                    out.append(out[-d])
            flags >>= 1
            n -= 1
            if n == 0:
                return bytes(out), p - off


def _match(data, i, idx):
    best_l, best_d = 0, 0
    maxl = min(18, len(data) - i)
    if maxl < 3:
        return 0, 0
    for j in reversed(idx.get(data[i:i + 3], ())):
        if i - j > 4096:
            break
        l = 3
        while l < maxl and data[j + l] == data[i + l]:  # overlapping copies are fine (byte by byte)
            l += 1
        if l > best_l:
            best_l, best_d = l, i - j
            if l == maxl:
                break
    return best_l, best_d


def compress(data):
    """LZSS in the same format (window 4096, length 3-18), optimal parse (fewest bytes) by dynamic programming."""
    n = len(data)
    idx, matches = {}, []
    for i in range(n):
        matches.append(_match(data, i, idx))
        idx.setdefault(data[i:i + 3], []).append(i)
    # cost in bits: literal 9, copy 17; any length 3..best_l is allowed at i (same distance)
    cost = [0] * (n + 1)
    choice = [None] * (n + 1)
    for i in range(n - 1, -1, -1):
        cost[i] = cost[i + 1] + 9
        choice[i] = None
        l, d = matches[i]
        for k in range(3, l + 1):
            c = cost[i + k] + 17
            if c < cost[i]:
                cost[i], choice[i] = c, (k, d)
    toks, i = [], 0
    while i < n:
        if choice[i] is None:
            toks.append(data[i]); i += 1
        else:
            toks.append(choice[i]); i += choice[i][0]
    out = bytearray(struct.pack("<H", len(toks)))
    for k in range(0, len(toks), 8):
        flags, body = 0, bytearray()
        for b, t in enumerate(toks[k:k + 8]):
            if isinstance(t, int):
                flags |= 1 << b
                body.append(t)
            else:
                l, d = t
                body += struct.pack("<H", ((d - 1) << 4) | (l - 3))
        out.append(flags)
        out += body
    return bytes(out)
