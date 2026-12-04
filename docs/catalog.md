# Tool catalog

Inventory of git tooling: commands found in the source repositories to port, plus the git-extras command set used as reference for what to build next.

Status legend: **implemented** = working code in the source repo · **declared** = types exist but no implementation/registration · **planned** = roadmap item only.

## git-purge-branches

Source: local branch `gsd/phase-01-safe-bulk-purge-core-mvp` in `~/dev/git-purge-branches` (only `main`, empty, is on GitHub). Module `github.com/guionardo/git-purge-branches`, zero deps.

### `git-purge-branches` — bulk purge · implemented

Deletes every local branch already merged into the current (or `--target`) branch. One command, no subcommands; positional args are rejected.

| Flag | Effect |
|------|--------|
| `--target <ref>` | Merge target; default auto-detect (`origin/HEAD` → `origin/<default>` → local `main`/`master`/`dev`) |
| `--protect <globs>` | Additive comma-separated protected names/globs |
| `--dry-run` | Render the plan, mutate nothing |
| `--yes` | Skip confirmation (required when stdin is not a TTY) |
| `--verbose` | Echo every git invocation and exit status |
| `--force` | Accepted for compatibility; never weakens safety in bulk mode |
| `--version` | Print build version |

Pipeline: `preflight` (not bare, inside work tree, no merge/rebase/cherry-pick/revert in progress, detached/unborn HEAD needs `--target`) → `branch.Enumerate` (`merge-base --is-ancestor`) → `protect` (current branch, default branch, `origin/HEAD`, worktree branches, built-ins, extra globs) → `plan` → confirm → `execute` (`git branch -d`, sequential, continues after failures) → `report` (tabwriter summary).

Exit codes: `1` usage/preflight error, `2` partial failure (some branches not deleted), `0` success. Errors wrap `ErrUsage`/`ErrPartial`/`ErrNotMerged`/`ErrCheckedOut`/`ErrLocked`/`ErrDeleteFailed`.

### Planned in that repo, not implemented

- **Single-branch delete** with the same protection rules.
- **Squash/rebase merge detection** behind an opt-in effort flag.
- **Remote prune** (`fetch --prune`) and **gone-branch detection**.

### Engine primitives worth reusing as a package

| Package | API |
|---------|-----|
| `internal/git` | `Runner` interface (13 ops: list heads, is-ancestor, current/symbolic/default branch, worktree branches, git version, delete branch, inside-work-tree, is-bare, merge-in-progress, resolve ref, ref exists) + `execRunner` with `WithVerbose` |
| `internal/branch` | `Branch{FullRef, Short}`, `Enumerate(runner, targetRef)` |
| `internal/protect` | `BuildProtectedSet`, `ClassifyWithWorktrees`, `ValidatePatterns` (rejects invalid globs) |
| `internal/plan` | `Build(target, toDelete, skipped, protected)` |
| `internal/execute` | `Run(ctx, runner, plan, verbose, logw) []Result` |
| `internal/report` | `RenderPlan`, `RenderResults` |
| `internal/preflight` | `Check`, `ResolveTarget` |

## gs-dev

Source: `github.com/guionardo/gs-dev`, branch `develop`. Cobra CLI; git functionality split between `internal/git` (library) and `internal/services/git` + `internal/commands/*` (CLI).

### `gs-dev git-stats` — commit statistics · implemented

Parses `git log --shortstat` into structured commits, then prints a repository summary.

| Flag | Effect |
|------|--------|
| `--root <dir>` | Repository directory (default `.`) |
| `--since <time>` | Lower bound |
| `--until <time>` | Upper bound |
| `--author <name>` | Repeatable author filter |

Library: `git.ReadGitStats(root, filter) []GitCommit` (`Timestamp`, `ChangedFiles`, `Insertions`, `Deletions`, `Comments()`, `AuthorEmail()`), filter builder `NewGitStatsFilter().Since/.To/.Authors`, and `NewGitStatsSummary(root, filter).RepositorySummary(w)`.

### `gs-dev url` — remote URL · implemented

