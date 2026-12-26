#!/usr/bin/env python3
"""Decompressor of Wario no Mori - Futatabi (routine 80:8E56, read loop 80:8FF4), from the 65816 code.

    wlz.py ROM FILE_OFFSET [OUT]        prints the decompressed size and the compressed size

Command byte b (file offsets are LoROM-linear, so bank wraps need no special case):
  00-3F  b+1 literal bytes
  40-4F  nibble run, (b&F)+2 bytes: next byte c selects a fixed nibble (see nibble())
  50-5F  (b&F)+1 input bytes, each written twice
  60-6F  v, then (b&F)+2 pairs (v, next byte)
  70-7F  v, then (b&F)+2 pairs (next byte, v)
  80-BF  copy ((b>>2)&F)+2 bytes from out[-(((b&3)<<8)|lo)]
  C0-DF  lo, m: copy (((b&1F)<<1)|lo>>7)+2 bytes from out[-(((lo&7F)<<8)|m)]
  E0-EF  lo, v: v repeated (((b&F)<<8)|lo)+3 times
  F0-F7  v repeated (b&7)+3 times
  F8-FB  lo, m: re-read ((b&3)<<3|lo>>5)+2 command-stream bytes from src - (((lo&1F)<<8)|m) - 3
  FC-FD  lo: re-read ((b&1)<<2|lo>>6)+2 command-stream bytes from src - ((lo&3F)+2)
  FE-FF  end
In the re-read modes the source pointer jumps back; after the given number of ticked reads it returns to just after
the command. Reads done by the F8/FC commands themselves are not ticked.
"""
import sys


class Src:
    def __init__(self, rom, off):
        self.rom, self.p, self.fd, self.save = rom, off, 0, None
        self.maxp = off

    def raw(self):
        v = self.rom[self.p]
        self.p += 1
        self.maxp = max(self.maxp, self.p)
        return v

    def tick(self):
        if self.fd:
            self.fd -= 1
            if self.fd == 0:
                self.p = self.save

    def rd(self):
        v = self.raw()
        self.tick()
        return v


def decompress(rom, off, limit=0x40000):
    s = Src(rom, off)
    out = bytearray()
    while len(out) < limit:
        b = s.rd()
        if b < 0x40:
            for _ in range(b + 1):
                out.append(s.rd())
        elif b < 0x50:
            n = (b & 0xF) + 1
            c = s.rd()
            if c >= 0x80:
                if c & 0x40:
                    if c & 0x10:
                        out.append(((c << 4) & 0xFF) | 0x0F); fix, low = 0x0F, True
                    else:
                        out.append((c & 0x0F) | 0xF0); fix, low = 0xF0, False
                else:
                    if c & 0x10:
                        out.append((c << 4) & 0xFF); fix, low = 0x00, True
                    else:
                        out.append(c & 0x0F); fix, low = 0x00, False
            elif c >= 0x10:
                fix, low = c & 0x0F, True
            else:
                fix, low = (c << 4) & 0xFF, False
            left = n + 1
            while left > 0:
                w = s.raw()
                if low:
                    out.append((w & 0xF0) | fix)
                else:
                    out.append((w >> 4) | fix)
                s.tick()
                left -= 1
                if left == 0:
                    break
                if low:
                    out.append(((w << 4) & 0xFF) | fix)
                else:
                    out.append((w & 0x0F) | fix)
                left -= 1
        elif b < 0x60:
            for _ in range((b & 0xF) + 1):
                v = s.rd()
                out += bytes([v, v])
        elif b < 0x80:
            v = s.rd()
            for _ in range((b & 0xF) + 2):
                if b < 0x70:
                    out.append(v); out.append(s.rd())
                else:
                    out.append(s.rd()); out.append(v)
        elif b < 0xC0:
            ln = ((b >> 2) & 0xF) + 2
            lo = s.raw()
            d = ((b & 3) << 8) | lo
            for _ in range(ln):
                out.append(out[len(out) - d])
            s.tick()
        elif b < 0xE0:
            lo = s.rd()
            m = s.raw()
            ln = (((b & 0x1F) << 1) | (lo >> 7)) + 2
            d = ((lo & 0x7F) << 8) | m
            for _ in range(ln):
                out.append(out[len(out) - d])
            s.tick()
        elif b < 0xF0:
            lo = s.rd()
            v = s.raw()
            out += bytes([v]) * ((((b & 0xF) << 8) | lo) + 3)
            s.tick()
        elif b < 0xF8:
            v = s.raw()
            out += bytes([v]) * ((b & 7) + 3)
            s.tick()
        elif b < 0xFC:
            lo = s.raw(); m = s.raw()
            cnt = (((b & 3) << 3) | (lo >> 5)) + 3
            back = (((lo & 0x1F) << 8) | m) + 3
            s.save, s.fd = s.p, cnt
            s.p -= back
        elif b < 0xFE:
            lo = s.raw()
            cnt = (((b & 1) << 2) | (lo >> 6)) + 3
            back = (lo & 0x3F) + 2
            s.save, s.fd = s.p, cnt
            s.p -= back
        else:
            break
    return bytes(out), s.maxp - off


def main():
    rom = open(sys.argv[1], "rb").read()
    data, used = decompress(rom, int(sys.argv[2], 0))
    print(f"out {len(data):#x} bytes, compressed {used:#x} bytes")
    if len(sys.argv) > 3:
        open(sys.argv[3], "wb").write(data)


if __name__ == "__main__":
    main()
