package bsx

import (
	"strings"
	"testing"
)

// Same cases and expectations as launcher/tests/test_margin.py.
var marginCases = []struct{ in, want string }{
	{"Dr. Hiroshi here! I am looking for a volunteer scheduler to plan our weekly programmes. Will you help?",
		" Dr. Hiroshi here! I am looking\n for a volunteer scheduler to\n plan our weekly programmes.\n Will you help?"},
	{"ワシは番組表を作ってくれるボランティアを探しておるのじゃ。",
		"\u3000ワシは番組表を作ってくれるボラ\n\u3000ンティアを探しておるのじゃ。"},
	{"Two\nparagraphs", " Two\n paragraphs"},
	{"", ""},
}

func TestMarginIndentsEveryLineWithinTheBox(t *testing.T) {
	for _, c := range marginCases {
		got := Margin(c.in, 254)
		if got != c.want {
			t.Errorf("Margin(%q) = %q, want %q", c.in, got, c.want)
		}
		for _, line := range strings.Split(got, "\n") {
			if len(SJIS(line)) > LineWidth || (line != "" && !strings.HasPrefix(line, MarginIndent(c.in))) {
				t.Errorf("line %q: too wide or not indented", line)
			}
		}
		// words are never broken: the text without indents and breaks is the input with spaces normalised
		if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(c.in), " ") && !strings.ContainsAny(c.in, "ワ") {
			t.Errorf("Margin(%q) changed the words: %q", c.in, got)
		}
	}
	if got := Margin(strings.Repeat("word ", 80), 99); len(SJIS(got)) > 99 {
		t.Fatalf("byte limit: %d", len(SJIS(got)))
	}
	// the exporter keeps the indent (Dialogue preserves leading spaces, so a pre-wrapped text passes unchanged)
	if s := Margin(marginCases[0].in, 254); Dialogue(s, 254) != s {
		t.Fatalf("Dialogue rewrapped a margin text: %q", Dialogue(s, 254))
	}
}

// Same cases as test_margin_box_matches_go in launcher/tests/test_margin.py. Box sizes are the real BIOS ones
// (door box 32x3 without paging, description box beside the mugshot 25x3).
var boxCases = []struct {
	in           string
	width, lines int
	want         string
	fits         bool
}{
	{"Now on air: BS Zelda no Densetsu - Map 2 (English)!", DescWidth, BoxLines,
		" Now on air: BS Zelda no\n Densetsu - Map 2\n (English)!", true},
	{"Saotome Girls School: after-school classics. Boys are welcome to receive, just this once!", LineWidth, BoxLines,
		" Saotome Girls School:\n after-school classics. Boys are\n welcome to receive, just...", false},
	{"いま放送中：ＢＳゼルダの伝説　古代の石盤　第１話！ぜひ見てね、おもしろいよ！", DescWidth, BoxLines,
		"\u3000いま放送中：ＢＳゼルダ\n\u3000の伝説 古代の石盤 第１\n\u3000話！ぜひ見てね、おも…", false},
}

func TestMarginBoxKeepsTheVisibleLinesAndWholeWords(t *testing.T) {
	for _, c := range boxCases {
		got := MarginBox(c.in, 254, c.width, c.lines)
		if got != c.want || Fits(c.in, c.width, c.lines) != c.fits {
			t.Errorf("MarginBox(%q) = %q (fits %v), want %q (fits %v)", c.in, got, Fits(c.in, c.width, c.lines), c.want, c.fits)
		}
		ls := strings.Split(got, "\n")
		if len(ls) > c.lines {
			t.Errorf("%d lines in a %d-line box", len(ls), c.lines)
		}
		for _, line := range ls {
			if len(SJIS(line)) > c.width || !strings.HasPrefix(line, MarginIndent(c.in)) {
				t.Errorf("line %q: wider than %d or not indented", line, c.width)
			}
		}
	}
	if Fits("かべ新聞："+strings.Repeat("x", 40)+"。", LineWidth, BoxLines) {
		t.Fatal("a Latin word wider than the box must not fit")
	}
	if got := Elide("Kid Klown no Crazy Chase", func(v string) bool { return len(v) <= 15 }); got != "Kid Klown no..." {
		t.Fatalf("Elide = %q", got)
	}
	if got := Elide("ゼルダの伝説", func(v string) bool { return len(SJIS(v)) <= 8 }); got != "ゼルダ\u2026" {
		t.Fatalf("Elide ja = %q", got)
	}
	for in, want := range map[string]string{"Abacus Building": "  Abacus Building", "12345678901234567890": "12345678901234567890", "そろばんビル": "    そろばんビル"} {
		if got := CenterName(in); got != want {
			t.Fatalf("CenterName(%q) = %q, want %q", in, got, want)
		}
	}
}