Reads `.git/config`, converts the first remote's URL to an HTTPS web URL, optionally opens it.

| Flag | Effect |
|------|--------|
| `-d, --directory <dir>` | Repository root (default `.`, supports `~`) |
| `-j, --just-show` | Print the URL instead of opening it |

Supports generic HTTPS and `git@host:owner/repo.git` SSH URLs plus Azure DevOps (HTTP and SSH) variants; strips credentials and the `.git` suffix.

### Declared but not implemented

- `gs-dev git clone` and `gs-dev git url` (`internal/commands/git`: `GitStruct`, `GitURLStruct`, `GitCloneStruct`). The types exist but are not registered in `cmd/gs-dev/gs-dev.go` and have no `Run` methods.

### Library primitives in `internal/git`

| API | Purpose |
|-----|---------|
| `NewGitConfig(filename)`, `GetGitRemotes(filename)` | Parse `.git/config`; `GitConfig{Remotes []GitConfigRemote{Name,URL,Fetch}, RepositoryName}` |
| `url_parsers.Parse(url)` | Git remote → HTTPS URL (generic + Azure) |
| `GetRemoteHttpURL(folder)` | Walk up to 3 levels to find `.git/config`, return HTTPS remote URL |
| `GetLatestRelease()` | GitHub API lookup of the latest release; uses `app/build.Owner/Repo` and is referenced by nothing — don't port as-is |

## git-extras (reference set to replicate in Go)

