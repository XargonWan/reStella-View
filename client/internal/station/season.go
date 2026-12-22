package station

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Town seasons use SatellaWave's numbering (1 spring, 2 summer, 3 autumn, 4 winter; 0 = none, which the BIOS shows
// as spring). Verified in the real BIOS: only 4 shows snow.
const (
	SeasonSpring byte = 1
	SeasonSummer byte = 2
	SeasonAutumn byte = 3
	SeasonWinter byte = 4
)

// Climate settings (config "climate"): where the player is, decided on this machine only and never sent anywhere.
const (
	ClimateAuto     = "auto"
	ClimateNorthern = "northern"
	ClimateSouthern = "southern"
	ClimateTropical = "tropical"
)

// SeasonFor maps a month to the town season for a climate. Northern: meteorological seasons (winter = Dec-Feb, as in
// Japan). Southern: the same shifted by six months (December = summer). Tropical: never winter or autumn, summer in
// Jun-Nov and spring in Dec-May (our editorial choice: two seasons, no snow).
func SeasonFor(m time.Month, climate string) byte {
	switch climate {
	case ClimateSouthern:
		m = (m+5)%12 + 1
	case ClimateTropical:
		if m >= time.June && m <= time.November {
			return SeasonSummer
		}
		return SeasonSpring
	}
	return byte((int(m)+9)%12/3) + 1
}

// southernZones and tropicalZones: IANA zone prefixes/names, a rough latitude table (first match wins, exact names
// before prefixes). Anything not listed is northern.
var tropicalZones = []string{
	"Pacific/Honolulu", "Pacific/Fiji", "Pacific/Guam", "Pacific/Tahiti", "Pacific/Port_Moresby", "Pacific/Noumea",
	"Pacific/Apia", "Pacific/Tongatapu", "Pacific/Majuro", "Pacific/Palau", "Pacific/Saipan", "Pacific/Efate",
	"Australia/Darwin",
	"Asia/Singapore", "Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura", "Asia/Bangkok", "Asia/Manila",
	"Asia/Kuala_Lumpur", "Asia/Ho_Chi_Minh", "Asia/Saigon", "Asia/Phnom_Penh", "Asia/Yangon", "Asia/Colombo",
	"Asia/Kolkata", "Asia/Calcutta", "Asia/Dhaka", "Asia/Brunei", "Asia/Dili",
	"Indian/", "America/Panama", "America/Bogota", "America/Caracas", "America/Lima", "America/Guayaquil",
	"America/Costa_Rica", "America/Managua", "America/Tegucigalpa", "America/El_Salvador", "America/Guatemala",
	"America/Belize", "America/Cancun", "America/Havana", "America/Jamaica", "America/Port-au-Prince",
	"America/Santo_Domingo", "America/Puerto_Rico", "America/Barbados", "America/Martinique", "America/Guadeloupe",
	"America/Port_of_Spain", "America/Curacao", "America/Aruba", "America/Nassau", "America/Paramaribo",
	"America/Cayenne", "America/Guyana", "America/Manaus", "America/Belem", "America/Fortaleza", "America/Recife",
	"America/Bahia", "America/Maceio", "America/Porto_Velho", "America/Rio_Branco", "America/Boa_Vista",
	"Africa/Lagos", "Africa/Accra", "Africa/Abidjan", "Africa/Dakar", "Africa/Nairobi", "Africa/Kinshasa",
	"Africa/Kampala", "Africa/Dar_es_Salaam", "Africa/Addis_Ababa", "Africa/Khartoum", "Africa/Luanda",
	"Africa/Douala", "Africa/Lusaka", "Africa/Harare", "Africa/Kigali", "Africa/Mogadishu", "Africa/Lubumbashi",
	"Atlantic/Cape_Verde", "Atlantic/St_Helena",
}

var southernZones = []string{
	"Australia/", "Antarctica/", "Pacific/Auckland", "Pacific/Chatham", "Pacific/Norfolk", "Pacific/Easter",
	"America/Argentina/", "America/Buenos_Aires", "America/Santiago", "America/Punta_Arenas", "America/Sao_Paulo",
	"America/Montevideo", "America/Asuncion", "America/La_Paz", "America/Campo_Grande", "America/Cuiaba",
	"Africa/Johannesburg", "Africa/Maputo", "Africa/Windhoek", "Africa/Gaborone", "Africa/Maseru", "Africa/Mbabane",
	"Atlantic/Stanley", "Atlantic/South_Georgia", "NZ", "Brazil/East",
}

func zoneIn(zone string, list []string) bool {
	for _, z := range list {
		if zone == z || (strings.HasSuffix(z, "/") && strings.HasPrefix(zone, z)) {
			return true
		}
	}
	return false
}

// ClimateFromZone guesses the climate from an IANA zone name ("" or unknown = northern).
func ClimateFromZone(zone string) string {
	if zoneIn(zone, tropicalZones) {
		return ClimateTropical
	}
	if zoneIn(zone, southernZones) {
		return ClimateSouthern
	}
	return ClimateNorthern
}

// LocalZone is the OS timezone name, read locally: $TZ, else the /etc/localtime link target. "" when unknown
// (Windows, Android: the auto setting then falls back to northern).
func LocalZone() string {
	if tz := strings.TrimPrefix(os.Getenv("TZ"), ":"); tz != "" && strings.Contains(tz, "/") {
		return tz
	}
	if p, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if i := strings.Index(p, "zoneinfo/"); i >= 0 {
			return p[i+len("zoneinfo/"):]
		}
	}
	return ""
}

// ResolveClimate: the Japan schedule always keeps Japan's seasons; otherwise an explicit setting wins and auto reads
// the OS timezone.
func ResolveClimate(setting, variant, zone string) string {
	if variant == "jp" {
		return ClimateNorthern
	}
	switch setting {
	case ClimateNorthern, ClimateSouthern, ClimateTropical:
		return setting
	}
	return ClimateFromZone(zone)
}
