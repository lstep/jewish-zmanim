# Jewish Calendar & Zmanim — Research Megaplan

This document is the mathematical and halachic specification for the `zmanim` tool:
how the Hebrew calendar is computed arithmetically, how solar times (zmanim)
are derived, which customs/opinions exist and how they are parameterized, how
festivals/fasts/observances are scheduled, and which public sources are used to
verify the implementation.

It is the review gate for the implementation: code is written against this spec.

---

## 1. Hebrew calendar arithmetic

### 1.1 Epoch and units

- The calendar counts years from creation (Anno Mundi). Year 1 began with
  **1 Tishri** ("Rosh Hashanah" of creation).
- The **molad** (מולד) is the mean lunar conjunction. The molad of Tishri of
  year 1 is called **Beharad** (בהרד): **Monday, 5 hours 204 chalakim**
  (5h 11m 20.9s) — i.e. Monday ~05:11 local reckoning, JDN ≈ 347997
  (proleptic Julian, September 7, 3761 BCE).
- Internal epoch used by this implementation: **absolute day 1 = Monday,
  1 Tishri, year 1 AM** (the Beharad day).
- Units:
  - 1 **chalak** (חלק, "part") = 1/1080 hour = 3⅓ seconds.
  - 1080 chalakim per hour; 25,920 chalakim per day.
  - Mean synodic month **L = 29d 12h 793 chalakim** = 765,433 chalakim
    ≈ 29.53059 days.
- Months elapsed before Hebrew year `y`:
  `months(y) = 235·⌊(y−1)/19⌋ + 12·((y−1) mod 19) + ⌊(7·((y−1) mod 19)+1)/19⌋`
  (235 months per 19-year Metonic cycle; the last term counts leap months).

### 1.2 Leap years

- 19-year Metonic cycle; 7 leap years per cycle (cycle years 3, 6, 8, 11, 14,
  17, 19).
- Year `y` is leap iff `(7y + 1) mod 19 < 7`, equivalently
  `y mod 19 ∈ {0, 3, 6, 8, 11, 14, 17}`.
- Leap years have 13 months: **Adar I** (30 days) and **Adar II** (29 days)
  replace the single Adar.

### 1.3 Rosh Hashanah postponements (dechiyot)

The molad of Tishri may fall on a day other than 1 Tishri; up to two
days of postponement apply, in this order (verified against the canonical
Reingold/Dershowitz implementation used by `hebcal-java`):

```
monthsElapsed = 235*(y-1)/19 + 12*((y-1)%19) + (7*((y-1)%19)+1)/19
partsElapsed  = 204 + 793*(monthsElapsed % 1080)
hoursElapsed  = 5 + 12*monthsElapsed + 793*(monthsElapsed/1080) + partsElapsed/1080
conjDay       = 1 + 29*monthsElapsed + hoursElapsed/24       // absolute day; day 1 = Monday 1 Tishri yr 1
conjParts     = 1080*(hoursElapsed%24) + partsElapsed%1080   // chalakim within the day
```

Postpone **+1 day** if any of:

| Rule | Condition | Meaning |
|---|---|---|
| מולד זקן (molad zaken) | `conjParts >= 19440` (molad ≥ 18h, i.e. midday) | Rosh Hashanah may not share a day with Yom Kippur preparation concerns / molad too late |
| גטר"ד (g'trad) | `conjDay%7==2` (Tuesday) `&& conjParts>=9924` (≥9h204p = 9h 11m 20s) `&& !isLeap(y)` | common year would otherwise be 356 days |
| בט"ו תקפו"ט (bet u tkufot) | `conjDay%7==1` (Monday) `&& conjParts>=16789` (≥15h589p = 15h 32m 47s) `&& isLeap(y-1)` | previous year would otherwise be only 382 days |

Then postpone **+1 more day** if the resulting day falls on Sunday, Wednesday
or Friday (`day % 7 ∈ {0,3,5}` with day 1 = Monday) — the rule
**לא אד"ו ראש** (lo ADU rosh: Rosh Hashanah may not fall on Sunday,
Wednesday or Friday, so that Hoshana Rabbah never falls on Shabbat and
Yom Kippur never precedes/follows Shabbat).

