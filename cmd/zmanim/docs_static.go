package main

// Static documentation bodies written by `zmanim docs`. zmanim.md is
// generated from the registry; these cover the calendar math, customs
// taxonomy, observances, CLI and oracle sources. Inline code is rendered
// with single quotes instead of backticks to keep raw string literals simple.

const calendarDoc = `# Hebrew Calendar Mathematics

## Epoch and molad

- Epoch: Beharad — Monday, 5h 204p (i.e. 5h 11m 20s) after sunset, 1 Tishrei year 1
  (October 7, 3761 BCE proleptic Julian).
- Mean lunation (synodic month): 29 days, 12 hours, 793 chalakim
  (1 hour = 1080 chalakim; 1 day = 25,920 chalakim).
- Molad of Tishrei for year Y is computed from the epoch in integer chalakim:
  base + (Y-1)*12 months + leapMonths(Y-1) extra months, wrapped mod 25,920/day.

## Leap years (19-year Metonic cycle)

- Leap residues mod 19: {0, 3, 6, 8, 11, 14, 17}.
- Leap years add Adar I (30 days); Adar II is plain "Adar" (29 days).
- Year length: 353/354/355 (regular), 383/384/385 (leap) days.
  Cheshvan and Kislev lengths are derived from the total: the molad-to-molad
  excess pushes them to 30 or shortens to 29.

## The four rosh-chodesh deferrals (dechiyot)

Applied in order after the raw molad of Tishrei:

1. Molad zaken — if molad >= 18h of the last day of the month, postpone one day.
2. GaTRaD — if Rosh Hashanah would fall on Sunday, Wednesday, or Friday,
   postpone one day (avoids Yom Kippur on Shabbat and Hoshana Rabbah on Shabbat).
3. BeTuTaKaPaT — if a common (non-leap) year would start on Shabbat
   (1 Tishrei = Saturday), postpone one day (avoids 31-day Cheshvan).
4. Lo ADU Rosh — in a leap year where Rosh Hashanah would fall on Tuesday and
   the molad is after 9h 204p (daytime), postpone one day
   (avoids the 2-day Rosh Chodesh Adar II on Shabbat).

## Date conversions

- Hebrew <-> absolute day <-> JDN <-> proleptic Gregorian and Julian.
- JDN(abs) = abs + 347997 (abs day 1 = Monday, JDN 347998).
- Month numbering is Nisan-based (Nisan = 1 ... Elul = 6, Tishrei = 7).
- Adar handling: month 12 = Adar I (leap) or plain Adar (common);
  month 13 = Adar II (leap only).

## Year types

Named by (days in Cheshvan, days in Kislev): KM (30/29), ChK (29/30),
ShK (30/30), defective (29/29), plus leap variants. Parsha doubling and some
fast-postponement rules depend on year type.
`

const customsDoc = `# Customs and Opinions Taxonomy

Zmanim customs differ in independent axes:

## 1. Day-span base for halachic hours

What "12 halachic hours" means — the divisor for sof zman shema,
chatzot, plag, mincha times:

| Opinion | Day span | Notes |
|---|---|---|
| GRA / Baal HaTanya | sunrise -> sunset | Vilna Gaon, Chabad |
| MGA 72-minute | sunrise-72min -> sunset+72min | Magen Avraham fixed variant |
| MGA degrees | alos 16.1deg -> tzeit 8.5deg | Magen Avraham degree variant |
| Ahavat Shalom | alos 16.1deg -> tzais 3.8deg | R. Yaakov Moshe Hillel |
| Ateret Torah | sunset -> sunset fixed | fixed day span |
| Fixed-minute zmanis | e.g. sunrise-60 -> sunset+60 | some Israeli customs |

## 2. Alos (dawn) definitions

Degree-based: 16.1 (~72min), 19.5 (~90min), 19.8, 18, 26, 16.9 (Baal Hatanya).
Fixed-minute: 60/72/90/96/120 min before sunrise.

## 3. Tzeit (nightfall) definitions

Degree-based catalog (21 opinions): 3.7, 3.8 (Ahavat Shalom/Geonim),
4.42, 4.66, 4.8, 5.95, 6.45 (Tukatzinsky), 7.083 (3 medium stars),
7.65, 7.67, 8.5 (3 small stars), 9.3, 9.5, 9.75, 10.2, 11, 12, 16.1, 18,
19.8, 26.
Fixed-minute: 42/50/60/72/90/96/120 min after sunset.
Rabbeinu Tam: 72 min (= 4 mil) after sunset.

## 4. Misheyakir (tefillin/tallit)

Degrees 7.65 through 12.85; 10.2 deg is the common machmir, 11.5 common.

## 5. Candle lighting / havdalah

Offsets before shkiah: 18 (most common), 20, 30, 40/45 (Jerusalem custom).
Never light before plag ha-mincha in summer when it precedes the offset.
Yom Tov sheni lighting is after tzeit of first day.

## 6. Fast boundaries

- Minor fasts: alos -> tzeit.
- Tisha B'Av and Yom Kippur end: sunset -> tzeit (stricter).
- Ta'anit Esther: some read megillah until alos, some have leniency.
- Fast on Friday/Erev Shabbat may begin earlier to allow seudah.
- Postponements: Tisha B'Av never on Shabbat (observed Sunday);
  fasts on erev Yom Tov move accordingly.

## 7. Polar latitudes

Above ~66.5 deg latitude, sun may not rise/set for days. Degree-based
methods may have no solution (reported as absent); fixed-minute and
Rabbeinu-Tam-style methods remain defined. Ben Ish Chai polar opinions
exist; see RESEARCH.md.
`

