# Oracle Sources (live validation)

Independent public APIs used to validate this implementation. Live tests
are opt-in (-tags=live or ZMANIM_LIVE=1, run weekly in CI) and respect
rate limits. Automated live coverage currently exists for Hebcal zmanim,
Shas.org Daf Yomi, and TorahCalc /api/dailylearning; the other sources
below are manual spot-checks or fixture-only oracles.

| Source | Endpoints | Covers |
|---|---|---|
| Hebcal | /zmanim, /hebcal, /shabbat, /converter, /leyning, /yahrzeit | zmanim (all opinions), holidays, parsha, conversions; sec=1 precision; i=on for Israel |
| Am Hazak | /api/zmanim, /api/shabbat-times, /api/city-search | zmanim, shabbat times |
| TorahCalc | /api/zmanim, /api/dailylearning, /api/dateconverter, /api/hachama | zmanim, 16 daily-learning cycles, Birkat HaChama |
| OU | getCalendarData.php | zmanim |
| sunrise-sunset.org | /v2 | independent solar engine check |
| zmanapi.com | REST | zmanim incl. yom-tov day logic |
| Shas.org | /daf-yomi-api/?date= | Daf Yomi |

## Tolerances

- Solar endpoints (sunrise/sunset): +/- 2-4 minutes vs oracles.
- Degree-based zmanim: +/- 2-3 minutes (solar model differences).
- Daf Yomi, parsha, Omer, conversions: exact match.

## HTML sources (manual spot-check)

amhazak.com/shabbat-times, chabad.org candle-lighting pages, MyZmanim —
brittle to scrape, used for manual verification only.

See RESEARCH.md for full endpoint details, rate-limit notes, and opinion
mapping tables.
