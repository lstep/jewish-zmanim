# CLI Reference

    zmanim <command> [flags] [date]

## Commands

| Command | Purpose |
|---|---|
| convert | Hebrew <-> Gregorian/JDN/Julian conversion; accepts '15 Nisan 5784' |
| date | Hebrew date for a Gregorian date |
| molad | Molad times + Rosh Chodesh for a Hebrew year |
| zmanim | All zmanim for location/date/opinion |
| holidays | Festivals/fasts for a Hebrew year (--times adds candle/havdalah) |
| parsha | Weekly portion (--year N schedule, --israel, --hebrew) |
| daf | Daf Yomi for a date |
| omer | Omer count + Shmita/Yovel flags |
| yahrzeit | Yahrzeit dates for a Hebrew date |
| learning | Daily-learning cycles for a date (--cycle to filter) |
| hachama | Birkat HaChama for a Hebrew year (--next default) |
| cities | Search the built-in city database (name, country, coords, tz) |
| methods | List all zmanim method IDs |
| explain <id> | Full documentation for one method |
| docs | Regenerate docs/ from the registry |
| version | Print version |

## Common flags

--lat, --lon, --elev, --tz (IANA, embedded tzdata), --city (name lookup,
e.g. "Paris" or "Paris, FR"; explicit --lat/--lon/--tz override it),
--json, --opinion (gra|mga-72|mga|ahavat-shalom|ateret-torah),
--methods/--only to select method IDs.

Flags may appear before or after positional arguments. Dates accept
YYYY-MM-DD or 'D Month YYYY' Hebrew forms.

All calculations are local-time based on the named timezone; DST transitions
use civil rules of that zone.