Consequences:

- Rosh Hashanah always falls on Mon, Tue, Thu or Sat.
- Yom Kippur never falls on Friday or Sunday; Hoshana Rabbah never on Shabbat.
- Year length = `RH(y+1) − RH(y)`:
  - common years: 353 (deficient), 354 (regular), 355 (complete) days
  - leap years: 383, 384, 385 days.

### 1.4 Month lengths

| Month (civil) | Biblical # | Days |
|---|---|---|
| Tishri | 7 | 30 |
| Cheshvan | 8 | 29 or 30 (long in "complete" common years) |
| Kislev | 9 | 30 or 29 (long in some year types) |
| Tevet | 10 | 29 |
| Shvat | 11 | 30 |
| Adar I (leap only) | 12 | 30 |
| Adar II (leap) / Adar (common) | 13 / 12 | 29 |
| Nissan | 1 | 30 |
| Iyar | 2 | 29 |
| Sivan | 3 | 30 |
| Tammuz | 4 | 29 |
| Av | 5 | 30 |
| Elul | 6 | 29 |

Month lengths of Cheshvan/Kislev are derived from the year length
(e.g. `isCheshvanLong = yearDays % 10 == 5` in the reference
implementation; the full mapping is in Reingold, *Calendrical Calculations*).

### 1.5 Day boundaries in calendar math vs. halachah

- **Calendar arithmetic** counts a Hebrew civil day as 6pm→6pm fixed
  (independent of location). Conversions Gregorian↔Hebrew use this.
- **Halachic observance** uses sunset/tzeit which are location-dependent —
  see §3.

### 1.6 Molad, Rosh Chodesh, Shabbat Mevarchim

- Molad of month `(y,m)` = Beharad + `months(y,m)` mean lunations, where
  `months(y,m)` counts elapsed months since year 1 Tishri. Month order within
  a year: Tishri, Cheshvan, Kislev, Tevet, Shvat, [Adar I, Adar II | Adar],
  Nissan … Elul.
