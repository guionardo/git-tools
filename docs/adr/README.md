# ADR index

Architecture Decision Records for `git-tools`. One decision per file, numbered, immutable once accepted: to change a decision, add a new ADR that supersedes the old one and mark the old one as `Superseded by NNNN`.

| ADR | Decision | Status |
|-----|----------|--------|
| [0001](0001-purpose-and-scope.md) | Purpose and scope: opinionated git tools as library and CLI | Accepted |
| [0002](0002-public-package-per-tool.md) | One public package per tool under `tools/<command>` | Accepted |
| [0003](0003-git-prefixed-executable-names.md) | Ship `git-<name>` executables; thin `cmd/git-<command>` wrappers | Accepted |
| [0004](0004-runner-seam.md) | All git execution goes through `gitx.Runner` | Accepted |
| [0005](0005-stdlib-first.md) | Standard library first; no CLI/config/color frameworks | Accepted |
| [0006](0006-error-and-exit-code-contract.md) | Sentinel errors, exit codes, and safety invariants for mutating tools | Accepted |
| [0007](0007-testing-strategy.md) | Table tests with fake runners; real git only in temp repositories | Accepted |
| [0008](0008-porting-and-provenance.md) | Port sources, rewrite paths, `gitx` is the merged plumbing package | Accepted |
| [0009](0009-distribution-and-installation.md) | GoReleaser builds; per-user bin directory on `PATH` | Accepted |
| [0010](0010-friendly-installer-command.md) | `git tools install` installer with checksummed downloads and PATH guidance | Accepted |
| [0011](0011-installer-only-distribution.md) | GitHub Releases + installer only; no package-manager channels in v1 | Accepted |
| [0012](0012-quality-gates.md) | Format, lint, modernize and test gates before commit and in CI | Accepted |
| [0013](0013-testify-assertions.md) | `testify/require` for test assertions (test-only dependency) | Accepted |
| [0014](0014-public-api-stability.md) | Public API scope, pre-1.0 breaking-change rules and deprecation | Accepted |
| [0015](0015-signing-and-provenance.md) | Build provenance, macOS ad-hoc signing, SignPath for Windows | Accepted |
