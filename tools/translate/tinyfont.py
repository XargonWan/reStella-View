"""reStella View's own 3x5 capital font for very small labels (5 rows of ink). `render(text, gap=1)` -> (width, rows)."""

GLYPHS = {
    "A": [".#.", "#.#", "###", "#.#", "#.#"],
    "D": ["##.", "#.#", "#.#", "#.#", "##."],
    "E": ["###", "#..", "##.", "#..", "###"],
    "I": ["###", ".#.", ".#.", ".#.", "###"],
    "L": ["#..", "#..", "#..", "#..", "###"],
    "M": ["#...#", "##.##", "#.#.#", "#...#", "#...#"],
    "P": ["##.", "#.#", "##.", "#..", "#.."],
    "S": [".##", "#..", ".#.", "..#", "##."],
    "T": ["###", ".#.", ".#.", ".#.", ".#."],
    "Z": ["###", "..#", ".#.", "#..", "###"],
    " ": ["..", "..", "..", "..", ".."],
}


def render(text, gap=1):
    rows = [[] for _ in range(5)]
    for i, ch in enumerate(text):
        for y in range(5):
            if i:
                rows[y] += [0] * gap
            rows[y] += [1 if c == "#" else 0 for c in GLYPHS[ch][y]]
    return len(rows[0]), rows
