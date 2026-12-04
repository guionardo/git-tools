# 0007. Testing strategy

- **Status:** Accepted (amended by ADR 0013: testify assertions allowed)
- **Date:** 2026-12-04
- **Context:** The tools are destructive and depend on git state. Tests must be hermetic, fast, and meaningful to consumers who call the same public API. The two source projects disagree on style: `git-purge-branches` is stdlib-only (`slices.Equal`, plain asserts), gs-dev uses `testify/require` and depends on the host repository.

## Decision

- Unit tests are table-driven, use stdlib `testing`, and inject a fake `gitx.Runner`; no repository is required.
- Integration tests create a real repository in `t.TempDir()`, run real git through the exec adapter, and skip when `git` is unavailable or the environment forbids it.
- Packages are tested through their exported API, mirroring consumer usage.
- New tests use `testify/require`; the stdlib-only assertion rule is superseded by ADR 0013.
- No test asserts against this checkout's own git metadata. Tests needing environment-specific behavior skip explicitly.
- `go test ./... -count=1` and `golangci-lint run --fix` are the baseline commands, exposed through a `Makefile`.

## Consequences

- A new git operation needs a fake implementation, which keeps the fake and the interface honest.
- Integration tests are the only ones that can catch regressions in git argument construction; they must cover every mutating path, including failure cases.
- Test output stays readable without assertion libraries.
