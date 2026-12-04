# Risks and backlog

Living register of what was deliberately deferred, what is fragile, and what could be built next. When an item is picked up it graduates: risks become fix tasks, feature candidates become a `docs/tools/<tool>.md` use case (roadmap Phase 3 gate) or an ADR.

Source: tool notes (`docs/tools/*.md`), ADRs, and implementation reviews.

## Known risks and limitations

| ID | Area | Limitation | Impact / mitigation |
|----|------|------------|---------------------|
| R1 | CI | **Resolved 2026-12-04:** workflow green on ubuntu, macOS and Windows (run 47343038199) | Actions run on Node 24; golangci-lint is installed once through the action cache; Windows checkout is LF via `.gitattributes` |
| R2 | Git version | **Resolved 2026-12-04:** `gitx.NewRunner` rejects git older than 2.31 with `ErrGitTooOld` | The floor comes from `--path-format=absolute`; covered by shimmed old/new git versions on Unix |
| R3 | `git purge` | **Mitigated 2026-12-04:** stderr classification covers not-merged, checked-out, used-by-worktree, `.lock`, unable-to-create and `cannot lock ref` | Unknown future wordings degrade to `ErrDeleteFailed`; still safe because there is no force path |
| R4 | `git purge` | **Resolved 2026-12-04:** marker detection now includes `MERGE_HEAD`, `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `BISECT_LOG`, `rebase-merge`, `rebase-apply` and `sequencer` | Covered by integration/unit tests; other exotic git states remain undetected |
| R5 | Config parser | **Mitigated 2026-12-04:** keeps every `url`, exposes `pushurl`, unquotes values and merges repeated `[remote]` sections | `include`/`includeIf` are still not resolved by `ParseConfig`; `LoadConfig` reads the main config file only (F22) |
| R6 | URL normalization | **Resolved 2026-12-04:** handles `ssh://…dev.azure.com`, `http://` remotes and scp-like URLs without a user | Covered by table tests alongside the existing HTTPS/SSH/Azure cases |
| R7 | `--open` | **Mitigated 2026-12-04:** launcher mapping is tested per OS and command execution is covered with a PATH shim on Unix | Real browser launches, macOS `open` and Windows `rundll32` remain untested; headless Linux still needs `xdg-open` |
| R8 | Stats semantics | **Mitigated 2026-12-04:** `git stats --no-merges` excludes merge commits; far-future dates still follow git approxidate (tests use 2030) | Merge semantics otherwise match `git log --shortstat`; extreme date filters remain git behavior |
| R9 | Public API | **Mitigated 2026-12-04:** scope, pre-1.0 breaking-change rules, interface additions and deprecation documented in ADR 0014 | The policy is social, not tool-enforced; an API diff check can be added later |
| R10 | Hooks | **Accepted 2026-12-04:** the full suite runs in ~3-4s locally; CI is verified and remains authoritative; `--no-verify` exists for emergencies | Revisit if `go test ./...` exceeds ~30s on a typical machine |
| R11 | Versioning | **Resolved 2026-12-04:** `VERSION` is validated (`dev` or `vX.Y.Z[-suffix]`) and `make version` prints it | Builds between tags intentionally report `dev`; releases inject the tag |
| R12 | Distribution | **Resolved 2026-12-04:** GoReleaser config, release workflow and `git tools install/list/uninstall/update` | `v0.0.4` published; default installer path verified against the GitHub release |
| R13 | Signing | **Partially mitigated 2026-12-04:** releases carry Sigstore provenance and darwin binaries are full ad-hoc signed (ADR 0015) | Windows Authenticode pending SignPath approval (F26); macOS notarization needs the $99 Apple program |
| R14 | Package managers | None in v1 (ADR 0011) | Users behind blocked-GitHub proxies have no channel; installer must honor proxy env vars |
| R15 | `git purge` protections | Built-ins (`main`, `master`, `dev`, `develop`) cannot be unprotected; matching is case-insensitive | A merged branch literally named `dev` can never be purged; on Linux refs are case-sensitive but protection is not |
| R16 | `git purge` output | **Resolved 2026-12-04:** `git purge --json` emits the plan or report | `--json` requires `--yes` unless `--dry-run` |
| R17 | Stats identity | Per-author aggregation is keyed by email | Same email with different names merges rows; the display name comes from the first commit seen |
| R18 | Performance | Purge deletes sequentially; stats parses the full log in memory | Fine for normal repositories; large histories/repos have no streaming/parallel path |
| R19 | Test seam | Tool tests use real repositories; only `tools/purge` has a full fake `Runner` | Adding fake-runner unit tests to other tools requires a 15-method fake each time (F15) |
| R20 | Internal helpers | `internal/pathutil` and `internal/gittest` have no dedicated tests | Gittest is exercised indirectly by every integration test; pathutil by tool tests |
| R21 | Release | **Resolved 2026-12-04:** release workflow green and `v0.0.4` published (run 47346148544) | Assets, checksums and default `git tools install --version v0.0.4` verified end to end |

