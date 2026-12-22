package station

import (
	"testing"
	"time"
)

// December must be winter in Japan and the northern hemisphere: the old rule 1+month%12/3 gave spring (no snow).
func TestSeasonForNorthernWinterIsDecToFeb(t *testing.T) {
	want := map[time.Month]byte{
		time.December: SeasonWinter, time.January: SeasonWinter, time.February: SeasonWinter,
		time.March: SeasonSpring, time.May: SeasonSpring, time.June: SeasonSummer, time.August: SeasonSummer,
		time.September: SeasonAutumn, time.November: SeasonAutumn,
	}
	for m, s := range want {
		if got := SeasonFor(m, ClimateNorthern); got != s {
			t.Errorf("northern %s = %d, want %d", m, got, s)
		}
	}
}

func TestSeasonForSouthernAndTropical(t *testing.T) {
	if got := SeasonFor(time.December, ClimateSouthern); got != SeasonSummer {
		t.Errorf("southern December = %d, want summer", got)
	}
	if got := SeasonFor(time.July, ClimateSouthern); got != SeasonWinter {
		t.Errorf("southern July = %d, want winter", got)
	}
	for m := time.January; m <= time.December; m++ {
		if s := SeasonFor(m, ClimateTropical); s == SeasonWinter || s == SeasonAutumn {
			t.Errorf("tropical %s = %d: never winter/autumn", m, s)
		}
	}
}

func TestResolveClimate(t *testing.T) {
	cases := []struct{ setting, variant, zone, want string }{
		{"auto", "world", "Australia/Sydney", ClimateSouthern},
		{"auto", "world", "Pacific/Auckland", ClimateSouthern},
		{"auto", "world", "America/Sao_Paulo", ClimateSouthern},
		{"auto", "world", "America/Argentina/Buenos_Aires", ClimateSouthern},
		{"auto", "world", "Pacific/Honolulu", ClimateTropical},
		{"auto", "world", "Asia/Singapore", ClimateTropical},
		{"auto", "world", "Europe/Rome", ClimateNorthern},
		{"auto", "world", "", ClimateNorthern},
		{"southern", "world", "Europe/Rome", ClimateSouthern},
		{"southern", "jp", "Australia/Sydney", ClimateNorthern}, // Japan keeps Japan's seasons
		{"auto", "", "Australia/Perth", ClimateSouthern},
	}
	for _, c := range cases {
		if got := ResolveClimate(c.setting, c.variant, c.zone); got != c.want {
			t.Errorf("ResolveClimate(%q,%q,%q) = %q, want %q", c.setting, c.variant, c.zone, got, c.want)
		}
	}
}

// The town status handed to the BIOS on 22 December (Japan) must carry winter, whatever the published schedule says.
func TestCurrentTownWinterOn22December(t *testing.T) {
	now := time.Date(2026, 12, 22, 3, 0, 0, 0, time.UTC)
	d := &Data{Now: now, Variant: "jp", Climate: ClimateNorthern,
		Town: []TownState{{Start: "2026-12-22T02:00:00Z", End: "2026-12-22T04:00:00Z", Fountain: 12, Season: 1}}}
	if s := d.CurrentTown().Season; s != SeasonWinter {
		t.Fatalf("season = %d, want %d (winter)", s, SeasonWinter)
	}
	d.Town = nil
	if s := d.CurrentTown().Season; s != SeasonWinter {
		t.Fatalf("fallback season = %d, want winter", s)
	}
	d.Variant, d.Climate = "world", ClimateSouthern
	if s := d.CurrentTown().Season; s != SeasonSummer {
		t.Fatalf("southern season = %d, want summer", s)
	}
}
