# 0013. Testify for test assertions

- **Status:** Accepted
- **Date:** 2026-12-04
- **Amends:** ADR 0007 (testing strategy)
- **Context:** ADR 0007 chose stdlib assertions to keep the dependency count at zero. The project owner opted to use `testify` instead: `require` gives clearer failure output (`ErrorIs`, equality diffs, `Contains`) and gs-dev already depends on it, so the house style is familiar. The dependency can be confined to test files.

## Decision

- Tests use `github.com/stretchr/testify/require` for assertions. `assert` is allowed only where a test should continue after a failed check.
- `testify` is a **test-only dependency**: no runtime package imports it, and released binaries remain stdlib-only.
- Mocking stays hand-written: `Runner` fakes implement the interface; `testify/mock` is not used.
- Everything else in ADR 0007 stands: table-driven tests, fake runners for units, real git in `t.TempDir()` for integration, no assertions against this checkout's own metadata.
- Existing stdlib-style tests may be converted when they are next touched. The `gitx` tests were converted in the same change that added the dependency.

## Consequences

- `go.mod`/`go.sum` gain `testify` (v1.12.1 at the time of writing) and its indirect module; CI downloads it, released binaries are unaffected.
- Test failures show diffs and stack traces instead of a single formatted line.
- One more dependency to keep current; it is dev-only, so a supply-chain issue cannot reach users of the tools.
- The stdlib-only claim in ADR 0005 continues to apply to runtime code; it is not a test-dependency policy.
