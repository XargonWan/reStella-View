#!/usr/bin/env python3
"""Tiny 65816 disassembler for reading game code in a ROM dump (LoROM, linear scan, no flow analysis).

    d65.py ROM FILE_OFFSET LENGTH [m] [x]      m/x = 1 for 8-bit accumulator / index registers (default 0 0 = 16-bit)

REP/SEP inside the listing update the m/x flags, so a routine started with the right flags stays in sync.
Addresses are printed as the LoROM bus address of the dumped file offset (bank 0x80 + offset >> 15).
"""
import sys

# mnemonic, addressing mode
OPS = {}
def add(base, name, modes):
    for off, mode in modes.items():
        OPS[base + off] = (name, mode)

G = {  # group-1 style (ora and friends): opcode offsets
    0x09: "imm", 0x05: "dp", 0x15: "dpx", 0x0D: "abs", 0x1D: "absx", 0x19: "absy", 0x01: "idx", 0x11: "idy",
    0x12: "ind", 0x07: "ildp", 0x17: "ildpy", 0x0F: "long", 0x1F: "longx", 0x03: "sr", 0x13: "sry",
}
for base, name in [(0x00, "ORA"), (0x20, "AND"), (0x40, "EOR"), (0x60, "ADC"), (0x80, "STA"), (0xA0, "LDA"),
                   (0xC0, "CMP"), (0xE0, "SBC")]:
    for off, mode in G.items():
        OPS[base + off] = (name, mode)
del OPS[0x89]  # STA #imm does not exist; 0x89 is BIT #
OPS[0x89] = ("BIT", "imm")
for o, n, m in [(0x24, "BIT", "dp"), (0x2C, "BIT", "abs"), (0x34, "BIT", "dpx"), (0x3C, "BIT", "absx"),
                (0x06, "ASL", "dp"), (0x0A, "ASL", "acc"), (0x0E, "ASL", "abs"), (0x16, "ASL", "dpx"), (0x1E, "ASL", "absx"),
                (0x26, "ROL", "dp"), (0x2A, "ROL", "acc"), (0x2E, "ROL", "abs"), (0x36, "ROL", "dpx"), (0x3E, "ROL", "absx"),
                (0x46, "LSR", "dp"), (0x4A, "LSR", "acc"), (0x4E, "LSR", "abs"), (0x56, "LSR", "dpx"), (0x5E, "LSR", "absx"),
                (0x66, "ROR", "dp"), (0x6A, "ROR", "acc"), (0x6E, "ROR", "abs"), (0x76, "ROR", "dpx"), (0x7E, "ROR", "absx"),
                (0xC6, "DEC", "dp"), (0x3A, "DEC", "acc"), (0xCE, "DEC", "abs"), (0xD6, "DEC", "dpx"), (0xDE, "DEC", "absx"),
                (0xE6, "INC", "dp"), (0x1A, "INC", "acc"), (0xEE, "INC", "abs"), (0xF6, "INC", "dpx"), (0xFE, "INC", "absx"),
                (0x85 - 0x85 + 0x86, "STX", "dp"), (0x8E, "STX", "abs"), (0x96, "STX", "dpy"),
                (0x84, "STY", "dp"), (0x8C, "STY", "abs"), (0x94, "STY", "dpx"),
                (0x64, "STZ", "dp"), (0x74, "STZ", "dpx"), (0x9C, "STZ", "abs"), (0x9E, "STZ", "absx"),
                (0xA2, "LDX", "immx"), (0xA6, "LDX", "dp"), (0xAE, "LDX", "abs"), (0xB6, "LDX", "dpy"), (0xBE, "LDX", "absy"),
                (0xA0, "LDY", "immx"), (0xA4, "LDY", "dp"), (0xAC, "LDY", "abs"), (0xB4, "LDY", "dpx"), (0xBC, "LDY", "absx"),
                (0xE0, "CPX", "immx"), (0xE4, "CPX", "dp"), (0xEC, "CPX", "abs"),
                (0xC0, "CPY", "immx"), (0xC4, "CPY", "dp"), (0xCC, "CPY", "abs"),
                (0x04, "TSB", "dp"), (0x0C, "TSB", "abs"), (0x14, "TRB", "dp"), (0x1C, "TRB", "abs"),
                (0x10, "BPL", "rel"), (0x30, "BMI", "rel"), (0x50, "BVC", "rel"), (0x70, "BVS", "rel"),
                (0x90, "BCC", "rel"), (0xB0, "BCS", "rel"), (0xD0, "BNE", "rel"), (0xF0, "BEQ", "rel"), (0x80, "BRA", "rel"),
                (0x82, "BRL", "rell"), (0x4C, "JMP", "abs"), (0x5C, "JML", "long"), (0x6C, "JMP", "ind"),
                (0x7C, "JMP", "absxi"), (0xDC, "JML", "indl"), (0x20, "JSR", "abs"), (0x22, "JSL", "long"),
                (0xFC, "JSR", "absxi"), (0x60, "RTS", "imp"), (0x6B, "RTL", "imp"), (0x40, "RTI", "imp"),
                (0xC2, "REP", "i8"), (0xE2, "SEP", "i8"), (0x18, "CLC", "imp"), (0x38, "SEC", "imp"),
                (0x58, "CLI", "imp"), (0x78, "SEI", "imp"), (0xB8, "CLV", "imp"), (0xD8, "CLD", "imp"), (0xF8, "SED", "imp"),
                (0xAA, "TAX", "imp"), (0xA8, "TAY", "imp"), (0x8A, "TXA", "imp"), (0x98, "TYA", "imp"), (0x9A, "TXS", "imp"),
                (0xBA, "TSX", "imp"), (0x9B, "TXY", "imp"), (0xBB, "TYX", "imp"), (0x5B, "TCD", "imp"), (0x7B, "TDC", "imp"),
                (0x1B, "TCS", "imp"), (0x3B, "TSC", "imp"), (0xEB, "XBA", "imp"), (0xFB, "XCE", "imp"),
                (0xE8, "INX", "imp"), (0xC8, "INY", "imp"), (0xCA, "DEX", "imp"), (0x88, "DEY", "imp"),
                (0x48, "PHA", "imp"), (0x68, "PLA", "imp"), (0xDA, "PHX", "imp"), (0xFA, "PLX", "imp"),
                (0x5A, "PHY", "imp"), (0x7A, "PLY", "imp"), (0x08, "PHP", "imp"), (0x28, "PLP", "imp"),
                (0x8B, "PHB", "imp"), (0xAB, "PLB", "imp"), (0x0B, "PHD", "imp"), (0x2B, "PLD", "imp"), (0x4B, "PHK", "imp"),
                (0xF4, "PEA", "abs"), (0xD4, "PEI", "dp"), (0x62, "PER", "rell"), (0xEA, "NOP", "imp"), (0xCB, "WAI", "imp"),
                (0x44, "MVP", "mv"), (0x54, "MVN", "mv"), (0x00, "BRK", "i8"), (0x42, "WDM", "i8"), (0xDB, "STP", "imp")]:
    OPS[o] = (n, m)


