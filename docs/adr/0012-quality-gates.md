# 0012. Quality gates: format, lint, modernize, test

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** The tools are destructive and will be consumed as a public Go API. gs-dev already uses golangci-lint with a heavy linter set (dupl, cyclop, funlen, lll, testifylint, …) and gofmt/goimports/golines; the git-purge code is stdlib-only and unopinionated. A new repository needs a gate that catches real defects without turning every trivial commit into a style debate.

## Decision

Toolchain: Go 1.27.x (latest patch) and golangci-lint v2 (2.14 verified locally).

Formatting (`.golangci.yaml` formatters): `gofmt` (with `-s`) and `goimports`, grouping `github.com/guionardo/git-tools` imports locally. Formatting is not a review topic; it is mechanical.

Linting: a deliberately small set of defect-oriented linters — `errcheck`, `govet`, `staticcheck`, `unused`, `ineffassign`, `misspell`, `errorlint`, `bodyclose`, `unconvert`, `usetesting`, plus `modernize`. Style-only linters (`lll`, `dupl`, `funlen`, `wsl`) are not enabled; they add noise without catching bugs. New linters need a concrete class of defects they prevent.

Modernization: `modernize` in golangci-lint plus `go fix ./...` (Go 1.27 runs analyzers with safe fixes). New code should use current idioms (range-over-func, `slices`/`maps`, `any`, `min`/`max`, `t.TempDir`, `errors.Is`).

Gates:

- `make check` = `golangci-lint fmt --diff ./...` → `golangci-lint run ./...` → `go test ./... -count=1`.
- `.githooks/pre-commit` (installed with `make hooks`, which sets `core.hooksPath`) runs the same gate when staged files include `*.go`; it skips repos without `go.mod` and non-Go commits.
- CI (Phase 1 of the roadmap) runs the same commands on Linux, macOS and Windows.
- `make fix` applies modernizers, lint fixes and formatting; developers fix locally rather than in review.
- `git commit --no-verify` remains available for emergencies, but CI enforces the gate unconditionally.

## Consequences

- Contributors need `golangci-lint` installed; the hook fails with a clear message if it is missing. `make` is a convenience, not a requirement — the hook calls the tools directly, so Git for Windows users can commit without make.
- The hook checks the working tree, not the staged snapshot; CI is the authoritative check.
- Tests run on every Go-touching commit, which will get slower as the suite grows; if that becomes painful, the hook can be reduced to format+lint and tests left to CI (supersede this ADR rather than silently weakening it).
- Keeping the linter set small means fewer false positives to suppress and less churn when the toolchain updates.
- Formatting via `golangci-lint fmt` means the formatter version travels with the linter version; pinning golangci-lint in CI keeps output stable.