Source: [tj/git-extras](https://github.com/tj/git-extras) (MIT). Installation model: every tool is a standalone executable named `git-<name>` on `PATH`; Git resolves `git-<name>` automatically, so it is invoked as `git <name>`. `git extras` lists them. Replicating this in Go means shipping `git-<name>` binaries — one per tool, or one multicall binary dispatched on `os.Args[0]` — with the same behavior also available as library functions.

79 invocable names in `bin/` (`git-continue` is a symlink to `git-abort`), i.e. 78 scripts. Descriptions below are the upstream ones, condensed. “Overlap” marks what this repo already covers or plans to.

Target layout once a tool is implemented: public package `tools/<command>` (importable by other Go programs) plus a thin `cmd/git-<command>` binary, with shared plumbing in the public `gitx` package, so the same logic serves `git <command>` and library users.

### Branch and merge

| Command | Does | Overlap |
|---------|------|---------|
| `brv` | Branch list sorted by last commit date | branch enumeration |
| `create-branch` | Create a local branch | |
| `delete-branch` | Delete a local and remote branch | planned single delete |
| `delete-gone-branches` | Delete local branches whose remote-tracking ref is gone (`--dry-run`) | planned phase 3 |
| `delete-merged-branches` | Delete branches listed by `git branch --merged` | ≈ `purge-branches` |
| `delete-squashed-branches` | Delete squash-merged branches (checks out the target) | planned phase 2 |
| `delta` | List files differing from another branch | |
| `feature` | Create or merge a feature branch | |
| `fresh-branch` | Create an empty (orphan) local branch | |
| `graft` | Merge commits from `src` into `dest` branch | |
| `merge-into` | Merge `src` into `dest`, stay on the current branch | |
| `merge-repo` | Merge two repository histories | |
| `missing` | Commits on one branch but not the other | |
| `psykorebase` | Rebase through a merge commit, single conflict pass | |
| `rename-branch` | Rename locally and push to remote | |
| `show-merged-branches` | List branches merged into HEAD | `IsAncestor` |
| `show-tree` | Decorated one-line commit graph, all branches | |
| `show-unmerged-branches` | List branches not merged into HEAD | `IsAncestor` |
| `squash` | Merge `src` into current as a single commit | |

### Commit history and authorship

| Command | Does | Overlap |
|---------|------|---------|
| `abort` | Abort in-progress merge/rebase/cherry-pick/revert | preflight guard |
| `authors` | Fill `AUTHORS`/contributors from commit history | stats primitives |
| `changelog` | Changelog from tags and commit messages (appends to Change*/History*) | |
| `coauthor` | Add a co-author trailer to the last commit | |
| `commits-since` | List commits since a date (default last week) | |
| `continue` | Continue in-progress merge/rebase/cherry-pick/revert | |
| `contrib` | Contribution percentage per author | stats primitives |
| `count` | Commit count | stats primitives |
| `effort` | Commit count per file plus active days | stats primitives |
| `guilt` | Change in blame between two revisions | |
| `local-commits` | Commits not yet pushed to origin | |
| `obliterate` | Remove a file from all history and tags | |
| `reauthor` | Rewrite an author identity across history | |
| `rebase-patch` | Rebase a patch that no longer applies to HEAD | |
| `release` | Commit a release and tag it | |
| `reset-file` | Reset one file to HEAD or a commit | |
| `standup` | What you or others did in a time range | stats primitives |
| `stamp` | Edit the last commit message | |
| `summary` | Repository summary | stats primitives |
| `undo` | Remove the latest commit (soft reset) | |
| `unwip` | Undo a WIP commit, restore the changes | |
| `wip` | WIP commit of all changes | |

### Remotes, sync and collaboration

| Command | Does | Overlap |
|---------|------|---------|
| `browse` | Open the repository website in the browser | gs-dev `url` |
| `browse-ci` | Open the repository CI page | gs-dev `url` |
| `force-clone` | Reset an existing clone target before cloning | |
| `fork` | Fork a GitHub repo, then clone it | |
| `get` | Clone into a configured directory | |
| `mr` | Check out a GitLab MR / Forgejo PR | |
| `paste` | Send commits to a pastebin (`pastebinit`) | |
| `pr` | Check out a GitHub pull request | |
| `pull-request` | Create a pull request from the CLI | |
| `rename-remote` | Rename a remote, resolving name conflicts | |
| `rscp` | Copy files from a remote repo's working tree here (uses rsync) | |
| `scp` | Copy changed files to a remote repo's working tree (uses rsync) | |
| `sync` | Sync the local branch with its remote | |

### Files, workspace and repo info

| Command | Does | Overlap |
|---------|------|---------|
| `archive-file` | Zip archive of the repo at HEAD | |
| `clear` | Hard reset + delete untracked files, including ignored | |
| `clear-soft` | Hard reset + delete untracked files, excluding ignored | |
| `cp` | Copy a file preserving its history | |
| `ignore` | Append patterns to `.gitignore` | |
| `ignore-io` | Generate `.gitignore` from GitHub templates | |
| `info` | Repo information (remotes, branches, counts) | config primitives |
| `lock` / `locked` / `unlock` | Lock, list and unlock local files | |
| `rename-file` | Rename a file/dir, case-sensitivity safe | |
| `root` | Print the repo root path | `getRepositoryRoot` |
| `sed` | grep-guided replace across files | |
| `touch` | `touch` + `git add` a file | |
| `utimes` | Set file mtimes to their last commit date | |

### Setup, aliases and misc

| Command | Does | Overlap |
|---------|------|---------|
| `alias` | Define, search and show aliases | |
| `bulk` | Run git operations across multiple repositories | |
| `delete-submodule` | Delete a submodule | |
| `delete-tag` | Delete a local and remote tag | |
| `extras` | List all git-extras commands | |
| `gh-pages` | Set up the `gh-pages` branch | |
| `magic` | Commit with a generated message | |
| `rename-tag` | Rename a tag locally and remotely | |
| `repl` | Git REPL | |
| `setup` | Init repo, add all, initial commit | |

Porting caveats: `paste`, `rscp`/`scp` (`rsync`), `sed`, and `repl` depend on external tools or shell semantics; `browse`/`fork`/`pr`/`mr`/`pull-request` need host-specific APIs and credentials. They are harder to replicate faithfully in a single static binary.

## Explicitly not git tooling

gs-dev commands `dev`, `fav`, `pad`, `pad-server`, `install`, `init`, `setup`, `version`, the TUI, and the gRPC pad service are unrelated to this repo's purpose. Listed only so they are not ported by accident.
