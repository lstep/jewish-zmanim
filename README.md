![jewish-zmanim — Hebrew calendar and halachic times over a sunrise view of Jerusalem](assets/cover.jpg)

# jewish-zmanim

[![CI](https://github.com/lstep/jewish-zmanim/actions/workflows/ci.yml/badge.svg)](https://github.com/lstep/jewish-zmanim/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lstep/jewish-zmanim)](https://github.com/lstep/jewish-zmanim/releases/latest) [![Go](https://img.shields.io/github/go-mod/go-version/lstep/jewish-zmanim)](go.mod) [![License](https://img.shields.io/github/license/lstep/jewish-zmanim)](LICENSE) [![Dependencies](https://img.shields.io/badge/dependencies-none-brightgreen)](go.mod)

A dependency-free Go implementation of the Hebrew calendar and Jewish
time-keeping (zmanim). Stdlib only — no external runtime libraries, and no
network calls at runtime. Everything is calculated locally.

Calculates Hebrew/Gregorian/JDN/Julian date conversion, molad and Rosh
Chodesh (all four dechiyot), sunrise/sunset and ~80 zmanim methods across
major customs (GRA, Magen Avraham, Ahavat Shalom, Ateret Torah), holidays
and fasts (Israel vs Diaspora schedules, candle lighting, havdalah),
Parashat HaShavua with special Shabbatot, Daf Yomi, Omer, Shmita/Yovel,
yahrzeit, Birkat HaChama, and **21 daily-learning cycles**.

Ships as a universal Agent Skill (`skills/zmanim/`) plus a static CLI
binary for macOS, Linux, and Windows (amd64/arm64).

## Why this skill

Compared with other Jewish-calendar skills and zmanim apps, two things
matter most:

- **Dependency-free.** The engine uses only the Go standard library. There
  are no npm packages, Python modules, or runtime libraries to install; the
  CLI is a single static binary with the IANA timezone database embedded.
- **No connection to Hebcal or any other web interface, API, or service.**
  The skill never contacts an external website, API, or oracle: not for
  dates, not for zmanim, not for holidays, and not for learning schedules.
  All results come from the algorithms and embedded tables in this
  repository, so it works fully offline and gives identical answers anywhere.

## Features

### Calendar

- Hebrew ↔ Gregorian ↔ Julian ↔ JDN conversion, molad, Rosh Chodesh with
  all four dechiyot (the molad-based postponement rules)
- Month/year lengths, leap years (19-year Metonic cycle), Rosh Hashana
  postponements — verified against known dates

### Zmanim

- Sunrise, sunset, dawn/dusk degrees (16.1°, 19.5°, 19.8°, 10.2°, 11.5°,
  7.083°, 8.5°, 3.8°, …), halachic hours, chatzot, plag, sof zman shema,
  candle lighting (18/30/40 min), havdalah, fast boundaries
- Opinion presets: `gra`, `mga`, `mga-72`, `ahavat-shalom`, `ateret-torah`
- Solar engine handles arbitrary latitudes, elevations, time zones, and
  polar day/night (returns absent events rather than guessing)
- `zmanim methods` / `zmanim explain <id>` — every calculation method is
  documented in the registry; `docs/zmanim.md` is generated from it

### Observances

- Holidays and fasts with Israel vs Diaspora schedules, candle-lighting
  and havdalah times, fast-day boundaries, postponed fasts
- Parashat HaShavua: full weekly schedule, double portions, special
  Shabbatot (Shekalim, Zachor, Parah, HaChodesh, HaGadol, Shuva, Chazon,
  Nachamu)
- Daf Yomi (2,711-page cycle, epoch 2020-01-05), Daf-a-Week
- Omer count, Shmita/Yovel candidates, yahrzeit (incl. friendly Hebrew
  date input), Birkat HaChama (28-year cycle, next 23 Nisan 5797 =
  2037-04-08)

### Daily learning (`zmanim learning`)

21 cycles; the 16 exposed by TorahCalc `/api/dailylearning` are verified
against it (929, Tanya Yomi, Dirshu Amud Yomi, Dirshu Daf HaYomi
B'Halacha, and Tanakh Yomi have no public oracle):

| Cycle | Notes |
|---|---|
| Mishna Yomi | 2 mishnayot/day, epoch 1947 |
| Perek Yomi | 1 perek/day, epoch 2002 |
| Nach Yomi | Nevi'im + Ketuvim, epoch 2007 |
| Daily Psalms | 30-day Tehillim cycle |
| Daf Yomi / Daf-a-Week | Bavli daily / weekly |
| Daily Rambam | 1-chapter and 3-chapter schedules |
| Sefer HaMitzvot | daily mitzvah list |
| 929 Tanakh | 5 chapters/week |
| Kitzur Shulchan Aruch | monthly tables, leap options |
| Tanya Yomi | annual cycle from 19 Kislev |
| Pirkei Avot | Shabbatot Pesach→RH, `--israel` schedule |
| Dirshu Amud Yomi | one amud/day through Bavli |
| Yerushalmi Yomi ×2 | Vilna and Schottenstein editions |
| Shemirat HaLashon | common/leap Hebrew-date tables |
| Chofetz Chaim | 3-year mini-cycle |
| Arukh HaShulchan Yomi | 1,719-day cycle |
| Dirshu Daf HaYomi B'Halacha | through 2027-08-31 |
| Tanakh Yomi | annual Masoretic sedarim, Israel skips |

## Install

```sh
# from source (needs Go 1.23+)
go install github.com/lstep/jewish-zmanim/cmd/zmanim@latest

# prebuilt binary (macOS/Linux)
curl -fsSL https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.sh | sh

# prebuilt binary (Windows PowerShell)
irm https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.ps1 | iex

# as an agent skill (any agent supporting the Agent Skills spec)
npx skills add lstep/jewish-zmanim@zmanim        # add -g for global
```

Per-agent setup (Claude Code, ChatGPT, Codex, Devin, Pi, OpenCode, Hermes),
including where each agent scans for `SKILL.md`:
[`skills/zmanim/INSTALL.md`](skills/zmanim/INSTALL.md).

The IANA timezone database is embedded (`time/tzdata`), so
`--tz America/New_York` works everywhere including Windows.

## Usage

```sh
zmanim date 2024-04-23                              # -> 15 Nisan 5784
zmanim convert 15 Nisan 5784                        # -> 2024-04-23
zmanim zmanim 2024-04-23 --city "New York"           # built-in city lookup (~15.9k cities)
zmanim zmanim 2024-04-23 --city "Paris, FR"          # or qualify ambiguous names
zmanim cities lakewood                                # search the city database
zmanim zmanim 2024-04-23 --lat 40.7128 --lon -74.006 --tz America/New_York
zmanim zmanim 2024-04-23 --opinion mga-72           # gra|mga|mga-72|ahavat-shalom|ateret-torah
zmanim holidays 5784 --israel --times               # festivals/fasts + candle/havdalah
zmanim parsha --year 5784 --israel                  # full weekly schedule
zmanim daf 2024-04-23                               # Daf Yomi
zmanim learning 2024-04-23                          # all daily-learning cycles
zmanim learning 2024-04-23 --cycle yerushalmi-vilna
zmanim learning 2024-04-23 --israel --json
zmanim hachama --year 5797                          # Birkat HaChama (next 2037-04-08)
zmanim omer 2024-04-23                              # Omer + Shmita/Yovel
zmanim yahrzeit 15 Nisan 5784                       # observance rules for a yahrzeit
zmanim methods                                      # all zmanim method IDs
zmanim explain tzeit-7.083                          # method documentation
zmanim docs                                         # regenerate docs/
```

All commands accept `--json`. Flags may appear before or after dates.
Default location is Jerusalem. `--city` resolves ~15,900 embedded cities
(world capitals, major cities, and Jewish-community hubs, from GeoNames
CC-BY) to lat/lon/IANA timezone — e.g. `--city Paris`, `--city "New York"`,
`--city "Lakewood, NJ"`; explicit `--lat/--lon/--tz` still override it.
Use `zmanim cities <query>` to search the database.

## Documentation

- `docs/zmanim.md` — every calculation method, generated from the registry
- `docs/calendar.md` — calendar math, molad, dechiyot
- `docs/customs.md` — full opinion taxonomy (GRA/MGA/Ahavat Shalom/Ateret Torah)
- `docs/observances.md` — holiday, parsha, daf, learning-cycle rules
- `docs/cli.md`, `docs/oracles.md` — CLI reference and validation sources
- `RESEARCH.md` — the underlying research spec
- `skills/zmanim/SKILL.md` — agent-facing usage guide
- [`skills/zmanim/INSTALL.md`](skills/zmanim/INSTALL.md) — per-agent install paths (Claude, ChatGPT, Codex, Devin, Pi, OpenCode, Hermes)

## Validation

Golden fixtures in `testdata/` are recorded from public APIs (Hebcal,
TorahCalc, Shas.org, sunrise-sunset.org, Am Hazak, OU, zmanapi) and
compared offline; live tests re-fetch them weekly in CI.

This is the project's only network use, and it is limited to validation:
golden fixtures are committed to the repo, while live re-fetches are
explicitly opt-in (`-tags=live`) and run in CI. The CLI and agent skill do
not call any web service or API at runtime.

```sh
go test ./...               # offline unit + golden-oracle tests
go test -tags=live ./...    # live oracle tests (needs network)
go vet ./... && gofmt -l .
```

See `docs/oracles.md` for sources, endpoints, and tolerances.

## Releases

Tagged `v*` releases build via GoReleaser: darwin/linux/windows ×
amd64/arm64 (+linux armv7), tar.gz/zip archives with SHA256SUMS.

## References & credits

This project stands on the work of others. With thanks:

- **[hebcal](https://github.com/hebcal/hebcal)** (`@hebcal/core`,
  `@hebcal/hdate`, `hebcal-go`) — the reference implementation for the
  Hebrew calendar arithmetic (dechiyot, molad, Rosh Chodesh), Birkat
  HaChama, Daf Yomi offsets, Tanakh Yomi logic, and the Parashat
  HaShavua cycle algorithm. Algorithms and constants were ported and
  re-implemented in Go.
- **[hebcal-learning](https://github.com/hebcal/hebcal-learning)**
  (BSD-2-Clause) — source of the daily-learning cycle tables ported
  into `internal/learning/data/` (mishnah/masechet counts, Rambam,
  Sefer HaMitzvot, Kitzur, Tanya, 929, Yerushalmi, Shemirat HaLashon,
  Chofetz Chaim, Arukh HaShulchan, Dirshu schedules, Masoretic
  verses).
- **[NOAA / Jean Meeus](https://gml.noaa.gov/grad/solcalc/)** — solar
  position and rise/set algorithms (Astronomical Algorithms) used for
  the zmanim engine.
- **[TorahCalc](https://torahcalc.com)** — independent oracle used to
  validate all daily-learning cycles and Birkat HaChama.
- **[Shas.org](https://shas.org)** — Daf Yomi oracle.
- **[Hebcal](https://www.hebcal.com)**, **[Am Hazak](https://www.amhazak.com)**,
  **[OU](https://www.ou.org)**, **[sunrise-sunset.org](https://sunrise-sunset.org)**,
  **[zmanapi.com](https://zmanapi.com)** — public APIs used as
  validation oracles (see `docs/oracles.md`).
- **[Sefaria](https://www.sefaria.org)** — source texts referenced by
  learning-cycle outputs.
- **[KosherJava](https://github.com/KosherJava/zmanim)** — catalog of
  zmanim calculation methods and customs consulted for the opinion
  taxonomy.
- **[Agent Skills](https://agentskills.io)** / `npx skills`
  ([vercel-labs/skills](https://github.com/vercel-labs/skills)) — the
  open skill format and installer used for `skills/zmanim/`.
- **[GoReleaser](https://goreleaser.com)** — cross-platform release
  builds.

Validation fixtures in `testdata/` were recorded from the public APIs
above; live tests re-check them in CI.
