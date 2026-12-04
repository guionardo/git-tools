# Architecture

Why this repository is shaped the way it is. Decision records live in [`adr/`](adr/); this document explains the reasoning behind them and how the pieces fit together.

## Purpose

`git-tools` provides opinionated git tooling in Go for two audiences at once:

1. **CLI users**, through executables that Git discovers on `PATH` and invokes as `git <name>` — the model used by [git-extras](https://github.com/tj/git-extras).
2. **Go developers**, who import a tool's package and call it from their own programs, with their own output writer and git runner.

Both audiences must share one implementation. A CLI must never contain logic that the package does not expose, and a package must never require the CLI to work.

## Design principles

- **Composable** — a tool package is a normal Go package: constructor/options, a single entrypoint, injected dependencies, returned errors.
- **Predictable** — no hidden global state, no prompts or `os.Exit` inside packages, no behavior that depends on being run from a terminal.
- **Safe by default** — destructive tools mutate only after building an inspectable plan and only within documented protection rules.
- **Small dependency surface** — the standard library plus the system `git` binary. Every added dependency must earn its place.
- **Portable** — one static binary per tool, no shell scripts, no assumption of a Unix shell.

## Package layout

```
git-tools/
├── gitx/              public shared plumbing (runner, config, remotes, URLs, stats)
├── tools/
│   ├── purge/         one public package per tool
│   └── …
├── cmd/
│   ├── git-purge/     thin main → tools/purge
│   └── …
└── docs/              catalog, architecture, ADRs
```

- **`tools/<command>`** is the public API for a tool. Import path: `github.com/guionardo/git-tools/tools/<command>`.
- **`gitx`** is the only place that talks to the `git` process. It also holds primitives several tools share: `.git/config` parsing, remote URL normalization, commit statistics.
- **`cmd/git-<command>`** parses arguments and formats exit codes. It holds no logic that a package could own.

`internal/` is deliberately absent for anything a consumer needs. Go's `internal/` rule would make a package's own signatures unusable to outside importers whenever a runner or config type appears in them.

## Invocation model

Git resolves `git <name>` by executing `git-<name>` from `PATH`. Replicating git-extras therefore means shipping binaries with that exact prefix; no Git plugin API is involved.

Consequences:

- The binary name **is** a public interface. `git-purge` may be renamed only with the same care as an exported Go identifier.
- Usage text must be written for `git <name>` (what the user typed), not for the binary name.
- Installation is "put the binaries somewhere on `PATH`" (details in ADR 0009). A multicall binary that dispatches on `os.Args[0]` is a possible packaging optimization later; it is not required and not part of the current design.

## Distribution and installation

Release builds target macOS, Linux and Windows via GoReleaser with `CGO_ENABLED=0`, one binary per tool, named `git-<command>` (`.exe` added by the toolchain on Windows). Archives are `tar.gz`, `zip` on Windows, published with checksums.

The binaries are installed into a per-user directory that is on `PATH`:

- `~/.local/bin` on Linux/macOS (`~/bin` as fallback),
- `%LOCALAPPDATA%\Programs\git-tools\bin` on Windows,
- `$(go env GOPATH)/bin` for `go install` users.

The supported UX is the installer (ADR 0010): `git tools install` — `git-tools` on `PATH` makes it a normal git subcommand. It downloads the release archive for the current OS/arch, verifies checksums, installs into the per-user directory, and prints the exact `PATH` line when that directory is missing from `PATH`. `--from <dir|archive>` covers offline installs, `--dry-run` previews, and `--dir` overrides the target.

No package-manager channel ships in v1 (ADR 0011): GitHub Releases plus this installer are the only distribution path. That makes the installer release-critical — checksummed, atomic, proxy-aware, no elevation, no silent environment changes — and its integration tests a release gate on all three platforms. Homebrew/Scoop/Winget/Chocolatey/AUR/Nix/deb-rpm remain possible later and cheap to add with GoReleaser, but only when a revisit trigger fires.

Git resolves `git <name>` through `PATH`, so those directories are the entire integration: nothing is written into Git's own `libexec/git-core` (Git upgrades would overwrite it). Installation is never a system-wide or elevated operation, never a remote script piped into a shell, and never a silent edit of shell profiles or the Windows registry. macOS/Windows signing is deferred; docs mention the Gatekeeper/SmartScreen warnings for unsigned downloads.


## Tool package contract

A tool package follows this shape:

```go
package purge

type Options struct {
    Dir      string
    Target   string
    Protect  []string
    DryRun   bool
    Yes      bool
    Out, Err io.Writer
}

type Result struct { /* deleted, skipped, failed */ }

func Run(ctx context.Context, opts Options) (Result, error)
```

Rules:

- Dependencies (git runner, `io.Writer`, `http.Client` for host-API tools) arrive in `Options` or a constructor. Nothing is discovered from the environment except documented defaults.
- Packages do not read `os.Args`, do not call `os.Exit`, do not prompt on stdin, and do not write to `os.Stdout` directly. The CLI layer owns those concerns.
- Sentinel errors live with the package and are wrapped with `%w`; callers select behavior with `errors.Is`.
- API stability is per-package SemVer. Changing a public `Options` field or a sentinel is a breaking change.

## Shared plumbing: `gitx`

`gitx` exposes:

- `Runner` — the only seam through which git is executed. Its operations are the git primitives tools need (list heads, `merge-base --is-ancestor`, current/symbolic/default branch, worktree branches, inside-work-tree, is-bare, merge-in-progress, resolve ref, ref exists, delete branch, version), never whole commands like "purge".
- A single `exec`-based adapter, with options for working directory and verbose command logging.
- `.git/config` parsing and remote enumeration.
- Remote URL → HTTPS normalization (HTTPS, `git@host:owner/repo`, `ssh://`, Azure DevOps variants).
- Commit statistics (`git log --shortstat` parsing) and summary aggregation.

Why an interface rather than direct `exec` calls: tools must be testable without a repository, and consumers must be able to substitute their own implementation (in-memory, instrumented, remote). The interface is kept at the primitive level so tests stay small and packages do not leak command strings into their public APIs.

No package outside `gitx` imports `os/exec` for git work.

## Safety model for mutating tools

Destructive tools (`purge`, `delete branch`, `gone`, `clear`, …) follow one pipeline regardless of implementation details:

1. **Preflight** — validate repository state (inside work tree, not bare, no merge/rebase/cherry-pick/revert in progress, target resolvable).
2. **Enumerate** — collect candidates without mutating.
3. **Classify** — apply protection rules: current branch, default branch, `origin/HEAD`, worktree-checked-out branches, built-ins, user globs.
4. **Plan** — produce an immutable, inspectable plan; `--dry-run` stops here.
5. **Confirm** — prompt only on a TTY; non-interactive runs require an explicit `--yes`.
6. **Execute** — delete with `git branch -d` (never `-D`), continue past individual failures, report every outcome.
7. **Exit** — `0` success, `1` usage/preflight failure, `2` partial failure.

A "force" flag never bypasses protection or merge checks. If a tool cannot delete something safely, it reports it instead.

## Dependency policy

- Standard library first. Runtime code has no module dependencies (the `git-purge-branches` baseline); `testify` is the only dependency and it is test-only (ADR 0013).
- No CLI framework (`cobra`, `urfave/cli`), no color library, no config framework for the current command surface. `flag` plus a small dispatcher is enough; revisit only when the tree outgrows it.
- A dependency is acceptable when reimplementing it would be large, security-sensitive, or unmaintainable. Say so in the PR/ADR.
- Host-API tools (`pr`, `fork`, `browse`, …) use `net/http` with an injectable client. Credentials come from the environment/tooling, never from this library.
- Runtime requirement is the `git` binary (>= 2.31, enforced by `gitx.NewRunner`) on `PATH`; nothing else.

## Testing strategy

- Unit tests use table-driven stdlib `testing` with a fake `gitx.Runner`; no repository needed.
- Integration tests create a real repository in `t.TempDir()`, run real `git`, and skip if `git` is unavailable or the environment forbids it.
- Packages are tested through their public API, the same way a consumer uses them.
- Assertions use `testify/require` (test-only dependency, ADR 0013). Mocking stays hand-written.
- No test asserts against this checkout's own git metadata.

## Provenance

Two sources feed this repository; the full inventory is [`catalog.md`](catalog.md).

- **`git-purge-branches`** — the only existing implementation (branch `gsd/phase-01-safe-bulk-purge-core-mvp`, not pushed to GitHub). Its preflight/protect/plan/execute/report pipeline and `Runner` design inform `gitx` and the first tools.
- **`guionardo/gs-dev` `internal/git`** — config parsing, URL normalization, stats. It calls `exec.Command` directly and depends on packages that do not exist here; routing through `gitx` and dropping those dependencies is part of the port.
- **`tj/git-extras`** (MIT) — the reference command set, not a code source. Porting its behavior is fine; copying shell scripts is not the goal.

Import paths are rewritten to `github.com/guionardo/git-tools/...` on port. Ported code is expected to change shape, not to be pasted wholesale.

## Trade-offs and rejected alternatives

| Alternative | Why rejected |
|-------------|--------------|
| Single monolithic CLI | Packages could not be imported cleanly, and one tool's dependencies would leak into all others. |
| All plumbing under `internal/` | Breaks external consumers of `tools/*`, whose signatures reference runner/config types. |
| One repository per tool | Shared plumbing and the `git <name>` install story become duplication; a single module keeps `gitx` consistent. |
| Keeping bash scripts, wrapping them from Go | Defeats portability and testability, and still requires git-extras installed. |
| Reimplementing git plumbing in Go | Git's merge/config semantics are the source of truth; the tool must agree with the user's Git. |
| Cobra/viper/color now | Unneeded weight for a small, stable command surface; the stdlib covers help, flags and plain output. |

## Open questions

- Should `gitx` also expose a higher-level `Repository` type, or keep the runner primitive-only?
- One binary per tool vs. a multicall dispatcher: deferred until the number of tools makes packaging painful.
- Whether to keep git-extras command names verbatim (buying familiarity) or use shorter names for the subset that is implemented.
