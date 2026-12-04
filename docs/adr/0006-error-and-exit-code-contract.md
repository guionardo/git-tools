# 0006. Error, exit-code and safety contract

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** Most tools delete or rewrite history. A wrong default destroys work; a silent partial success hides it. The ported `git-purge-branches` already established a contract that must survive the move to packages and the addition of new tools.

## Decision

Errors:

- Packages define sentinel errors (`ErrUsage`, `ErrPartial`, `ErrNotMerged`, `ErrCheckedOut`, `ErrLocked`, `ErrDeleteFailed`, …) and wrap them with `%w`.
- Callers decide behavior with `errors.Is`; string matching on git output happens only inside `gitx` when classifying an error.
- Packages return errors and results; they never print and exit.

Exit codes (CLI layer):

- `0` success.
- `1` usage, preflight or operational error.
- `2` partial failure: some elements succeeded, some did not.

Safety pipeline for mutating tools:

1. Preflight repository state (inside work tree, not bare, no merge/rebase/cherry-pick/revert in progress, target resolvable; detached or unborn HEAD requires an explicit target).
2. Enumerate candidates without mutating.
3. Classify against protections: current branch, default branch, `origin/HEAD`, worktree-checked-out branches, built-ins, user-supplied names/globs.
4. Build an immutable, inspectable plan; `--dry-run` stops here.
5. Require confirmation on a TTY; non-interactive runs require `--yes`.
6. Execute with `git branch -d` (never `-D`), continue past individual failures, report each outcome.
7. Exit per the table above.

Additional invariants:

- No flag may bypass protection or merge checks; `--force` is accepted for compatibility but does not weaken safety.
- Tools must be idempotent-safe: rerunning after a partial failure must not compound the damage.
- Destructive tools name their target explicitly in output.

## Consequences

- The shell script idiom of `|| true` cannot hide failures: partial success is a distinct exit code.
- Every new mutating tool must reuse the pipeline and document any deviation.
- Library consumers get structured results, not just an error, so they can render their own summaries.