## Future feature candidates

### Finish the purge source roadmap

| ID | Candidate | Notes |
|----|-----------|-------|
| F1 | Single named-branch deletion | Source phase 2; reuse preflight + protection; `git purge --branch <name>` or subcommand |
| F2 | Squash/rebase merge detection | Source phase 2; opt-in flag accepting detection effort/cost |
| F3 | Remote prune + gone detection | Source phase 3; needs `fetch --prune`, tracking-ref comparison, network awareness |

### Stats

| ID | Candidate | Notes |
|----|-----------|-------|
| F4 | Per-file effort | git-extras `effort`: commits per file and active days; needs a per-file parser |
| F5 | Time series and CSV | Weekly/monthly buckets, `--csv`; JSON already exists |
| F6 | Changelog/release helpers | git-extras `changelog`, `release`; release tags and commit grouping |

### URL and browsing

| ID | Candidate | Notes |
|----|-----------|-------|
| F7 | Open branch/file/commit pages | Path suffixes after the repo URL; flag-driven |
| F8 | `browse-ci` | Open the repository's CI page (host-specific URLs) |
| F9 | Multiple URLs / `pushurl` | Config parser support and a `--which` selector |
| F10 | Clipboard/Markdown output | `--copy`, `--markdown`; no JSON needed for this tool |

### Host APIs

| ID | Candidate | Notes |
|----|-----------|-------|
| F11 | PR/MR checkout and creation | git-extras `pr`, `mr`, `pull-request`; `net/http` with injectable client, credentials from environment |
| F12 | Fork | GitHub/GitLab fork + clone; host-specific API |

### Platform and packaging

| ID | Candidate | Notes |
|----|-----------|-------|
| F13 | `git tools install` + `list` | **Done 2026-12-04:** `tools/install` + `cmd/git-tools`, checksummed downloads, `--from`, `--dir`, `--dry-run`, PATH guidance |
| F14 | Uninstall/update | **Done 2026-12-04:** `uninstall` and `update` (latest) ship with F13; running binary replaced via rename-to-`.old` |
| F15 | GoReleaser pipeline | **Done 2026-12-04:** per-command builds, tar.gz/zip, checksums, tag-triggered workflow; snapshot verified locally |
| F16 | Signing/notarization | macOS codesign + notarize, Windows signing; removes R13 |
| F18 | Multicall binary | One `git-tools` dispatching on `os.Args[0]`; deferred (architecture open question) |
| F19 | Package managers | Only when ADR 0011 revisit triggers fire (brew tap, scoop, winget, choco, AUR/Nix, nfpm) |

### Shared plumbing and quality

| ID | Candidate | Notes |
|----|-----------|-------|
| F20 | `gitx.Repository` abstraction | Higher-level type over the runner (architecture open question) |
| F21 | Shared fake `Runner` | Test helper to cut the 15-method boilerplate (R19) |
| F22 | Config parser completeness | `include`/`includeIf` resolution remains; `pushurl`, repeated URLs and quoted values are done (R5) |
| F23 | `git purge --json` | **Done 2026-12-04:** plan on dry-run, report with `--yes`; slices never `null` |
| F24 | Case-sensitive protection option | For Linux users who want `DEV` treated separately (R15) |
| F25 | Broader tool backlog | Catalog Phase 6 groups: cheap (`delete-gone-branches`, `show-merged-branches`, `brv`, `root`, `info`, `count`, `authors`, `sync`), moderate (`merge-into`, `squash`, `rename-branch`, `coauthor`, `wip`), host APIs, external-tool rewrites |
| F26 | SignPath Foundation application | Apply for free Windows Authenticode; requires OSS eligibility and manual release approval (R13) |

## Open decisions

- **D1**: Introduce `gitx.Repository` or keep the runner primitive-only?
- **D2**: One binary per tool or a multicall dispatcher?
- **D3**: Keep git-extras command names verbatim or prefer shorter names for the implemented subset?
- **D4**: ~~Version the stats JSON schema?~~ Resolved by ADR 0014: field names are API; additive fields allowed, renames/removals are breaking.
- **D5**: Should built-in protections be overridable (e.g. `--no-protect-defaults`)?
- **D6**: ~~Installer upgrade semantics for the running `git-tools` binary on Windows.~~ Resolved: rename the running executable to `.old`, install, clean up next run.
- **D7**: Dependency policy if a future tool needs a non-stdlib runtime parser (keep stdlib-only unless justified by ADR).
