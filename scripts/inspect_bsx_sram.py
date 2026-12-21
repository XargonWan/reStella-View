#!/usr/bin/env python3
"""Compare local raw 32 KiB BS-X SRAM snapshots; never modify a save."""
import argparse
import json
from pathlib import Path

def inspect(path):
    data = Path(path).read_bytes()
    if len(data) != 32768 or data[:2] != b"SG":
        raise ValueError("Expected raw 32 KiB BS-X SRAM with SG signature")
    count = int.from_bytes(data[0x24:0x26], "little")
    if count > 17:
        raise ValueError("Inventory count exceeds documented capacity")
    items = []
    for i in range(count):
        entry = data[0x26 + i*4:0x2a + i*4]
        pointer = int.from_bytes(entry[1:], "little")
        cards = {0x88C2B8: 5, 0x88C347: 4, 0x88C3D6: 3, 0x88C465: 2, 0x88C4F4: 1}
        item = {"type": entry[0], "storage": {0: "ROM", 1: "RAM"}.get(entry[0], "unknown"),
                "pointer": f"{pointer:06X}"}
        if entry[0] == 0 and pointer in cards:
            item["telephone_calls"] = cards[pointer]
        items.append(item)
    counters = {name: int.from_bytes(data[offset:offset+2], "little")
                for name, offset in (("sprint_shoes", 0x95c), ("telephone_cards", 0x960),
                                     ("transfer_devices", 0x962), ("fishing_rods", 0x964),
                                     ("club_cards", 0x966))}
    return {"money_raw": data[0x1e:0x24].hex(), "items": items, "counters": counters,
            "mr_money_flags": {str(amount): data[0x970+i] for i, amount in enumerate((500, 1000, 5000))},
            "telephone_calls_raw": int.from_bytes(data[0x95e:0x960], "little"),
            "sprint_time_raw": int.from_bytes(data[0x95a:0x95c], "little")}

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before")
    parser.add_argument("after", nargs="?")
    args = parser.parse_args()
    result = {"before": inspect(args.before)}
    if args.after:
        result["after"] = inspect(args.after)
    print(json.dumps(result, indent=2))

if __name__ == "__main__":
    main()
