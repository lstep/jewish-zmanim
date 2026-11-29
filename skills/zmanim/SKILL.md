---
name: zmanim
description: Calculate Jewish calendar dates, halachic times (zmanim), and observances — Hebrew/Gregorian date conversion, molad, holidays and fasts (Israel vs Diaspora), Parashat HaShavua, Daf Yomi, Omer, Birkat HaChama, yahrzeit, and 21 daily-learning cycles (Mishna/Perek/Nach Yomi, Rambam, Tanya, Tanakh Yomi, and more). Use whenever the user asks about Jewish dates, prayer times, candle lighting, Shabbat/Yom Tov times, the weekly Torah portion, Daf Yomi, or any daily Torah-study schedule.
metadata:
  version: "0.1.1"
  min-zmanim-version: "0.1.1"
  requires:
    bins:
      - zmanim
---

# Jewish Zmanim Skill

Calculates Jewish dates and halachic times via the `zmanim` CLI — a
dependency-free Go binary covering the Hebrew calendar, solar/zmanim methods
across major customs (GRA, Magen Avraham, Ahavat Shalom, Ateret Torah),
holidays and fasts, and daily observances (Parashat HaShavua, Daf Yomi, Omer).

## 1. Get the binary

Resolution order — use the first that works:

```sh
# a) already on PATH
zmanim --version

# b) install from Go (if Go is installed)
go install github.com/lstep/jewish-zmanim/cmd/zmanim@latest

# c) run this skill's installer (downloads the latest GitHub Release binary)
./install.sh        # macOS / Linux / Git Bash
./install.ps1       # Windows PowerShell
```

Manual install: download the release archive matching your OS/arch from
https://github.com/lstep/jewish-zmanim/releases/latest, extract `zmanim`,
put it on PATH (e.g. `/usr/local/bin` or `~/bin`).

Installing the skill itself (Claude Code, ChatGPT, Codex, Devin, Pi, OpenCode,
Hermes) — where each agent scans for `SKILL.md` — is in `INSTALL.md`.

Timezone database is embedded in the binary (`time/tzdata`), so named zones
like `America/New_York` work everywhere including Windows.

## 2. Core usage

All commands accept `--json` for machine-readable output. Flags may appear
before or after positional arguments. Location: `--city "Name"` (built-in
database of ~15,900 cities incl. capitals and Jewish hubs; qualify ambiguous
names like `"Paris, FR"` or `"Lakewood, NJ"`), or `--lat`/`--lon`/`--tz`.
Explicit `--lat/--lon/--tz` override `--city`. Jerusalem is the default.
Search cities with `zmanim cities <query>`.

```sh
zmanim --help
zmanim convert 15 Nisan 5784          # Hebrew -> Gregorian (also: 2024-04-23 -> Hebrew)
zmanim date 2024-04-23 --lat 40.7128 --lon -74.006 --tz America/New_York
zmanim molad 5784                     # molad of Tishrei + Rosh Chodesh candidates
zmanim zmanim 2024-04-23 --lat 40.7128 --lon -74.006 --tz America/New_York
zmanim zmanim 2024-04-23 --opinion mga-72        # GRA | mga-72 | mga | ahavat-shalom | ateret-torah
zmanim holidays 5784               # festivals/fasts (Israel); --diaspora for 2-day Yom Tov; --times adds candle/havdalah
zmanim parsha 2024-04-23 --israel     # weekly portion; --year 5784 prints schedule; --hebrew
zmanim daf 2024-04-23                 # Daf Yomi (cycle, tractate, daf)
zmanim learning 2024-04-23           # all 21 daily cycles; --cycle <id> to filter one
zmanim learning 2024-04-23 --israel  # Israel schedule (Pirkei Avot)
                                   # note: Tanakh Yomi always uses the Israel schedule
zmanim hachama --year 5797            # Birkat HaChama (23 Nisan 5797 = 2037-04-08)
zmanim omer 2024-04-23                # Omer count + Shmita/Yovel flag
zmanim yahrzeit 15 Nisan 5784         # yahrzeit dates (--years N for a range)
zmanim methods                       # list every zmanim method id
zmanim explain tzeit-7.083            # full documentation for one method
```

Daily-learning cycle IDs: mishna-yomi, perek-yomi, nach-yomi, daily-psalms,
rambam-1ch, rambam-3ch, sefer-hamitzvot, 929, kitzur, tanya, pirkei-avot,
dirshu-amud, yerushalmi-vilna, yerushalmi-schottenstein, shemirat-lashon,
chofetz-chaim, arukh-shulchan, dirshu-halacha, tanakh-yomi, daf-yomi,
daf-weekly.
Note: dirshu-halacha is a finite transcribed table ending 2027-08-31.

For any date/location question, run the CLI rather than computing by hand —
the binary already encodes the calendar arithmetic, four rosh-chodesh
deferred rules (dechiyot), all opinion variants, and Israel/Diaspora rules.

## 3. Method and opinion notes

- `sunrise`/`sunset` use zenith 90.833 deg (upper limb + refraction).
- Alos/tzeit methods are degree-based (`tzeit-7.083` = 3 medium stars,
  `tzeit-8.5` = 3 small stars, `tzeit-3.8` = Ahavat Shalom) or fixed minutes
  (`tzeit-72min`, `tzeit-rabbeinu-tam`).
- Halachic-hour times (sof zman shema, chatzot, plag) follow the selected
  `--opinion` day-span: GRA = sunrise→sunset; MGA = alos→tzeit.
- In polar latitudes some events do not occur; the CLI reports them as
  absent rather than guessing.
- Fasts: minor fasts run alos→tzeit; Tisha B'Av and Yom Kippur end at tzeit
  (Yom Kippur also begins at sunset). `holidays --times` gives exact times.
- Dates before/after DST transitions use the named timezone's civil rules.

## 4. Documentation

Full method reference (formula, variants, sources, edge cases for every
calculation method) is in `docs/` in the repository:
`docs/zmanim.md`, `docs/calendar.md`, `docs/customs.md`, `docs/observances.md`.
At runtime, `zmanim explain <method-id>` prints the same information.

## 5. When to use vs. not use

Use for: any Jewish date/time calculation, conversion, holiday/fast lookup,
weekly portion, Daf Yomi, daily-learning schedules, Omer, molad, yahrzeit,
Birkat HaChama.
Do not rely on it as a halachic authority — it implements published customs
and is a calculation aid; consult a rabbi for practical rulings.
