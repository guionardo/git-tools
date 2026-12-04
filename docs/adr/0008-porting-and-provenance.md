# 0008. Porting sources and provenance

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** There is no implementation in this repository yet. Two of the owner's projects contain code worth absorbing, and a third (git-extras) is a behavioral reference. Source layouts and dependencies do not match this repository's design, so straight copying is not viable.

## Decision

Sources:

- **`git-purge-branches`** — the implementation is on the local branch `gsd/phase-01-safe-bulk-purge-core-mvp` in `~/dev/git-purge-branches`. Only `main`, which is empty, is published to GitHub. Read the local clone.
- **`guionardo/gs-dev` `internal/git`** (branch `develop`) — `.git/config` parsing, remote URL normalization (generic + Azure), branch helpers, commit statistics, release lookup.
- **`tj/git-extras`** (MIT) — behavior reference only; its command list is catalogued in [`catalog.md`](../catalog.md).

Rules:

- Import paths are rewritten to `github.com/guionardo/git-tools/...` as code moves.
- git-purge's `internal/git` and gs-dev's `internal/git` merge into one package, `gitx`; no parallel plumbing packages.
- gs-dev's direct `exec.Command` calls are routed through `gitx.Runner`; its dependencies on `internal/logging` and `github.com/guionardo/go/flow` are replaced with stdlib (`log/slog`, loops).
- Code is ported to fit the target APIs (options structs, injected writers), not pasted with shims.
- Ported behavior is verified by tests before the source is considered retired.

## Consequences

- The upstream projects keep working; nothing is deleted or moved there.
- The catalog remains the single inventory of what exists, what is planned and what overlaps.
- Porting is a rewrite with intent, which costs more up front than copying but avoids carrying two architectures.
