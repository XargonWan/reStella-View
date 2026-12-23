package station

import "testing"

// A Japanese BIOS with a known fan translation counts as English for the automatic variant unless the translation
// is off; schedule "jp" then turns the automatic translation off.
func TestBiosLanguageFollowsTheFanTranslationSetting(t *testing.T) {
	jp := &BiosInfo{Language: "ja", SHA256: "3ce321496edc5d77038de2034eb3fb354d7724afd0bc7fd0319f3eb5d57b984d"}
	other := &BiosInfo{Language: "ja", SHA256: "00"}
	for _, c := range []struct {
		b       *BiosInfo
		setting string
		want    string
	}{{jp, "", "en"}, {jp, "auto", "en"}, {jp, "on", "en"}, {jp, "off", "ja"}, {other, "", "ja"}, {nil, "", ""}} {
		if got := BiosLanguage(c.b, c.setting); got != c.want {
			t.Errorf("BiosLanguage(%v, %q) = %q, want %q", c.b, c.setting, got, c.want)
		}
	}
	if v, _ := ChooseVariant("auto", "it", BiosLanguage(jp, "auto")); v != "world" || !TranslationOn("auto", v) {
		t.Fatal("auto: Japanese BIOS + translation should give World, translated")
	}
	if v, _ := ChooseVariant("auto", "it", BiosLanguage(jp, "off")); v != "jp" || TranslationOn("off", v) {
		t.Fatal("translation off: Japanese BIOS should give Japan, untranslated")
	}
	if TranslationOn("auto", "jp") || !TranslationOn("on", "jp") {
		t.Fatal("auto is off for Japan; on is on everywhere")
	}
}
