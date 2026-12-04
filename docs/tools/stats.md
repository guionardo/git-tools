# Use case: statistics (`git stats`)

- **Status:** Implemented (`tools/stats`, `cmd/git-stats`)
- **Package:** `tools/stats` · **Binary:** `git-stats` · **Invocation:** `git stats`

## Problem

Developers want a quick, trustworthy picture of a repository's history: how many commits, how much churn, who contributed, and when. gs-dev has `git-stats` (commit parsing + summary); git-extras has `summary` (repo overview). Today the data is spread across ad-hoc `git log` invocations or gs-dev internals.

## Users and moments

- A maintainer checking activity before a release or retro.
- A contributor asking "how active is this project, and who works on it?"
- A script that needs the same numbers as JSON.

## Invocation

```
git stats [flags]

  -d, --directory <path>   repository directory (default ".")
      --since <date>       include commits on/after this date or timestamp
      --until <date>       include commits on/before this date or timestamp
      --author <pattern>   repeatable author filter (git --author syntax)
      --branch <ref>       history to read (default: current branch)
      --no-merges          exclude merge commits
      --json               emit JSON instead of the human table
  -h, --help               usage
      --version            build version
```

No positional arguments.

### Date parsing

Accepted formats: `YYYY-MM-DD` and RFC3339 (`2025-01-02T15:04:05Z07:00`).

- `YYYY-MM-DD` for `--since` means local midnight of that day.
- `YYYY-MM-DD` for `--until` means the **end** of that day (inclusive), so `--since 2025-01-01 --until 2025-01-31` covers the whole month.
- Invalid values fail before touching git: `invalid --since value "2025-13-01": expected YYYY-MM-DD or RFC3339`.

## Behavior

1. Create a `gitx` runner in `--directory` (expanding a leading `~`).
2. Read commits with `gitx.ReadStats` using the filter (dates, authors, branch).
3. Aggregate with `gitx.Summarize`.
4. Determine the display branch: `--branch` when given, otherwise `gitx.Runner.CurrentBranch` (empty when detached, shown as `(detached)`).
5. Determine the repository name from `gitx.LoadConfig`; a missing remote is not fatal (`---` in the header).
6. Print the human table or JSON to stdout. Exit `0` even when the range is empty (zeros / `"commits": 0`), so scripts can rely on success.

### Human output

```
Repository: git-tools (origin = https://github.com/guionardo/git-tools)
Branch:     main
Commits:    4
Files:      12
Lines:      +300 -40
First:      2026-01-01
Last:       2026-06-30

AUTHOR                       COMMITS  FILES  +LINES  -LINES  FIRST       LAST
Guionardo Furlan <g@x.com>         4     12     300      40  2026-01-01  2026-06-30
```

Aligned with `text/tabwriter`. When there are no commits: print the header and `No commits in the selected range.` instead of the author table.

### JSON output

One object, stable field names, times as RFC3339 (UTC):

```json
{
  "repository": "git-tools",
  "remote": "https://github.com/guionardo/git-tools",
  "branch": "main",
  "commits": 4,
  "changedFiles": 12,
  "insertions": 300,
  "deletions": 40,
  "first": "2026-01-01T00:00:00Z",
  "last": "2026-06-30T12:00:00Z",
  "authors": [
    {
      "name": "Guionardo Furlan",
      "email": "g@x.com",
      "commits": 4,
      "changedFiles": 12,
      "insertions": 300,
      "deletions": 40,
      "first": "2026-01-01T00:00:00Z",
      "last": "2026-06-30T12:00:00Z"
    }
  ]
}
```

`repository`, `remote` and `branch` are omitted (`""`) when unknown. Authors are ordered by commit count descending, then email, matching `gitx.Summarize`.

## Errors and messages

| Situation | Message (stderr) | Exit |
|-----------|------------------|------|
| Not a git repository | `not a git repository: <path>` | 1 |
| Invalid date | `invalid --since value "...": expected YYYY-MM-DD or RFC3339` | 1 |
| Invalid branch/ref | wrapped `git log` error | 1 |
| Write failure (closed pipe) | `write stats: <reason>` | 1 |

## Library API

```go
package stats

type Options struct {
    Dir     string
    Since   time.Time
    Until   time.Time
    Authors []string
    Branch   string
    NoMerges bool
    JSON     bool
    Runner  gitx.Runner
    Out     io.Writer
}

// Collect gathers and aggregates stats, without printing.
func Collect(ctx context.Context, r gitx.Runner, filter gitx.StatsFilter) (Report, error)

// Run prints the report; it never calls os.Exit.
func Run(ctx context.Context, opts Options) error
```

`Report` is the JSON shape above (same struct, `json` tags), so `Collect` is enough for library consumers who want data, and `Run` only adds formatting and output.

## Edge cases

- **Detached HEAD:** branch is shown as `(detached)`; stats still read HEAD.
- **No commits in range:** exit `0`, zeroed report, explicit message in human mode.
- **Bare repository:** works; `CurrentBranch` may be empty.
- **Merge commits:** counted like any commit by default, and the shortstat reflects the merge diff; `--no-merges` excludes them from totals and per-author rows.
- **Author matching:** passed through to `git --author`, so regex/`--author=Name <email>` semantics are git's.
- **Windows:** same flags; `~` expansion uses `os.UserHomeDir`.

## Out of scope (v1)

- Per-file effort/heatmap (`git-extras effort`), churn charts, or per-directory stats.
- Time-bucketed series (weekly/monthly) or CSV output.
- Changelog generation and release notes.
- Reading signed/annotated tag data.

## Test plan

- Unit: date flag parsing (date-only, RFC3339, invalid), report formatting (human header/table, empty range), JSON encoding.
- Integration (temp repositories): totals and per-author aggregation over known commits; `--since`/`--until` boundaries; repeatable `--author`; `--branch`; `--no-merges`; detached HEAD; bare repo; no commits in range.
- CLI: `--json` output decodes to the expected struct, help/version, invalid date and non-repository exit codes.
