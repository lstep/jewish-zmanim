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

## Birkat HaChama (planned)

~every 28 years when the sun returns to its creation position (spring,
Nissan-Adar window). Requires solar-elongation computation; not yet
implemented. Oracle: torahcalc /api/hachama.
