# dstcli

A command-line tool for querying [Danmarks Statistik (DST)](https://www.dst.dk/en) — Statistics Denmark's public data API — plus a Claude Code skill that lets you ask questions in natural language.

## Install

Via Homebrew (recommended):

```sh
brew install kaspermunck/tap/dstcli
```

From source:

```sh
go install github.com/kaspermunck/dstcli@latest
```

## Claude Code skill

A [Claude Code](https://claude.com/claude-code) skill ships inside the Homebrew formula. After `brew install`, enable it once with the symlink Homebrew prints in its caveats:

```sh
mkdir -p ~/.claude/skills && ln -sfn "$(brew --prefix dstcli)/share/dstcli/skill" ~/.claude/skills/dst
```

Re-run `brew upgrade dstcli` to update both the binary and the skill atomically.

## CLI reference

All commands support `--lang en|da` (default: `en`) and `--format table|json|csv` (default: `table`).

### `dstcli subjects`

List all top-level statistical subjects.

```
$ dstcli subjects

ID  Description               Has Sub-Subjects
--  -----------               ----------------
1   People                    yes
2   Labour and income         yes
3   Economy                   yes
...
```

### `dstcli tables [--subject <id>]`

List available tables, optionally filtered by subject ID.

```
$ dstcli tables --subject 2

ID        Description                          Unit  First Period  Latest Period  Updated
--        -----------                          ----  ------------  -------------  -------
INDKP106  Disposable income                    -     1987          2024           2025-12-01
INDKP102  Income, total                        -     1987          2024           2025-09-19
...
```

### `dstcli search <query>`

Search tables by keyword (client-side match on table descriptions).

```
$ dstcli search "household income"

ID      Description                               Unit               First Period  Latest Period
--      -----------                               ----               ------------  -------------
FU19    Average household income and consumption  DKK per household  2015          2024
SILC80  Change in household income                -                  2021          2025
```

### `dstcli info <table-id> [--all-values]`

Show a table's variables, value codes, and time range. This is the key command for understanding what filters to apply.

```
$ dstcli info INDKP106

Table:   INDKP106
Name:    Disposable income
Unit:    -
Updated: 2025-12-01

Variable: ENHED  (unit)
  Eliminable: no
  Value ID  Label
  --------  -----
  103       Persons in the group (number)
  110       Amount of income (DKK 1.000)
  118       Average income for persons in the group (DKK)

Variable: KOEN  (sex)
  Eliminable: yes
  Value ID  Label
  --------  -----
  MOK       Men and women, total
  M         Men
  K         Women

Variable: ALDER1  (age)
  Eliminable: yes
  ...

Variable: Tid  (time) [time]
  Eliminable: no
  Value ID  Label
  --------  -----
  1987      1987
  ...
  2024      2024
```

Use `--all-values` to show all allowed values without truncation.

### `dstcli data <table-id> [flags]`

Fetch data from a table.

```
$ dstcli data INDKP106 \
    --var ENHED=118 \
    --var KOEN=M,K \
    --var ALDER1=35-39,40-44 \
    --var Tid=2010,2015,2020

region       unit                                           sex    age          income interval  time  Value
------       ----                                           ---    ---          ---------------  ----  -----
All Denmark  Average income for persons in the group (DKK)  Men    35-39 years  All              2010  250464
All Denmark  Average income for persons in the group (DKK)  Men    35-39 years  All              2015  291234
...
```

**Flags:**

| Flag | Description |
|---|---|
| `--var CODE=val1,val2` | Filter a variable (repeatable). Get codes from `dstcli info`. |
| `--all-periods` | Select all available time periods |
| `--format table\|json\|csv` | Output format (inherited from root) |

**Variable selection rules:**
- Variables marked `Eliminable: no` (other than time) are **required** — you must pass `--var CODE=<value>`
- Eliminable variables are automatically wildcarded if not specified
- The time variable is required unless you pass `--all-periods`

---

## Workflow example

```bash
# 1. Find tables about income
dstcli search "disposable income"

# 2. Inspect the table to understand its variables
dstcli info INDKP106

# 3. Fetch average income for men and women aged 35-44, 2010-2020
dstcli data INDKP106 \
  --var ENHED=118 \
  --var KOEN=M,K \
  --var ALDER1=35-39,40-44 \
  --var Tid=2010,2011,2012,2013,2014,2015,2016,2017,2018,2019,2020

# Output as CSV
dstcli data INDKP106 \
  --var ENHED=118 \
  --var KOEN=M,K \
  --var ALDER1=35-39 \
  --all-periods \
  --format csv > income.csv
```

---

## Releasing

To publish a version, change the number in `VERSION` and merge it to `main`. The release workflow
tests, tags, publishes the binaries and updates the Homebrew formula. Don't create tags or GitHub
releases by hand. If the run fails, re-run its failed jobs. Never reuse a published number.

## Acknowledgements

`dstcli` accesses data from [Danmarks Statistik](https://www.dst.dk) (Statistics Denmark) via the [StatBank API](https://www.dst.dk/da/Statistik/brug-statistikken/muligheder-i-statistikbanken/api).

`dstcli` is an independent open-source tool and is not affiliated with or endorsed by Danmarks Statistik.

### Attribution requirement

Danmarks Statistik publishes its data under [Creative Commons CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). You may use it freely for any purpose — including commercial — **as long as you credit the source**. The required attribution form:

> Source: Statistics Denmark, [dst.dk](https://www.dst.dk)

Or in Danish:

> Kilde: Danmarks Statistik, [dst.dk](https://www.dst.dk)

This applies to the data, not to the tool. Using `dstcli` in a private workflow with no published output requires no attribution.

## License

This software is released under the [MIT License](LICENSE). The statistical data it fetches is published by Danmarks Statistik under CC BY 4.0 (see Acknowledgements above).
