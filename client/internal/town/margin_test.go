package town

import "testing"

// Mirror of test_fit_desc_elides_the_title_never_mid_word in launcher/tests/test_margin.py.
func TestFitDescElidesTheTitle(t *testing.T) {
	title := "Satellaview Picross Special Event Edition Volume Twelve Deluxe"
	if got := FitDesc("Now on air: "+title+"!", title); got != "Now on air: Satellaview Picross Special Event Edition Volume...!" {
		t.Fatalf("FitDesc = %q", got)
	}
	short := "Now on air: BS Zelda no Densetsu - Map 2 (English)!"
	if got := FitDesc(short, "BS Zelda no Densetsu - Map 2 (English)"); got != short {
		t.Fatalf("FitDesc changed a text that fits: %q", got)
	}
}