const observancesDoc = `# Observances

## Parashat HaShavua

54 weekly portions computed with the Bromberg/Shabbat-cycle algorithm
(pyluach, University of Toronto) ported to Go — simulates each Shabbat of
the Jewish year, handling:

- Double portions when a non-leap year has 54 Shabbatot with readings, or a
  leap year has 53, driven by year type (Cheshvan/Kislev lengths).
- Festival interruptions: Pesach (all days parshaless), Shavuot, RH,
  Yom Kippur, Sukkot/Shemini Atzeret/Simchat Torah days.
- Israel vs Diaspora (2nd Yom Tov days add interruptions -> more doubles).
- Special Shabbatot: Shekalim (Rosh Chodesh Adar), Zachor (Shabbat before
  Purim), Parah (last Shabbat before Pesach), Hachodesh (Rosh Chodesh Nisan).
- Vezos Haberachah (53) is never a weekly portion.

Commands: zmanim parsha YYYY-MM-DD --israel|--hebrew;
zmanim parsha --year 5784 prints the full weekly schedule.

## Daf Yomi

2,711-daf cycle (~7.5 years), 40 tractate entries summing exactly to 2,711
(each contributes blat-1 pages; dafim numbered from 2). Table ported from
hebcal's dafyomi.c. Meilah volume = Meilah(22)+Kinnim(4)+Tamid(9)+Middot(5).
Epoch: cycle 14 began 2020-01-05 (Berachot 2). Cycle N dates derive
arithmetically from the epoch.

## Omer

Count 1-49 from 16 Nisan to 5 Sivan. Lag BaOmer = 18 Iyar (33).

## Shmita / Yovel

Shmita: Hebrew year mod 7 == 0 (5782 was Shmita). Yovel candidate: mod 50 == 0
(5780 nominal). Actual Yovel proclamation depends on Sanhedrin — reported
as candidate only.

## Molad / Rosh Chodesh

zmanim molad YEAR prints molad times (Jerusalem) and the Rosh Chodesh
declaration day after the four dechiyot.

## Yahrzeit

zmanim yahrzeit '10 Tevet 5780' lists upcoming occurrences (default 5 years,
--years N). Rules: same Hebrew month/day; Adar observed in Adar II of leap
years (and Adar II in common years); a day that does not exist (30 Cheshvan/
Kislev in a short year) is observed on the last day of that month; never
postponed for Shabbat/Yom Tov.

## Birkat HaChama

Once every 28 years when the vernal equinox returns to the same point in the
weekly cycle (Tuesday sunset, per Shmuel's 365.25-day year). Ported from
@hebcal/core getBirkatHaChama: scan a 41-day window from 1 Nisan (20 Adar II
in leap years) for the absolute day with abs % 10227 == 171 (the hebcal
Rata-Die constants 1373429/10227/172 reduce to this in our absolute-day
scale). Verified: 14 Nisan 5769 = Apr 8 2009, 23 Nisan 5797 = Apr 8 2037,
27 Adar II 5461; rare Adar II cases (5461, 5993) and future Iyyar drift
(7141) handled by the same rule. Commands: zmanim hachama --year N,
zmanim hachama (next occurrence).

## Daily Learning Cycles

Arithmetic cycles on absolute days, ported from hebcal/hebcal-learning and,
where a public oracle exists, verified against TorahCalc /api/dailylearning:

- Mishna Yomi: 2 mishnayot/day, 4,192 total, epoch 1947-05-20 (1 Sivan 5707),
  2,096-day cycle. Data: 63 tractates x chapter mishnah-counts.
- Perek Yomi: 1 chapter/day, 525 chapters, epoch 2002-02-09 (27 Sh'vat 5762).
- Nach Yomi: 1 chapter/day through Nevi'im+Ketuvim (742 chapters, Torah
  excluded), epoch 2007-11-01 (20 Cheshvan 5768).
- Daily Psalms: 30-day Tehillim cycle indexed by Hebrew day-of-month;
  Psalm 119 spans two days as verse ranges; 29th of a 29-day month reads
  Psalms 140-150.
- Daf-a-Week: each daf slot studied one week; epoch 2005-03-06 (25 Adar I
  5765), 18,977-day cycle (2,711 weeks), weeks run Sunday-Saturday.
- Daily Rambam: Mishneh Torah 1 chapter/day (1,017-day cycle, epoch
  1984-04-29) and 3 chapters/day (339-day cycle, two schedule adjustments).
- Sefer HaMitzvot: one day's mitzvah list, 339-day cycle, same epoch.
- 929 (Tanakh B'yachad): 5 chapters/week, Fri/Sat skipped, ~3.5-year
  cycles from 2014-12-21 with a historical cycle-1/2 gap.
- Kitzur Shulchan Aruch Yomi: Hebrew-calendar driven monthly tables;
  Adar II uses Leap Option A (Shmita, default) or B (Brachot v'Tefilah).
- Tanya Yomi: all five parts over a Hebrew year starting 19 Kislev;
  separate regular/leap tables, 29th+30th combined in short months.
- Pirkei Avot: Shabbatot between Pesach and Rosh Hashanah; holiday skips
  and end-of-season doubling; --israel for the Israel schedule.
- Dirshu Amud HaYomi: one amud/day through Bavli, epoch 2023-10-16
  (1 Cheshvan 5784), 5,406-amud cycle.
- Yerushalmi Yomi (Vilna and Schottenstein editions): one blatt/day
  through Shas Yerushalmi; Vilna skips Yom Kippur and Tish'a B'Av.
  Vilna epoch 1980-02-02, Schottenstein epoch 2022-11-14.
- Shemirat HaLashon: Hebrew-calendar driven two-track table (common/
  leap years), epoch 21 Sh'vat 5636; 29th of short Cheshvan/Kislev
  folds the 30th's reading.
- Chofetz Chaim: 3-year mini-cycle tables for common and leap years,
  epoch 1 Tishrei 5634; same 29/30 fold.
- Arukh HaShulchan Yomi: 1,719-day cycle from 29 May 2020 (6 Sivan
  5780), embedded [section, verse-range] table.
- Dirshu Daf HaYomi B'Halacha: daily Mishnah Berurah program,
  Sun-Thu learning days with Fri/Shabbat chazarah; transcribed
  finite table 2022-02-20 through 2027-08-31 (returns no reading
  after the horizon).
- Tanakh Yomi: annual Masoretic sedarim cycle from 23 Tishrei,
  epoch 26 Oct 1948 (23 Tishrei 5709); skips Shabbat and festivals
  on the Israel schedule; leap years extend via a second Chronicles
  block; verses resolved through the Masoretic split/regular tables.

Daf Yomi displayed daf numbers for Kinnim/Tamid/Middot include the
DAF_OFFSETS adjustments (+21/+24/+32) matching hebcal's printed-folio
numbering.

Command: zmanim learning [YYYY-MM-DD] [--cycle ID] [--israel] [--json].
Cycle IDs: mishna-yomi, perek-yomi, nach-yomi, daily-psalms, rambam-1ch,
rambam-3ch, sefer-hamitzvot, 929, kitzur, tanya, pirkei-avot, dirshu-amud,
yerushalmi-vilna, yerushalmi-schottenstein, shemirat-lashon, chofetz-chaim,
arukh-shulchan, dirshu-halacha, tanakh-yomi, daf-yomi, daf-weekly.

Data files in internal/learning/data/ are ported from
hebcal/hebcal-learning (BSD-2-Clause): mishnehTorah, seferHaMitzvot,
kitzurSa, tanyaYomi, tanakhNumChap, amudim, yerushalmiVilnaMap,
arukhHaShulchanYomi, dirshuDafHalacha, masoretic, plus generated
shemirat.txt and chofetz.txt schedule extracts.
`

const cliDoc = `# CLI Reference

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
`

const oraclesDoc = `# Oracle Sources (live validation)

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
`