- Rosh Chodesh = 1 day after a 30-day month, 2 days after a 29-day month
  (the molad's day and the next).
- Shabbat Mevarchim = the Shabbat preceding Rosh Chodesh.
- Molad times are announced in local time (convention: the time zone of the
  community; many calendars print both local and " Jerusalem" times).

### 1.7 Gregorian / Julian / absolute-day conversions

- Implementation pivots on an absolute day count ("absolute day", day 1 =
  Monday 1 Tishri year 1) and JDN-style algorithms for Gregorian/Julian.
- JDN of absolute day 1 = 347997 (civil date convention: JDN integer labels
  the civil day containing that noon). Weekday: JDN mod 7, 0 = Monday.

---

## 2. Solar position and zmanim engine

### 2.1 Sunrise / sunset (NOAA algorithm)

- Solar position per NOAA solar calculator (equations from Meeus,
  *Astronomical Algorithms*): fractional year γ, equation of time, solar
  declination, hour angle.
- **Zenith = 90.833°** for sunrise/sunset = 50′ = 34′ atmospheric refraction
  + 16′ solar semidiameter (upper limb on the horizon).
- Accuracy ≈ ±1–2 min within ±72° latitude; degraded near poles.
- Optional **elevation** adjustment raises the horizon (used by some
  authorities for netz/shkiah; degree-based zmanim are unaffected).

### 2.2 Degree-based times

Any solar depression angle θ below the horizon defines a time:
zenith = 90 + θ. The engine finds the morning (rising) or evening (setting)
crossing by solving the hour-angle equation; returns "does not occur" when
the sun never reaches that depression (high latitudes / polar day-night).

### 2.3 Halachic hours (sha'ot zmaniyot)

A halachic hour = 1/12 of a defined day span. The **day-span base** is the
custom parameter:

| Base | Day starts | Day ends | Notes |
|---|---|---|---|
| **GRA / Baal HaTanya** | sunrise (netz) | sunset (shkiah) | Vilna Gaon's opinion; most common today |
| **MGA — degrees** | alos (chosen degrees, e.g. 16.1°) | tzeit (chosen degrees, e.g. 8.5°/7.083°) | Magen Avraham; many sub-variants |
| **MGA — 72 fixed** | sunrise − 72 min | sunset + 72 min | "72-minute" MGA variant used by many calendars (incl. Hebcal's MGA) |
| **MGA — 90/96/120** | sunrise − N min | sunset + N min | fixed-minute variants |
| **Ahavat Shalom** | alos (16.1°) | tzais 3.8° | R' Yaakov Moshe Hillel's luach; 12 equal parts; chatzos ≠ solar noon |
| **Ateret Torah** | — | sunset + fixed offset | sunset-offset based times |
| **Fixed-local-chatzos** | anchored to local solar noon | — | edge-latitude variants |

Standard derived times (offsets in halachic hours from day start unless
noted):

| Zman | Offset | Meaning |
|---|---|---|
| Sof Zman Shema | +3h | latest Shema (some hold 3h before chatzos) |
| Sof Zman Tefilla | +4h | latest Shacharit (some hold 2h before chatzos) |
| Chatzot | +6h | midday |
| Mincha Gedola | +6.5h | earliest mincha (also "+30min" stringency, ">30min after plag" opinions) |
| Mincha Ketana | +9.5h | preferred earliest mincha |
| Plag HaMincha | +10.75h | Rema; alternative: fixed 1.25h before sunset (Beis Yisrael) |
| Chatzot Halayla | sunset + 6 halachic night-hours | midnight |
| Samuch le'Mincha Ketana | ~+9h | "close to mincha ketana" stringency |

### 2.4 Opinion catalogs (parameterized, not separate code)

Because all degree/minute-based methods are parameters of the same engine,
the implementation exposes the full catalog:

- **Alos HaShachar**: 16.1° (≈72 min at Jerusalem equinox; common), 19.5°
  (≈90 min), 19.8°, 18°, 26°, 16.9° (Baal Hatanya), fixed 60/72/90/96/120 min.
- **Misheyakir** (earliest tallit/tefillin): 7.65°, 9.5°, 10.2° (machmir),
  11°, 11.5°, 12.85°.
- **Tzeit HaKochavim** (nightfall):
  - degrees: 3.7°, 3.8°, 4.42°, 4.66°, 4.8°, 5.95°, 6.45° (Tukatzinsky),
    **7.083° = 3 medium stars**, 7.65°, 7.67°, **8.5° = 3 small stars**
    (common default), 9.3°, 9.5°, 9.75°, 10.2°, 11°, 12°, 16.1°, 18°,
    19.8°, 26°
  - fixed minutes after sunset: 42, 50, 60, 72, 90, 96, 120
  - **Rabbeinu Tam**: 72 min (4 mil) after sunset — stricter
  - **Bein HaShmashos** variants: RT 13.24° / 58.5 min / 13.5 min before
    tzeit-7.083°; Yereim 18 min / 3.05° / 16.875 min / 2.1° / 2.8°
  - **Ben Ish Chai** polar methods (documented; high latitudes)
  - Israel fast-end custom: ~15 min after sunset (community variant)
- **Candle lighting**: 18 min before shkiah (common), 20/30/40/45 min
  community variants; never before plag hamincha; erev Shabbat + erev all
  Yom Tov; **Yom Tov sheni candle lighting after tzeit** (2nd day RH and
  diaspora 2nd YT day — cannot prepare on day 1).
- **Havdalah** = chosen tzeit + customary ~10 min tosefet.

### 2.5 Edge cases

- Polar day/night: events that never occur → explicit "cannot compute"
  (never silently wrong values).
- International date line, DST transitions → IANA tz database (embedded via
  Go `time/tzdata`).
- Elevation affects sunrise/sunset-based zmanim only.
- Floating times (moon/sun-dependent: Kiddush Levana exact, Birkat Hachama)
  use the solar engine + approximations documented per method.

---

## 3. Day boundaries and observance timing

- **Halachic day** = nightfall→nightfall. Shabbat/Yom Tov **begin at shkiah**
  (earliest nightfall) and **end at tzeit** (latest nightfall);
  bein hashmashos is a doubt interval → stringencies of both days.
- Civil (midnight→midnight) vs halachic date: CLI exposes `--halachic` mode;
  conversions default to civil Hebrew date.
- **Fasts**:
  - Minor fasts (Tzom Gedaliah 3 Tishri, Asara B'Tevet 10 Tevet, Taanit
    Esther 13 Adar, 17 Tammuz): begin ~alos (16.1°), end tzeit (7.083° or
    8.5° per community; Israel ~15 min variant).
  - **Tisha B'Av**: begins shkiah 8 Av, ends tzeit 9 Av (~25 h; Tukatzinsky
    6.45°/7.083° opinions); mourning customs may extend into 10 Av morning.
  - **Yom Kippur**: begins candle-time 9 Tishri, ends tzeit 10 Tishri
    (+~10 min tosefet).
  - Ta'anit Esther: custom end = after night megillah (ad d'lo yada);
    some end at tzeit.
  - Friday fasts: yahrzeit fasts may end early at kiddush (Asara B'Tevet
    excluded — ends at tzeit).
