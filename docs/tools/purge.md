# Use case: purge merged branches (`git purge`)

- **Status:** Implemented (`tools/purge`, `cmd/git-purge`)
- **Package:** `tools/purge` · **Binary:** `git-purge` · **Invocation:** `git purge`

## Problem

After merges, local branches pile up. Deleting them by hand is slow, and a careless `git branch -D` destroys unmerged work. The source project (`git-purge-branches`, branch `gsd/phase-01-safe-bulk-purge-core-mvp`) already encodes the safe pipeline: enumerate merged branches, protect the ones that must survive, show a plan, confirm, delete with `-d`, report partial failures.

## Users and moments

- A developer who just merged several PRs and wants the local branches gone.
- A maintainer cleaning a shared checkout who must not touch branches used by worktrees.
- A CI or scripted cleanup that passes `--yes` and inspects the exit code.

## Invocation

```
git purge [flags]

  -d, --directory <path>    repository directory (default ".")
      --target <ref>        merge target (default: auto-detect)
      --protect <patterns>  repeatable, comma-separated names/globs to keep
      --dry-run             print the plan, mutate nothing
      --yes                 confirm without prompting (required when stdin is not a TTY)
      --json                emit JSON instead of the human plan/report
      --verbose             echo every git invocation and exit status
  -h, --help                usage
      --version             build version
```

No positional arguments. The source tool's inert `--force` flag is **not** carried over: there is no force path in this tool.

## Behavior

1. **Preflight** (`gitx`): refuse bare repositories, require a work tree, refuse when a merge, rebase, cherry-pick, revert, bisect or multi-commit sequencer is in progress. Detached or unborn HEAD requires an explicit `--target`. Invalid `--protect` globs fail here.
2. **Resolve target**:
   - explicit `--target` → `ResolveRef` (must resolve to a commit);
   - otherwise `DefaultBranch` → `refs/remotes/origin/<branch>` when it exists;
   - otherwise the first existing of local `main`, `master`, `dev`;
   - otherwise fail with `no default target resolved; pass --target <ref>`.
3. **Enumerate**: every `refs/heads/*` branch whose tip is an ancestor of the target (`merge-base --is-ancestor`).
4. **Protect** (case-insensitive, additive):
   - current branch;
   - resolved target's short name;
   - branches checked out in any worktree;
   - built-ins `main`, `master`, `dev`, `develop`;
   - user patterns from `--protect` (glob syntax via `path.Match`).
5. **Plan**: a `Plan` with `Target`, `ToDelete`, `Skipped` (each with a reason: `current-branch`, `checked-out-in-worktree`, `protected`), and the sorted `Protected` list.
6. **Dry run** stops after printing the plan; nothing is mutated.
7. **Confirm**: `--yes` skips the prompt. Otherwise a TTY prompt (`Delete N branches? [y/N]`); a non-TTY without `--yes` fails as a usage error, and an explicit "no" aborts without erroring the summary.
8. **Execute** sequentially with `git branch -d -- <name>` (never `-D`); a failure does not stop the remaining deletions. Deletion errors are classified by `gitx` (`ErrNotMerged`, `ErrCheckedOut`, `ErrLocked`, `ErrDeleteFailed`).
9. **Report**: counts and names of deleted, failed and skipped branches.

### JSON mode

- `--dry-run --json` prints the `Plan` object and exits `0`; no prompt, no mutation.
- `--json` without `--dry-run` prints the `Report` object (plan, deleted, failed) and **requires `--yes`**: prompting would corrupt the JSON stream, so the command fails with `--json requires --yes unless --dry-run`.
- Failed deletions serialize as `{"branch": ..., "error": "<message>"}`; slices are always `[]`, never `null`.

### Exit codes

| Outcome | Exit |
|---------|------|
| Success, or nothing to delete | 0 |
| Usage/preflight/target/confirm-abort error | 1 |
| At least one deletion failed | 2 |

Deviations from the source tool, on purpose: missing `--yes` on a non-TTY and user-aborted confirmation exit `1` (usage), not `2`; `2` means only "partial deletion failure" now.

### Output

