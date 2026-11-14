# jewish-zmanim

Dependency-free Go implementation of the Hebrew calendar and Jewish
time-keeping (zmanim). Stdlib only — no external runtime libraries.

Calculates: Hebrew/Gregorian/JDN/Julian date conversion, molad and
Rosh Chodesh (all four dechiyot), sunrise/sunset and ~80 zmanim methods
across major customs (GRA, Magen Avraham, Ahavat Shalom, Ateret Torah),
holidays and fasts (Israel vs Diaspora, candle lighting, havdalah),
Parashat HaShavua (double portions, special Shabbatot), Daf Yomi
(2,711-page cycle), Omer count, and Shmita/Yovel indicators.

Ships as a universal Agent Skill (`skills/zmanim/`) plus a static CLI
binary for macOS, Linux, and Windows.

## Install

```sh
# from source (needs Go)
go install github.com/lstep/jewish-zmanim/cmd/zmanim@latest

# prebuilt binary (macOS/Linux)
curl -fsSL https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.sh | sh

# prebuilt binary (Windows PowerShell)
irm https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.ps1 | iex

# as an agent skill (any agent supporting the Agent Skills spec)
npx skills add lstep/jewish-zmanim@zmanim        # add -g for global
```

The IANA timezone database is embedded, so `--tz America/New_York` works
everywhere including Windows.

## Usage

```sh
zmanim date 2024-04-23                                   # -> 15 Nisan 5784
zmanim convert 15 Nisan 5784                             # -> 2024-04-23
zmanim zmanim 2024-04-23 --lat 40.7128 --lon -74.006 --tz America/New_York
zmanim zmanim 2024-04-23 --opinion mga-72                # gra|mga|mga-72|ahavat-shalom|ateret-torah
zmanim holidays 5784 --israel --times                   # festivals/fasts + candle/havdalah
zmanim parsha --year 5784 --israel                      # full weekly schedule
zmanim daf 2024-04-23                                   # Daf Yomi
zmanim learning 2024-04-23                              # Mishna/Perek/Nach Yomi, Psalms, Daf-a-Week
zmanim hachama --year 5797                              # Birkat HaChama (next 2037-04-08)
zmanim omer 2024-04-23                                  # Omer + Shmita/Yovel
zmanim methods                                          # all method IDs
zmanim explain tzeit-7.083                              # method documentation
zmanim docs                                             # regenerate docs/
```

All commands accept `--json`. Flags may appear before or after dates.
Default location is Jerusalem.

## Documentation

- `docs/zmanim.md` — every calculation method, generated from the registry
- `docs/calendar.md` — calendar math, molad, dechiyot
- `docs/customs.md` — full opinion taxonomy
- `docs/observances.md` — parsha/daf/omer/holiday rules
- `docs/cli.md`, `docs/oracles.md` — CLI reference and validation sources
- `RESEARCH.md` — the underlying research spec
- `skills/zmanim/SKILL.md` — agent-facing usage guide

## Development

```sh
go build ./...              # build
go test ./...               # offline unit + golden-oracle tests
go test -tags=live ./...    # live oracle tests (Hebcal, Shas.org)
go vet ./... && gofmt -l .
```

Golden fixtures in `testdata/` are recorded from public APIs; live tests
re-fetch them weekly in CI. See `docs/oracles.md` for sources and
tolerances.

## Releases

Tagged `v*` releases build via GoReleaser: darwin/linux/windows ×
amd64/arm64 (+linux armv7), tar.gz/zip archives with SHA256SUMS.
