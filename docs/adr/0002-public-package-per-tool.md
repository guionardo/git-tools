# 0002. One public package per tool

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** Third-party Go programs must be able to use the tools directly, not by shelling out. That rules out making the tools thin CLI-only wrappers. It also constrains where shared types may live, because a public function signature that mentions an `internal/` type cannot be used outside the module.

## Decision

- Each tool is a public package at `tools/<command>`, import path `github.com/guionardo/git-tools/tools/<command>`.
- Shared plumbing lives in the public package `gitx` (`github.com/guionardo/git-tools/gitx`): git runner, `.git/config` parsing, remote URL normalization, commit statistics.
- Nothing a consumer needs is placed under `internal/`. `internal/` is reserved for code that never appears in an exported signature (for example, test-only helpers).
- Each package is independently versioned by the module's SemVer; exported structs, functions and sentinel errors are API.

## Consequences

- The API surface is a maintenance commitment: exported names must be deliberate, documented, and changed only through a new major version.
- Tests exercise packages through their public API, which doubles as consumer documentation.
- The CLI layer cannot hide required functionality: if the shell needs it, the package exposes it.
- Naming is chosen once per package (see ADR 0003 for the command side) and is expensive to change later.
