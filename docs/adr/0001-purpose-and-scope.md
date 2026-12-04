# 0001. Purpose and scope

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** The repository starts empty but two existing projects contain relevant code: `git-purge-branches` (one working tool, branch `gsd/phase-01-safe-bulk-purge-core-mvp`) and `guionardo/gs-dev` (`internal/git` plumbing). A third reference exists: `tj/git-extras`, a large set of small bash commands. The owner wants a curated Go toolkit rather than a full clone of any of them.

## Decision

Build an opinionated git tooling repository that is simultaneously:

1. a set of commands invoked as `git <name>` (git-extras model), and
2. a library of importable Go packages, one per tool.

`git-extras` is an inventory and behavior reference, not a porting mandate. `git-purge-branches` and gs-dev's `internal/git` are the only code sources. Which git-extras commands get implemented is decided later, per tool; [`catalog.md`](../catalog.md) records the candidates and their overlap with existing code.

## Consequences

- The catalog, not the upstream repository, is the authoritative list of tools in scope.
- Partial coverage of git-extras is the expected end state.
- Every implemented tool must be useful both from the shell and from Go code; a tool that only works as a CLI is out of scope.
