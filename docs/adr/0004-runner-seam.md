# 0004. All git execution goes through `gitx.Runner`

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** Tools must be testable without a real repository and usable with an alternative implementation (instrumented, in-memory, remote). Scattering `exec.Command("git", …)` through packages makes both impossible and leaks command strings into public APIs. The source code in `git-purge-branches` already uses a `Runner` interface; gs-dev does not.

## Decision

- `gitx.Runner` is the only seam that executes git. Its methods are git primitives (`ListHeads`, `IsAncestor`, `CurrentBranch`, `SymbolicHead`, `DefaultBranch`, `WorktreeBranches`, `GitVersion`, `DeleteBranch`, `InsideWorkTree`, `IsBare`, `IsMergeInProgress`, `ResolveRef`, `RefExists`), not whole tools.
- One `exec`-based adapter implements it, with options for working directory and verbose logging of each invocation.
- No package outside `gitx` imports `os/exec` for git work. gs-dev code being ported is routed through the interface.
- Tool packages accept a `gitx.Runner` in their options or constructor; tests inject fakes.
- Adding a git operation means: interface method, adapter implementation, fake in tests. That is intentional friction.

## Consequences

- Tests are fast and hermetic; integration tests are the only ones that need real git.
- The seam can be backed by wrappers (logging, tracing, retries) without touching tools.
- The interface must stay primitive. Convenience helpers belong in tool packages or free functions, not in `Runner`.
- `gitx` grows as tools need new primitives; it must not absorb tool-specific logic.
