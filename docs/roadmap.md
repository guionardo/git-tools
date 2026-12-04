# Roadmap

Sequence, not calendar. Each phase ends with verifiable exit criteria. The full tool inventory lives in [`catalog.md`](catalog.md); decisions live in [`adr/`](adr/README.md); deferred items and risks live in [`backlog.md`](backlog.md).

## Status

No user-facing tools yet.

Phase 1 bootstrap exists locally: module `github.com/guionardo/git-tools` (`go 1.27`, `toolchain go1.27.4`), Makefile, git hooks, quality gates and a CI workflow. CI is unverified until the branch is pushed. No release pipeline.

Phase 2 complete: `gitx` implements the runner, repository discovery (`Root`, `GitPath`), `.git/config` parsing, remote URL normalization and commit statistics (`Log`, `ReadStats`, `ParseStats`, `Summarize`), all covered by integration and parser tests.

Phase 5 complete: GoReleaser builds per-command archives with checksums, the `v*` release workflow is in place, and `git tools install/update/uninstall/list` implement the installer (ADR 0010). Next: the first tagged release, then backlog tools from Phase 6.

`make check` is the gate: `golangci-lint fmt --diff` → `golangci-lint run` → `go test ./... -count=1`.

## Ground rules

1. **Use cases before code.** No tool is implemented until its use-case note is written and agreed: who runs it, the exact command and flags, inputs/outputs, error and exit behavior, library API sketch, out-of-scope list. Notes live in `docs/tools/<tool>.md`. The core plumbing (`gitx`) is exempt because it has no user-facing surface.
2. **Go 1.27, latest patch.** `go 1.27` directive, `toolchain go1.27.x` (1.27.4 is installed on the dev machine). No cgo (ADR 0009).
3. **Public API first.** Tools are packages under `tools/<command>`; CLIs are thin `cmd/git-<command>` wrappers (ADR 0002, 0003).
4. **One git seam.** All git execution goes through `gitx.Runner` (ADR 0004).
5. **Additive phases.** Each phase leaves the repository buildable and tested; nothing is half-ported.

## Phase 1 — Bootstrap

- `go mod init github.com/guionardo/git-tools`; `go 1.27` / latest `toolchain`; commit `go.mod` (and `go.sum` when deps appear — expected: none).
- `Makefile` with `test` (`go test ./... -count=1`), `lint` (`golangci-lint run --fix`), `build`.
- GitHub Actions: ubuntu/macos/windows matrix running `go test` and lint.
- Minimal `README.md` pointing at docs, install story and the first tools.

**Done when:** CI is green on the three OSes with an empty test suite.

## Phase 2 — Core plumbing (`gitx`)

The package every tool calls. Ported from `git-purge-branches`' `internal/git` and gs-dev's `internal/git`, redesigned as one public package.

Order inside the phase:

1. **Runner** — the primitive interface (list heads, is-ancestor, current/symbolic/default branch, worktree branches, inside-work-tree, is-bare, merge-in-progress, resolve ref, ref exists, delete branch, git version) plus the `exec` adapter: working directory, context cancellation, verbose logging, error classification (`ErrNotMerged`, `ErrCheckedOut`, `ErrLocked`, `ErrDeleteFailed`).
2. **Repository discovery and config** — repo root via `git rev-parse --show-toplevel` through the runner (do not copy gs-dev's manual 3-level parent walk), plus `.git/config` parsing and remote enumeration (`GitConfig`, `GitConfigRemote`).
3. **Remote URL normalization** — HTTPS, `git@host:owner/repo`, `ssh://`, Azure DevOps HTTP/SSH; strip credentials and the `.git` suffix. Port gs-dev's `url_parsers` with tests from the existing cases.
4. **Commit statistics** — `git log --shortstat` parser with since/until/author/branch filters, structured commits and summary aggregation. Ported from gs-dev, minus its logging dependency.

Rules: no `os/exec` outside `gitx`; every operation testable with a fake runner; integration tests use real git in `t.TempDir()`.

**Done when:** `gitx` has documented public APIs, unit tests for parsing/classification, integration tests for every runner operation against a temp repository, and no *runtime* dependency outside the stdlib.

## Phase 3 — Use-case discussions (gate)

Write `docs/tools/<tool>.md` for each first tool and get it approved. Discussions can run in parallel with Phase 2; implementation cannot start before they are settled.

Required sections: problem and users, invocation and flags (including the final command name), inputs/outputs and exit codes, safety/permissions, library API sketch, edge cases (detached HEAD, no remote, bare repo, Windows paths, non-TTY), out of scope, test plan.

Explicit name decisions to settle here: `url` vs git-extras' `browse`; `stats` vs `summary`; what `purge` is called and whether v1 includes only bulk purge.

## Phase 4 — First tools

| Order | Tool | Source | Scope for v1 |
|-------|------|--------|--------------|
| 1 | Remote URL | gs-dev `url` (+ git-extras `browse` behavior) | Resolve repo, read first remote, normalize to HTTPS, print or open; `--directory`, `--just-show`-style flag |
| 2 | Stats / summary | gs-dev `git-stats` + git-extras `summary` (and `count`/`authors` overlap) | Commit stats with date/author filters plus a human-readable repository summary; decide whether machine-readable output is in scope |
| 3 | Purge merged branches | `git-purge-branches` phase-1 branch | Bulk delete merged local branches with preflight, protection, plan, dry-run, confirmation, summary, partial-failure exit code |

Each tool ships as `tools/<command>` + `cmd/git-<command>`, with the ADR 0006 safety pipeline when it mutates.

**Done when:** the three tools are installable side by side, share `gitx` without duplication, and each has unit + integration coverage.

## Phase 5 — Release and installer

- GoReleaser config: `CGO_ENABLED=0`, linux/darwin/windows × amd64/arm64, one build per command, tar.gz/zip, checksums; release workflow on tags (ADR 0009).
- `git-tools` binary: `git tools install [tool...]`, `git tools list`, `--from`, `--dir`, `--dry-run`, checksum verification, PATH guidance (ADR 0010).
- Installer integration tests on all three platforms; it is the only distribution channel (ADR 0011).

**Done when:** a clean machine can run `git tools install`, then `git <tool> --version`, without manual copying.

## Phase 6 — Backlog (selected after Phase 4)

Grouped by what they need, so effort is predictable. Full descriptions in the catalog.

- **Cheap (gitx only):** `delete-gone-branches`, `delete-squashed-branches`, `show-merged-branches`, `show-unmerged-branches`, `brv`, `root`, `info`, `count`, `authors`, `effort`, `sync`.
- **Moderate (git semantics):** single-branch delete, squash/rebase detection, remote prune, `rename-branch`, `merge-into`, `squash`, `changelog`, `release`, `coauthor`, `wip`/`unwip`, `undo`.
- **Host APIs / credentials:** `pr`, `mr`, `fork`, `browse-ci`, `pull-request` — `net/http` with injectable client; low priority.
- **External tools or shell semantics:** `scp`/`rscp` (rsync), `paste`, `sed`, `repl`, `alias` — portable Go rewrites needed; lowest priority.

Selection criteria for the backlog: real user value, overlap with existing `gitx` primitives, cross-platform viability, maintenance cost.

## Open questions

- Command names for the first tools (`url`/`browse`, `stats`/`summary`, `purge` naming).
- Whether stats needs JSON output for scripts.
- Whether `url` opens the browser by default or only prints.
- Whether purge v1 ships only bulk mode.
- Whether `gitx` gains a higher-level `Repository` type or stays runner-primitive.
- Upgrade UX for `git-tools` itself without a package manager.
