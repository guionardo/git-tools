# 0009. Distribution and installation

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** Tools must work on macOS, Linux and Windows. Git resolves `git <name>` from `PATH`, so the binaries have to end up in a directory the user's `PATH` already covers (or that they add once). The repository has no release pipeline yet; gs-dev's `.goreleaser.yaml` (CGO off, linux/darwin/windows, amd64/arm64/arm, tar.gz + zip, GoReleaser) is the house pattern to reuse.

## Decision

Builds:

- GoReleaser produces one build per `cmd/git-<command>` with `CGO_ENABLED=0` for `linux`, `darwin`, `windows` × `amd64`, `arm64` (armv7 optional).
- Archives are `tar.gz`, `zip` on Windows, with checksums; no installers (`msi`, `pkg`) for v1.
- Binary names are exactly `git-<command>` (ADR 0003); the toolchain adds `.exe` on Windows. Never rename by hand.

Install locations (per-user, no admin rights):

| Platform | Directory | How |
|----------|-----------|-----|
| Linux / macOS | `~/.local/bin` (fallback `~/bin`) | Extract archive there; ensure it is on `PATH` |
| Windows | `%LOCALAPPDATA%\Programs\git-tools\bin` | Extract archive there; add to user `PATH` |
| Any, Go users | `$(go env GOPATH)/bin` | `go install github.com/guionardo/git-tools/cmd/git-<command>@latest` |

- Installation is performed by the `git-tools` command defined in ADR 0010 (`git tools install`): checksummed download or `--from` archive, per-user target directory, PATH guidance printed but never applied silently.
- System-wide installs (`/usr/local/bin`, `Program Files`) are not the default and are never attempted with elevated privileges.

Verification after install: `git <command> --version` works from a new shell, and `git-<command>` is found on `PATH`. On Windows, Git for Windows appends the executable extension when resolving `git-<command>`, so the `.exe` naming is sufficient.

## Consequences

- Cross-compilation must stay cgo-free; a feature that requires cgo cannot ship.
- Every release must build all platform/arch pairs or the install story breaks on one of them.
- PATH is the integration point: the project never installs into Git's own `libexec/git-core`, which would be overwritten by Git upgrades.
- macOS/Windows code signing and notarization are out of scope for v1; unsigned binaries downloaded through a browser may trigger Gatekeeper/SmartScreen warnings, which the docs must mention.
