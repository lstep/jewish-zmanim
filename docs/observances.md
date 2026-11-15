# Observances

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