```
Target: refs/remotes/origin/main
Protected (4): main, master, dev, develop
To delete (3): feature/a, feature/b, fix/c
Skipped (2): feature/wip (protected), hotfix (checked-out-in-worktree)

Deleted: 2
  - feature/a
  - feature/b
Failed: 1
  - fix/c: branch not fully merged: ...
```

Dry run prefixes the plan with `Dry run — no changes will be made.` and ends with `Operations previewed above; no repository mutation performed.` `tabwriter` alignment, no color.

JSON example (dry run):

```json
{
  "target": "refs/heads/main",
  "toDelete": [{"fullRef": "refs/heads/feature/a", "short": "feature/a"}],
  "skipped": [{"branch": {"fullRef": "refs/heads/main", "short": "main"}, "reason": "current-branch"}],
  "protected": ["dev", "develop", "main", "master"]
}
```

## Library API

```go
package purge

type Options struct {
    Dir      string
    Target   string
    Protect  []string
    DryRun   bool
    Yes      bool
    Verbose  bool
    JSON     bool
    Runner   gitx.Runner
    Out      io.Writer
    In       io.Reader
    IsTTY    func() bool              // optional; default checks In
    Confirm  func(Plan) (bool, error) // optional; replaces the prompt
    Log      io.Writer                // optional; verbose stream (default stderr)
}

type Branch struct {
    FullRef string `json:"fullRef"`
    Short   string `json:"short"`
}

type Plan struct {
    Target    string    `json:"target"`
    ToDelete  []Branch  `json:"toDelete"`
    Skipped   []Skipped `json:"skipped"`
    Protected []string  `json:"protected"`
}

type Skipped struct {
    Branch Branch `json:"branch"`
    Reason string `json:"reason"` // current-branch | checked-out-in-worktree | protected
}

type Failure struct {
    Branch Branch
    Err    error
}

type Report struct {
    Plan    Plan      `json:"plan"`
    Deleted []Branch  `json:"deleted"`
    Failed  []Failure `json:"failed"`
}

// BuildPlan runs preflight, resolves the target and classifies branches.
func BuildPlan(ctx context.Context, r gitx.Runner, opts Options) (Plan, error)

// Execute deletes the plan's branches in order and reports outcomes.
func Execute(ctx context.Context, r gitx.Runner, plan Plan) Report

// Run builds, prints, confirms and executes. A non-empty Failed set means
// partial failure; callers map it to exit 2.
func Run(ctx context.Context, opts Options) (Report, error)
```

`Run` never calls `os.Exit`; the CLI maps `(Report, error)` to the exit-code table. The prompt is only reachable through an injected `IsTTY`/`Confirm`, so tests never block.

## Edge cases

- **Detached HEAD:** allowed only with `--target`.
- **Unborn HEAD:** allowed only with `--target`.
- **Bare repository:** refused before enumeration.
- **Operation in progress:** merge, rebase, cherry-pick, revert, bisect or sequencer state is refused; the user must finish or abort first.
- **No merged branches:** prints the plan, "Nothing to delete.", exit `0`; JSON mode emits a report with empty slices.
- **JSON without `--yes`:** fails with `--json requires --yes unless --dry-run`, exit `1`.
- **Worktree branch:** skipped and reported, even if the current checkout differs.
- **Case differences:** protection matching is case-insensitive, matching the source.
- **Windows:** same behavior; the binary ships as `git-purge.exe`.

## Out of scope (v1)

- Deleting one named branch (source phase 2).
- Squash/rebase merge detection (`--effort`-style flags).
- Remote prune (`fetch --prune`) and gone-branch detection (source phase 3).
- Any force mode, JSON output, or deleting remote branches.

## Test plan

- Unit: target resolution (explicit, origin/HEAD, local fallback, none), protection classification (current, worktree, built-ins, globs, case), plan immutability.
- Integration (temp repositories): merged/unmerged branches, worktree protection, detached/unborn HEAD with and without `--target`, bare repo refusal, merge-in-progress refusal, dry-run leaves branches intact, `--yes` deletion, partial failure exit `2` (e.g. a branch locked by checkout), confirmation abort, nothing-to-delete, JSON plan/report decoding and the `--yes` requirement.
- CLI: help/version, positional rejection, exit codes, `--verbose` output echoes git commands.