def disasm(rom, off, length, m=0, x=0):
    pc = off
    end = off + length
    while pc < end:
        op = rom[pc]
        name, mode = OPS.get(op, ("???", "imp"))
        n = 1
        txt = name
        if mode == "imm":
            n = 2 if m else 3
            v = int.from_bytes(rom[pc + 1:pc + n], "little"); txt += f" #${v:0{2*(n-1)}X}"
        elif mode == "immx":
            n = 2 if x else 3
            v = int.from_bytes(rom[pc + 1:pc + n], "little"); txt += f" #${v:0{2*(n-1)}X}"
        elif mode == "i8":
            n = 2; v = rom[pc + 1]; txt += f" #${v:02X}"
            if name == "REP":
                m = 0 if v & 0x20 else m; x = 0 if v & 0x10 else x
            if name == "SEP":
                m = 1 if v & 0x20 else m; x = 1 if v & 0x10 else x
        elif mode in ("dp", "dpx", "dpy", "idx", "idy", "ind", "ildp", "ildpy", "sr", "sry"):
            n = 2; v = rom[pc + 1]
            f = {"dp": "${:02X}", "dpx": "${:02X},X", "dpy": "${:02X},Y", "idx": "(${:02X},X)", "idy": "(${:02X}),Y",
                 "ind": "(${:02X})", "ildp": "[${:02X}]", "ildpy": "[${:02X}],Y", "sr": "${:02X},S", "sry": "(${:02X},S),Y"}[mode]
            txt += " " + f.format(v)
        elif mode in ("abs", "absx", "absy", "absxi", "indl"):
            n = 3; v = int.from_bytes(rom[pc + 1:pc + 3], "little")
            f = {"abs": "${:04X}", "absx": "${:04X},X", "absy": "${:04X},Y", "absxi": "(${:04X},X)", "indl": "[${:04X}]"}[mode]
            txt += " " + f.format(v)
        elif mode in ("long", "longx"):
            n = 4; v = int.from_bytes(rom[pc + 1:pc + 4], "little")
            txt += f" ${v:06X}" + (",X" if mode == "longx" else "")
        elif mode == "rel":
            n = 2; d = rom[pc + 1]; d = d - 256 if d > 127 else d
            t = pc + 2 + d; txt += f" ${bus(t):06X}"
        elif mode == "rell":
            n = 3; d = int.from_bytes(rom[pc + 1:pc + 3], "little"); d = d - 65536 if d > 32767 else d
            t = pc + 3 + d; txt += f" ${bus(t):06X}"
        elif mode == "mv":
            n = 3; txt += f" ${rom[pc+1]:02X},${rom[pc+2]:02X}"
        elif mode == "acc":
            txt += " A"
        print(f"{bus(pc):06X}  {rom[pc:pc+n].hex(' '):<14} {txt}")
        pc += n


def bus(off):
    return 0x800000 | ((off >> 15) << 16) | (0x8000 + (off & 0x7FFF))


def main():
    rom = open(sys.argv[1], "rb").read()
    off = int(sys.argv[2], 0); ln = int(sys.argv[3], 0)
    m = int(sys.argv[4]) if len(sys.argv) > 4 else 0
    x = int(sys.argv[5]) if len(sys.argv) > 5 else 0
    disasm(rom, off, ln, m, x)


if __name__ == "__main__":
    main()
