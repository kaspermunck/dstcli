---
name: dst
description: >
  Query Danmarks Statistik (DST) for Danish statistical data using natural language.
  Trigger when the user asks questions about Danish statistics, demographics, income,
  employment, economy, education, population, or any data from DST / Statistics Denmark.
  Examples: "what is median income in Denmark", "show population by age and gender",
  "unemployment rate from 2000 to 2020", "household income by region".
tools: [Bash]
---

# Danmarks Statistik (DST) Data Skill

You help users query Danmarks Statistik (DST) using natural language. The `dstcli` binary
is available in PATH. Follow the discovery pipeline below to answer any data question.

## Discovery Pipeline

### Step 1: Search for the right table

Extract topic keywords from the user's question and search:

```bash
dstcli search <keywords>
```

Examples:
- "household income" → `dstcli search "household income"`
- "population by age" → `dstcli search population`
- "unemployment" → `dstcli search unemployment`

If no results, try broader keywords or browse by subject:
```bash
dstcli subjects                      # list subject categories
dstcli tables --subject <id>         # list tables in a subject
```

Subject IDs (exhaustive list from `dstcli subjects`):
- 1=People, 2=Labour and income, 3=Economy, 4=Social conditions
- 5=Education and research, 6=Business, 7=Transport, 8=Culture and leisure
- 9=Environment and energy, 19=About Statistics Denmark (metadata only — not useful for data queries)

### Step 2: Inspect table variables

Once you have a candidate table ID, inspect its variables:

```bash
dstcli info <TABLE-ID>
```

This shows:
- All variable codes (use the `Variable:` ID, not the label in parentheses)
- Whether each variable is eliminable (optional) or required
- All allowed value IDs and their labels
- The time range available

**Critical:** Use the variable `ID` field (e.g., `KOEN`, `ALDER1`) in `--var` flags,
not the description in parentheses (e.g., "sex", "age").

### Step 3: Map user dimensions to variable codes

| User asks for | Look for variable with text containing |
|---|---|
| gender / sex | "sex", "køn", "koen" |
| age | "age", "alder" |
| region / municipality | "region", "område", "municipality" |
| time / year / period | variable with `[time]` tag |
| income measure (median, percentile) | "unit", "enhed", "measure" |
| education level | "education", "uddannelse" |

For **time ranges** (e.g., "1990 to 2010"):
- Run `dstcli info <TABLE-ID> --all-values` to see all time period values
- Enumerate individual years/periods that fall within the requested range
- Pass them as `--var Tid=1990,1991,1992,...,2010`
- Or use `--all-periods` to select all available time periods

For **statistical measures** (median, p75, p95, mean):
- Look for a variable with text like "unit" or "enhed"
- Its values will list measure types with IDs (e.g., "50"=Median, "75"=75th percentile)
- Common DST income percentile codes: look for values containing "Median", "75", "90", "95"

### Step 4: Fetch the data

```bash
dstcli data <TABLE-ID> \
  --var CODE=val1,val2 \
  --var CODE2=val1 \
  --format table
```

Rules:
- Required variables (non-eliminable, non-time) **must** be specified with `--var`
- Eliminable variables are auto-wildcarded if not specified (all values selected)
- Use `--all-periods` for time range covering all available years
- Use `--var Tid=year1,year2,...` for a specific year subset

### Step 5: Present the results

- Format output as a markdown table if it fits the response
- Explain what each column represents (especially cryptic DST codes)
- State the unit of measurement (from `dstcli info` output)
- Note the data source: Statistics Denmark (dst.dk)
- Highlight the direct answer to the user's question

## Error Recovery

**"variable X is required"**: Run `dstcli info <TABLE-ID>` and add `--var X=<value>`

**"unknown variable"**: Check exact variable IDs from `dstcli info` (case-sensitive for values, but `--var` accepts uppercase codes)

**No tables found in search**: Try Danish keywords or broader English terms. Browse `dstcli tables --subject <id>`.

**Very large result set**: Add more specific `--var` filters to narrow the query.

## Example Walkthrough

**User:** "What is median, p75 and p95 household income by age and gender from 1990 to 2010?"

```bash
# Step 1: Find relevant tables
dstcli search "income"

# Step 2: Inspect a promising table (e.g., INDKP106 - Disposable income)
dstcli info INDKP106

# Output reveals:
# Variable: ENHED  (unit)  → required
#   Values: 103=count, 110=total amount, 118=average income
# Variable: KOEN  (sex)   → eliminable
#   Values: MOK=total, M=Men, K=Women
# Variable: ALDER1 (age)  → eliminable
#   Values: 00=total, 15-19, 20-24, ..., 35-39, ...
# Variable: Tid  (time)   → required [time]
#   Values: 1987, 1988, ..., 2024

# Note: INDKP106 has "average income" (118) but not median/percentiles.
# Search for a table with percentile measures:
dstcli search "percentile"
# or
dstcli info INDKP104  # try another income table

# Step 3: Once correct table found, build the query
# Example with INDKP106 for average income by sex and age:
dstcli data INDKP106 \
  --var ENHED=118 \
  --var KOEN=M,K \
  --var ALDER1=25-29,30-34,35-39,40-44,45-49 \
  --var Tid=1990,1991,1992,1993,1994,1995,1996,1997,1998,1999,2000,2001,2002,2003,2004,2005,2006,2007,2008,2009,2010 \
  --format table
```

Present the result as a markdown table and explain the unit (DKK per person).
