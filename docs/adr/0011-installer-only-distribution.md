# 0011. Installer-only distribution for v1

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** ADRs 0009 and 0010 define per-user binaries on `PATH` and a `git tools install` command. Package-manager channels (Homebrew, Scoop, Winget, Chocolatey, AUR, Nix, deb/rpm) were evaluated. GoReleaser can generate most of them, so the cost is not code but accounts, per-release manifests, reviews and ongoing maintenance. The owner's position: if `git tools install` works reliably, no other channel is needed.

## Decision

- v1 distributes only through **GitHub Releases** (platform archives + checksums) and `git tools install` (ADR 0010).
- No Homebrew tap, Scoop bucket, Winget, Chocolatey, AUR, Nix, Snap, or deb/rpm repository in v1.
- Package managers are not rejected on principle; they are out of scope until a revisit trigger fires (below). GoReleaser keeps the option cheap to add later.
- Because the installer is the only channel, it is release-critical:
  - idempotent and atomic per binary (temp file + rename);
  - checksums mandatory, HTTPS only, standard proxy variables (`HTTPS_PROXY`/`NO_PROXY`) honored;
  - no elevation, no remote script execution, no silent `PATH` edits;
  - clear, actionable errors for offline/proxy/blocked-GitHub environments;
  - `--from` for air-gapped and self-built installs;
  - Windows self-update works by renaming the running `git-tools.exe` to `.old`, writing the new binary, and cleaning up on the next run (Windows allows renaming, not deleting, a running executable); Unix replaces in place.
- Release contract: stable asset names per OS/arch, a checksums file, immutable tags. Breaking that contract breaks every install, so it is treated as a compatibility surface.
- Installer behavior is covered by integration tests on Linux, macOS and Windows CI before a release is cut.

## Revisit triggers

- Repeated user requests for a package manager, or users unable to run the installer (corporate proxies, blocked GitHub).
- Upgrades becoming painful without a package manager (version discovery, multiple machines, rollback).
- The tool set growing large enough that "install everything" is wasteful without selective install support.
- A channel becoming effectively free to maintain (for example, a fully automated Winget manifest job).

## Consequences

- No external publisher accounts, moderation queues or per-release manifest bookkeeping.
- Users outside Go and outside the installer have no supported path; documentation must make `git tools install` prominent.
- Without a package manager, upgrade and uninstall UX is ours to provide; `list` exists, `uninstall`/`update` remain future work and become more valuable.
- Trust is concentrated in GitHub Releases and in the installer's checksum handling; signing can be added later without changing the channel decision.
- Packaging changes (naming, archive layout) are user-visible immediately — there is no package-manager layer to smooth them over.