- **Fast on Shabbat**: most fasts postponed to Sunday; Taanit Esther and
  Ta'anit Bechorot moved up to Thursday; Tisha B'Av on Shabbat → 10 Av.
- **Israel vs Diaspora**:
  - Rosh Hashanah: always 2 days.
  - Yom Kippur: 1 day everywhere.
  - Pesach: 7 days Israel / 8 diaspora.
  - Sukkot + Shemini Atzeret: Israel 7 days total (SA+Simchat Torah on
    22 Tishri); diaspora 8 (SA+ST on 22–23 Tishri).
  - Shavuot: 1 / 2 days.
  - Chol Hamoed day counts differ accordingly.
  - Fast-end Israel variant noted above.
- **Purim**: 14 Adar (Adar II in leap years); Shushan Purim 15th walled
  cities; Megillah reading ad d'lo yada.
- **Chanukah**: 25–30/31 Kislev, 8 days; candles at nightfall (first night
  requires prior-night lighting; Friday → candle-lighting time; Motzei
  Shabbat → after havdalah).
- **Special Shabbatot**: Shekalim, Zachor, Parah, HaChodesh, HaGadol,
  Shuva, Chazon, Nachamu.
- **Selichot**: Ashkenaz 25 Elul (40 days before RH); Sephardi custom
  earlier (e.g., Rosh Chodesh Elul / 7th Elul variants).
- **Pesach Sheni** 14 Iyar; **Hoshana Rabbah** 21 Tishri; **Omer** count
  1–49 from 16 Nisan; **Shmita** every 7th year; **Yovel** 50th (nominal).

### 3.1 Yahrzeit rules

- 30 Cheshvan/Kislev in a short year → observed 1st of next month or 29th
  (community custom, configurable).
- Adar in leap year: Ashkenaz — death in common-year Adar observed in
  Adar II; death in Adar I stays Adar I, Adar II stays Adar II.
  Sephard — common-year Adar observed in Adar I.

---

## 4. Observances engine scope

### 4.1 Parashat HaShavua (weekly Torah portion)

- 54 portions read cyclically, starting the Shabbat after Simchat Torah,
  ending Vezot HaBracha on Simchat Torah.
- ~14 year types determined by (Rosh Hashanah weekday, year length type,
  Pesach weekday); each type fixes which parshiot are doubled (7 standard
  pairs: Vayakhel-Pekudei, Tazria-Metzora, Acharei Mot-Kedoshim,
  Behar-Bechukotai, Chukat-Balak, Matot-Masei, Nitzavim-Vayeilech — plus
  conditional pairs).
- Special Shabbatot override the regular portion; festival readings override
  on Yom Tov/Chol Hamoed (no parsha on chol hamoed Sukkot; Pesach chol
  hamoed resumes the portion).
