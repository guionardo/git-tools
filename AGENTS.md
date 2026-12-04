# AGENTS.md

Opinionated git tooling for developers: a reusable library plus CLI commands that wrap the real `git` binary. Origin `github.com/guionardo/git-tools`, branch `main`. Inspired by [tj/git-extras](https://github.com/tj/git-extras).

## Current state

- Phase 1 (bootstrap) done locally: module `github.com/guionardo/git-tools` (`go 1.27`, `toolchain go1.27.4`), Makefile, git hooks, CI matrix. Phase 2 complete (`gitx`). Phase 4 complete: `git url`, `git stats` and `git purge`. Phase 5 in place: GoReleaser config + `v*` release workflow, and the `git tools` installer (`cmd/git-tools`, `tools/install`). Next: verify a tagged release, then backlog tools (Phase 6).
- Runtime code is stdlib-only; `testify/require` is the single dependency and is test-only (ADR 0013). Keep `go.sum` committed.
- Update this file once real tools and commands exist.

## Code being ported

Full inventory of commands, flags and reusable primitives: [`docs/catalog.md`](docs/catalog.md). Sequence: [`docs/roadmap.md`](docs/roadmap.md). Design rationale: [`docs/architecture.md`](docs/architecture.md); decisions: [`docs/adr/`](docs/adr/README.md); deferred work and risks: [`docs/backlog.md`](docs/backlog.md). Read the source before copying; rewrite import paths to `github.com/guionardo/git-tools/...`.

- **git-purge-branches** — the code lives on local branch `gsd/phase-01-safe-bulk-purge-core-mvp` in `~/dev/git-purge-branches`. Only `main` is pushed to origin and it is empty, so `git clone -b <branch>` from GitHub fails; read the local clone.
  - Shape: `main.go` (version via `-X main.version`, exit codes), `cmd/root.go` (`Execute(version)` + stdlib `flag` dispatcher), `internal/{preflight,branch,plan,protect,execute,report}`, `internal/git` (`Runner` seam).
  - Zero module dependencies, `go 1.27` / `toolchain go1.27.2`.
- **gs-dev `internal/git`** (`github.com/guionardo/gs-dev`, branch `develop`) — ~1000 lines: `.git/config` parsing (`GitConfig`/`GitConfigRemote`), remote URL → HTTPS (`internal/git/url_parsers`), branch/remote helpers, `git log`-based stats, release helpers.
  - Its `internal/git` collides with git-purge's `internal/git`; merge into one package instead of keeping two.

## Architecture rules

- Every git invocation goes through the shared runner (`gitx.Runner` in the public `gitx` package); no other production package imports `os/exec` (tests inject fake runners). gs-dev's direct `exec.Command` calls must be routed through it when ported.
- Library packages take a runner as a dependency and never read `os.Args`/call `os.Exit`; CLI-only concerns stay in `cmd`/`main`.
- Follow the git-extras invocation model: commands ship as `git-<name>` executables on `PATH` so `git <name>` works, while the same behavior stays callable from the library.
- Each tool is its own public package under `tools/<command>` (`github.com/guionardo/git-tools/tools/<command>`), importable by third-party Go programs. Never put a tool package under `internal/`. Exported identifiers in `gitx`/`tools/*` are API; `cmd/*` and `internal/*` are not (ADR 0014).
- No tool implementation starts before an agreed use-case note at `docs/tools/<tool>.md` (problem, invocation/flags, outputs, safety, library API, edge cases, out of scope). Core `gitx` plumbing is exempt.
- Shared plumbing (`gitx`: runner, config/remote parsing, URL parsing, stats) must also be public, since tool package APIs expose its types; `internal/` would make those APIs unusable outside the module.
- Expected layout: `tools/<command>/` public logic, `gitx/` shared plumbing, `cmd/git-<command>/` thin `main` that parses flags and calls the package. Package APIs take an options struct + injected `io.Writer`/runner, return errors, and never read `os.Args`, call `os.Exit`, or print directly.
- Errors wrap package sentinels (`ErrUsage`, `ErrPartial`, `ErrNotMerged`, …) and behavior is selected with `errors.Is`. Exit codes: 1 = usage/preflight, 2 = partial failure.
- stdlib-first: no cobra/viper/color packages; CLI stays stdlib `flag` + subcommand dispatch unless the command tree clearly outgrows it. gs-dev's `internal/logging` and `github.com/guionardo/go/flow` do not exist here — replace with `log/slog` and plain loops.

## Tests and tooling

- Table-driven tests with fake `Runner`s; `t.TempDir()` for filesystem fixtures; assertions via `testify/require` (test-only dependency, ADR 0013). Mocking stays hand-written.
- Tests that need a real repository must build a temp repo or skip in CI (gs-dev skips when a `GITHUB*` env var exists); never assert against this checkout's own git metadata.
- Commit messages: Conventional Commits (`type(scope): subject`, e.g. `feat(gitx): add runner`), enforced by `.githooks/commit-msg`; `make hooks` also installs `.gitmessage` as the commit template. Types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.
- `CHANGELOG.md` follows Keep a Changelog: add user-facing changes under `## [Unreleased]` and move them into a dated section when tagging.
- Before committing: `make fix` (modernize → lint autofix → format), then `make check` (format diff → lint → `go test ./... -count=1`). `make hooks` installs `.githooks/pre-commit`, which runs the same gate when staged files include Go code. Config lives in `.golangci.yaml` (gofmt + goimports, defect-focused linters, `modernize`).
- `make build` writes commands to `bin/` with `-X main.version` set from the tag at HEAD, falling back to `dev`; override with `make build VERSION=v1.2.3` (validated; `make version` prints it). Releases inject the release tag the same way.
- Release builds: GoReleaser, `CGO_ENABLED=0`, linux/darwin/windows × amd64/arm64, binaries named `git-<command>`; install targets are per-user directories on `PATH` (ADR 0009).
- User-facing install is `git tools install` from the `git-tools` binary: checksum-verified downloads (or `--from`), per-user target, PATH guidance printed but never applied silently (ADR 0010). No package-manager channels in v1 (ADR 0011).
- Go 1.27.x on this machine; keep `go`/`toolchain` directives matching the code. Runtime requires git >= 2.31; `gitx.NewRunner` rejects older versions (`ErrGitTooOld`).
