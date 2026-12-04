# Changelog

All notable changes to this project are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Add user-facing changes under `Unreleased` and move them into a dated section when tagging.

## [Unreleased]

## [0.0.5] - 2026-12-04

### Added

- `git purge --json`: emits the plan on `--dry-run` or the execution report with `--yes`, for CI consumers.
- `git stats --no-merges` excludes merge commits from totals and per-author rows.
- Release archives and checksums carry GitHub build provenance attestations; macOS binaries are full ad-hoc signed.

### Changed

- GitHub releases publish the matching `CHANGELOG.md` section as the release description.
- `make build` validates `VERSION` (`dev` or `vX.Y.Z[-suffix]`) and `make version` prints the injected version.

### Fixed

- `git purge` refuses to run during bisect and multi-commit sequencer states, in addition to merges, rebases, cherry-picks and reverts.
- Deletion errors reported as `cannot lock ref` are classified as `ErrLocked`.
- Remote URL normalization accepts `ssh://…dev.azure.com`, `http://` remotes and scp-like URLs without a user.
- `.git/config` parsing keeps every remote URL, exposes `pushurl`, unquotes values and merges repeated `[remote]` sections.

## [0.0.4] - 2026-12-04

### Added

- `git tools` command group: `install`, `update`, `uninstall` and `list`, with checksum-verified downloads, `--from` offline installs, `--dir` and `--dry-run`.
- Release pipeline: GoReleaser builds one archive per OS/arch containing every `git-*` binary, with checksums, published from `v*` tags.

## [0.0.3] - 2026-12-04

### Fixed

- `gitx.NewRunner` rejects git older than 2.31 with `ErrGitTooOld` instead of failing later in `GitPath`.

## [0.0.2] - 2026-12-04

### Added

- `git stats`: repository totals and per-author aggregates with `--since`, `--until`, repeatable `--author`, `--branch` and `--json`.
- `git purge`: deletes local branches merged into a target, with preflight checks, branch protections, `--dry-run`, confirmation or `--yes`, `--protect` globs and partial-failure exit code `2`.

### Fixed

- `gitx.Root` and `gitx.GitPath` return OS-native paths on Windows instead of git's forward-slash output.
- Windows CI checkouts use LF line endings, so formatting checks no longer report whole-file diffs.

### Changed

- CI installs golangci-lint once through the cached action and reuses it for format and lint.
- GitHub Actions bumped to Node 24 releases (`checkout@v7`, `setup-go@v7`, `golangci-lint-action@v9`).

## [0.0.1] - 2026-12-04

### Added

- `git url`: prints a repository's normalized HTTPS remote URL; `--open`, `--remote`, `--directory`.
- `gitx` package: the `Runner` seam over the git binary, repository discovery (`Root`, `GitPath`), `.git/config` remote parsing, remote URL normalization (HTTPS, SSH, scp-like, Azure), commit statistics and summaries.
- Project documentation: tool catalog, roadmap, architecture and ADRs.

### Build

- Commands build into `bin/` with the version injected from the tag at HEAD (`dev` fallback).
- Quality gates: Makefile targets, golangci-lint configuration, pre-commit and commit-msg hooks, CI matrix on Linux, macOS and Windows.
- `testify/require` adopted for test assertions (test-only dependency).

[Unreleased]: https://github.com/guionardo/git-tools/compare/v0.0.5...HEAD
[0.0.5]: https://github.com/guionardo/git-tools/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/guionardo/git-tools/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/guionardo/git-tools/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/guionardo/git-tools/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/guionardo/git-tools/releases/tag/v0.0.1
