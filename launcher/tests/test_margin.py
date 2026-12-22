"""Margin wrapping (mirror of client/internal/bsx/margin_test.go: same cases, same output)."""
from restella_launcher import bsx_export as bx

CASES = [
    ("Dr. Hiroshi here! I am looking for a volunteer scheduler to plan our weekly programmes. Will you help?",
     " Dr. Hiroshi here! I am looking\n for a volunteer scheduler to\n plan our weekly programmes.\n Will you help?"),
    ("ワシは番組表を作ってくれるボランティアを探しておるのじゃ。",
     "\u3000ワシは番組表を作ってくれるボラ\n\u3000ンティアを探しておるのじゃ。"),
    ("Two\nparagraphs", " Two\n paragraphs"),
    ("", ""),
]


def test_margin_matches_go_and_fits_the_box():
    for text, want in CASES:
        got = bx.margin(text, 254)
        assert got == want
        for line in got.split("\n"):
            assert len(bx.sjis(line)) <= bx.LINE_WIDTH and (not line or line.startswith(bx.margin_indent(text)))
    assert len(bx.sjis(bx.margin("word " * 80, 99))) <= 99
    s = bx.margin(CASES[0][0], 254)
    assert bx.dialogue(s, 254) == s
