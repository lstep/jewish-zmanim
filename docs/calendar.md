# Hebrew Calendar Mathematics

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
- Adar handling: month 13 = Adar I in leap years; month 12 = Adar II.
  In non-leap years month 12 is plain Adar (29 days).

## Year types

Named by (days in Cheshvan, days in Kislev): KM (30/29), ChK (29/30),
ShK (30/30), defective (29/29), plus leap variants. Parsha doubling and some
fast-postponement rules depend on year type.
