# 0010. Friendly installer command

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** ADR 0009 leaves installation as "extract the archive into a directory on `PATH`". That is workable for power users but not friendly: the user must pick the right archive for their OS/arch, create the directory, copy files, and edit `PATH`. The owner wants one obvious command instead.

## Decision

Ship a `git-tools` binary, also reachable as `git tools` (Git resolves `git-tools` on `PATH`, so both spellings are the same program). Its first subcommand is `install`:

```
git tools install [tool...]        # all tools when no names are given
git tools list                     # available and installed tools, with versions
git tools install --dry-run        # print actions, change nothing
git tools install --dir <path>     # override the install directory
git tools install --from <dir|archive>  # offline/local source
```

Behavior:

- **Default source**: download the release archive for the current OS/arch from GitHub Releases, verify its checksums, extract into a temp directory, then move binaries into the target directory. Never pipe a remote script into a shell.
- **`--from`**: install from a local release directory or archive for offline and self-built use. Same verification path when a checksum file is present.
- **Target directory**: the per-user defaults from ADR 0009, or `--dir`. System-wide directories are refused; no elevation is attempted.
- **PATH check**: after installing, verify the target directory is on `PATH`. If it is not, print the exact command to add it (`export PATH=…` for POSIX shells, a PowerShell `setx`/profile line for Windows) and exit successfully with a warning. The installer never edits shell profiles or the registry by itself.
- **Idempotence**: re-running installs the same version as a no-op; a different version is replaced atomically (write to a temp file in the target directory, then rename). Windows executable replacement follows the same temp+rename rule.
- **Version pinning**: the installer downloads the release matching its own version by default; `--version <tag>` selects another release.
- **Failures**: checksum mismatch, missing asset, or unwritable target returns an error and exits `1`; already-installed tools are left untouched unless their replacement completed.

`list` is included because a friendly installer must answer "what do I have?" without reading the filesystem. `uninstall` and `update` are deliberately not part of this decision; they can be added later without changing the layout.

## Consequences

- Release assets must be published consistently (naming, checksums) or the default install path breaks; that contract belongs to the release workflow.
- The installer needs network access only in its default mode; the `--from` path keeps air-gapped installs possible.
- `git-tools` becomes a `git-*` command like the tools it installs, so it follows the same packaging and naming rules (ADR 0003).
- The no-auto-PATH rule preserves the trust boundary: the user sees and approves every change to their shell environment.
- A `list` command creates a small forward-compatibility constraint: tool names and versions must be discoverable from the install directory, which favors one binary per tool with `--version` support (already required by ADR 0009's verification step).