- Optional **triennial** cycle (1/3 of Torah per year) as a separate mode.
- Data: 54 portion names (Hebrew + transliteration), doubling table per
  year type, special-Shabbat mapping, festival-reading table — sourced
  from published tables (Tur OC 428 / Brecher) and cross-checked vs
  oracles (Hebcal `/leyning`, AmHazak parsha slug, TorahCalc).

### 4.2 Daf Yomi

- 2,711 double-sided pages (dafim) of the Babylonian Talmud, 37 tractates
  in fixed order; ~7.5-year cycle.
- day-index = days since cycle epoch mod 2711 → tractate/daf via
  cumulative page-count table (tractates with special starting amudim,
  e.g. Kinnim@23, Tamid@26, Midot@34).
- Epoch anchored to published cycle boundaries; exact anchor verified
  against Shas.org/TorahCalc/Hebcal oracles (early cycles had schedule
  adjustments — anchor on a modern, well-documented boundary).
- Civil-date based (not sunset-aware).

### 4.3 Daily-learning cycles

Framework: named cycle → per-date value via epoch+period or lookup table.
TorahCalc's `/api/dailylearning` exposes 16 named readings used as oracle,
covering every implemented cycle except five with no public oracle
(929 Tanakh, Tanya Yomi, Dirshu Amud Yomi, Dirshu Daf HaYomi
B'Halacha, Tanakh Yomi). Fields: dafYomi, dafWeekly, mishnaYomi,
perekYomi, dailyPsalms, nachYomi, yerushalmiYomiVilna,
yerushalmiYomiSchottenstein, chofetzChaim, dailyRambam, dailyRambam3,
dailySeferHamitzvos, kitzurShulchanAruchYomi, shemiratHaLashon,
arukhHaShulchanYomi, pirkeiAvot.

Status: all implemented — 21 cycle IDs in `internal/learning` (see
`docs/observances.md`); Tanakh Yomi and Dirshu Daf HaYomi B'Halacha added
beyond the original oracle list. `/api/dailylearning` is covered by both
the recorded fixtures (`TestLearningCyclesGolden`) and a live re-fetch
(`TestLiveTorahCalcLearning`, `-tags=live`) for the same three dates.

### 4.4 Birkat Hachama

Next date when the sun returns to the same position (~28-year Metonic-like
solar cycle); oracle: TorahCalc `/api/hachama`.

### 4.5 Shmita / Yovel

Year mod 7 (Shmita) and nominal year mod 50 (Yovel) indicators — calendar
properties, cheap to expose.

---

## 5. Oracle / verification sources

Live tests and fixture generation use these public APIs (no keys):

| Source | Endpoints | Covers | Tolerance |
|---|---|---|---|
| **Hebcal** | `GET /zmanim?cfg=json&latitude&longitude&tzid&date&sec=1` (batch `start`/`end` ≤180d); `/hebcal?v=1&cfg=json` (`F=on` Daf Yomi, `i=on` Israel, `cfg=csv`); `/shabbat`; `/converter` (g2h/h2g); `/leyning`; `/yahrzeit` (POST); `/zmanim?im=1&dt=` issur-melacha | ~30 zmanim incl. all tzeit opinions, holidays+candle/fast times, conversions, parsha, yahrzeit, melacha boundaries | ±2 min (same NOAA algo) |
| **Am Hazak** | `/api/zmanim`, `/api/shabbat-times` (+parsha slug), `/api/city-search` | ~15 zmanim, candle 18/40 min, parsha | ±3 min |
| **TorahCalc** | `/api/zmanim` (candleLightingMinutes), `/api/dailylearning` (12 cycles), `/api/dateconverter/gregtoheb`, `/api/hachama`, parsha/molad/sefira endpoints | zmanim, observances, conversions, Birkat Hachama | ±3 min |
| **OU Zmanim** | `zmanim.ou.org/zmanim/getCalendarData.php` (candles_offset, havdala_offset, chametz_times, shabbos_times, ical/csv) | zmanim + candle-offset customization + Pesach times | ±3 min |
| **sunrise-sunset.org v2** | `/v2?lat&lng&date&tz` (range ≤366d) | solar fields: sunrise/sunset/civil twilight/solar noon/day length/position | ±4 min |
| **zmanapi.com** | `/?lat&lon&chagdays=1|2&datetime` | sunrise/sunset/twilight_end (8.5°)/is_shabbat/is_yontiff | ±3 min |
| **Shas.org** | `/daf-yomi-api/?date=` | current daf/tractate/cycle | exact |

Opinion mapping for live tests (per-source → our parameters), e.g.:
AmHazak tzeit = 7.083° ↔ `tzeit` degrees=7.083; AmHazak candle = 18 min
(40 in Jerusalem/Petach Tikva/Beitar Illit) ↔ candle presets; Hebcal
`sofZmanShmaMGA` = MGA-72 variant; Hebcal `tzeit7083deg`/`tzeit85deg`/
`tzeit42min`/`tzeit50min`/`tzeit72min` ↔ corresponding opinions.

Test cities (~20): Jerusalem, Tel Aviv, Haifa, Eilat, New York, Los
Angeles, Toronto, London, Paris, Berlin, Moscow, Cape Town, Sydney,
Singapore, São Paulo, Buenos Aires, Johannesburg, Reykjavik, Stockholm,
Anchorage — plus solstice/equinox dates per hemisphere.

HTML sources (amhazak.com/shabbat-times page, chabad.org candle-lighting
pages, MyZmanim tables) are documented as **manual spot-check sources
only** (brittle scraping).

Rate limits: Hebcal ~150 req/10 s, HTTP 429 + `Retry-After`; batch
endpoints used where available; other APIs are unauthenticated CDN-cached.

---

## 6. Port targets and licensing

- Implement algorithms **independently** from published math:
  - Hebrew calendar: Reingold/Dershowitz *Calendrical Calculations*
    formulas (constants verified above against `hebcal-java`).
  - Solar/zmanim: NOAA/Meeus published equations; `hebcal-es6/src/zmanim.ts`
    used as structural reference for method organization.
  - KosherJava `ComprehensiveZmanimCalendar` = authoritative method catalog.
- `@hebcal/*` packages are GPL-2.0/LGPL — we port *algorithms and data*,
  not code text, keeping this repo's license clean (LICENSE file = MIT
  unless user changes).
