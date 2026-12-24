package station

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnglishCreditNamesTheOrigin(t *testing.T) {
	cases := map[string]string{
		"restella":            "English: reStella View machine translation (AI, unreviewed)",
		"third_party":         "English: patch by Krokodyl",
		"third_party_derived": "English: patch by Krokodyl, adapted by reStella View",
		"already_english":     "English: original release",
		"bogus":               "",
	}
	for origin, want := range cases {
		m := Manifest{TranslationOrigin: &TranslationOrigin{Origin: origin, Credits: "Krokodyl"}}
		if got := m.EnglishCredit(); got != want {
			t.Errorf("%s: got %q, want %q", origin, got, want)
		}
	}
	if (Manifest{}).EnglishCredit() != "" {
		t.Error("a manifest without translation_origin must show no credit")
	}
}

// Translations that carry an origin show it, and ours say they are machine translations.
func TestCatalogTranslationCredits(t *testing.T) {
	paths, _ := filepath.Glob("../../../station/catalog/tr_*.json")
	if len(paths) == 0 {
		t.Skip("no catalog")
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var m Manifest
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(p, err)
		}
		c := m.EnglishCredit()
		if c == "" {
			continue // optional: a translation added without the field shows no credit line
		}
		if strings.Contains(m.Description, "reStella View English translation") && !strings.Contains(c, "machine translation") {
			t.Errorf("%s: our translation must be labelled as machine translation, got %q", m.ID, c)
		}
	}
}
