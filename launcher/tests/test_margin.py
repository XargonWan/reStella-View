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


BOX_CASES = [
    ("Now on air: BS Zelda no Densetsu - Map 2 (English)!", bx.DESC_WIDTH, bx.BOX_LINES,
     " Now on air: BS Zelda no\n Densetsu - Map 2\n (English)!", True),
    ("Saotome Girls School: after-school classics. Boys are welcome to receive, just this once!", bx.LINE_WIDTH, bx.BOX_LINES,
     " Saotome Girls School:\n after-school classics. Boys are\n welcome to receive, just...", False),
    ("いま放送中：ＢＳゼルダの伝説　古代の石盤　第１話！ぜひ見てね、おもしろいよ！", bx.DESC_WIDTH, bx.BOX_LINES,
     "\u3000いま放送中：ＢＳゼルダ\n\u3000の伝説 古代の石盤 第１\n\u3000話！ぜひ見てね、おも…", False),
]


def test_margin_box_matches_go():
    """Mirror of TestMarginBoxKeepsTheVisibleLinesAndWholeWords (client/internal/bsx/margin_test.go)."""
    for text, width, lines, want, fits in BOX_CASES:
        got = bx.margin_box(text, 254, width, lines)
        assert (got, bx.fits(text, width, lines)) == (want, fits)
        assert len(got.split("\n")) <= lines
        assert all(len(bx.sjis(ln)) <= width and ln.startswith(bx.margin_indent(text)) for ln in got.split("\n"))
    assert not bx.fits("かべ新聞：" + "x" * 40 + "。", bx.LINE_WIDTH, bx.BOX_LINES)
    assert bx.elide("Kid Klown no Crazy Chase", lambda v: len(v) <= 15) == "Kid Klown no..."
    assert bx.elide("ゼルダの伝説", lambda v: len(bx.sjis(v)) <= 8) == "ゼルダ\u2026"
    assert bx.center_name("Abacus Building") == "  Abacus Building"
    assert bx.center_name("12345678901234567890") == "12345678901234567890"
    assert bx.center_name("そろばんビル") == "    そろばんビル"


def test_fit_desc_elides_the_title_never_mid_word():
    """Mirror of TestFitDescElidesTheTitle (client/internal/town/margin_test.go)."""
    from restella_launcher import town
    t = "Satellaview Picross Special Event Edition Volume Twelve Deluxe"
    assert town.fit_desc(f"Now on air: {t}!", t) == "Now on air: Satellaview Picross Special Event Edition Volume...!"
    short = "Now on air: BS Zelda no Densetsu - Map 2 (English)!"
    assert town.fit_desc(short, "BS Zelda no Densetsu - Map 2 (English)") == short
