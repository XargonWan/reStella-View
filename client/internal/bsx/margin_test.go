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
