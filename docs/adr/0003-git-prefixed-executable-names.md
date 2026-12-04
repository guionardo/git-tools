# 0003. `git-<name>` executable names

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** Git resolves `git <name>` by looking for an executable named `git-<name>` on `PATH`. git-extras is built entirely on this mechanism. The owner wants the same ergonomics in Go.

## Decision

- Every tool ships as a binary named `git-<command>` (for example `git-purge`), so users invoke `git purge`.
- The binary is a thin `main` under `cmd/git-<command>/` that parses flags, calls the corresponding `tools/<command>` package, and maps errors to exit codes. No domain logic lives in `cmd/`.
- The binary name is a public interface and is treated as such in reviews and release notes.
- Usage and help text are written in terms of what the user typed (`git purge`), not the binary name.
- A single multicall binary dispatching on `os.Args[0]` is explicitly deferred; it may replace per-tool binaries later without changing package APIs.

## Consequences

- Installation means placing the binaries on `PATH`; there is no plugin protocol or Git config registration to maintain.
- Renaming a command is a user-facing breaking change, not an internal refactor.
- Cross-platform builds must keep the `git-` prefix; release tooling builds one artifact per tool.