- `hebrewcal` (Python, MIT) confirmed formulas; not used (Go required).

---

## 7. Distribution & installation

- **Skill package**: `skills/zmanim/` per agentskills.io spec
  (`SKILL.md` frontmatter: name, description, license, compatibility,
  metadata.min-zmanim-version). Install via `npx skills add
  lstep/jewish-zmanim@zmanim` (75+ agents) or manual copy/symlink into
  `.agents/skills/`, `.claude/skills/`, `.devin/skills/`,
  `~/.config/devin/skills/`.
- **Binary**: GoReleaser on semver tags → GitHub Release archives
  `zmanim_<os>_<arch>[.exe]` + `SHA256SUMS` (+ optional cosign).
  Matrix: darwin/linux/windows × amd64/arm64 (+ linux/arm).
  `CGO_ENABLED=0 -trimpath -ldflags="-s -w"`, `import _ "time/tzdata"`.
- **Resolution chain** (in SKILL.md): `zmanim` on PATH → repo `bin/zmanim`
  → `go run/install github.com/lstep/jewish-zmanim/cmd/zmanim@latest` →
  `skills/zmanim/install.sh` (unix) / `install.ps1` (Windows) → GitHub
  Release asset.
- **Docs**: `docs/` generated from the Go method registry (single source
  of truth) — `zmanim.md` documents every method; `customs.md` the opinion
  taxonomy; `observances.md` the scheduling rules; `cli.md`, `oracles.md`,
  `install.md`; `zmanim explain <method>` exposes the same metadata at
  runtime.

---

## 8. Open items flagged for implementation

- Exact Ahavat Shalom day-start (assumed alos 16.1° → tzais 3.8°;
  verify vs KosherJava).
- Parsha year-type table + daf tractate page-count table — data sourcing.
- Early Daf Yomi cycle epoch adjustments — anchor calibration vs oracles.
- Additional daily-learning tables where cleanly obtainable.
- Ben Ish Chai polar formulas (document; implement if tractable).
