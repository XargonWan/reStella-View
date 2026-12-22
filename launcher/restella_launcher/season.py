"""Town seasons per climate (mirror of the Go client's station/season.go). Decided locally, never sent anywhere.

Seasons use SatellaWave's numbering: 1 spring, 2 summer, 3 autumn, 4 winter (0 = none, shown as spring by the BIOS).
Verified in the real BIOS: only 4 shows snow.
"""
from __future__ import annotations

import os
from pathlib import Path

SPRING, SUMMER, AUTUMN, WINTER = 1, 2, 3, 4
CLIMATES = ("auto", "northern", "southern", "tropical")

TROPICAL_ZONES = (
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
)
SOUTHERN_ZONES = (
    "Australia/", "Antarctica/", "Pacific/Auckland", "Pacific/Chatham", "Pacific/Norfolk", "Pacific/Easter",
    "America/Argentina/", "America/Buenos_Aires", "America/Santiago", "America/Punta_Arenas", "America/Sao_Paulo",
    "America/Montevideo", "America/Asuncion", "America/La_Paz", "America/Campo_Grande", "America/Cuiaba",
    "Africa/Johannesburg", "Africa/Maputo", "Africa/Windhoek", "Africa/Gaborone", "Africa/Maseru", "Africa/Mbabane",
    "Atlantic/Stanley", "Atlantic/South_Georgia", "NZ", "Brazil/East",
)


def season_for(month: int, climate: str) -> int:
    """Northern: winter Dec-Feb (Japan too). Southern: six months later. Tropical: summer Jun-Nov, spring Dec-May."""
    if climate == "southern":
        month = (month + 5) % 12 + 1
    elif climate == "tropical":
        return SUMMER if 6 <= month <= 11 else SPRING
    return (month + 9) % 12 // 3 + 1


def _zone_in(zone: str, zones) -> bool:
    return any(zone == z or (z.endswith("/") and zone.startswith(z)) for z in zones)


def climate_from_zone(zone: str) -> str:
    if _zone_in(zone, TROPICAL_ZONES):
        return "tropical"
    if _zone_in(zone, SOUTHERN_ZONES):
        return "southern"
    return "northern"


def local_zone() -> str:
    """OS timezone name read locally ($TZ, /etc/localtime link); "" when unknown (Windows: auto = northern)."""
    tz = os.environ.get("TZ", "").lstrip(":")
    if "/" in tz:
        return tz
    try:
        p = str(Path("/etc/localtime").resolve())
        if "zoneinfo/" in p:
            return p.split("zoneinfo/", 1)[1]
    except OSError:
        pass
    return ""


def resolve_climate(setting: str, variant: str | None, zone: str) -> str:
    """Japan schedule keeps Japan's seasons; an explicit setting wins; auto reads the OS timezone."""
    if variant == "jp":
        return "northern"
    if setting in ("northern", "southern", "tropical"):
        return setting
    return climate_from_zone(zone)
