# Use case: remote URL (`git url`)

- **Status:** Implemented (`tools/url`, `cmd/git-url`)
- **Package:** `tools/url` · **Binary:** `git-url` · **Invocation:** `git url`

## Problem

Users are in a repository and need its web page — to open a PR, read docs, or share a link. Today that means finding the remote, converting `git@host:owner/repo.git` into an HTTPS URL by hand, and pasting it into a browser. gs-dev has a `url` command that does this; git-extras has `browse` with the same intent.

## Users and moments

- A developer who just cloned or fetched and wants the repository page.
- A script or CI step that needs the canonical HTTPS URL of a checkout.
- A developer with `origin` + `upstream` remotes who needs the URL of one specific remote.

## Invocation

```
git url [flags]

  -d, --directory <path>   repository directory (default ".")
  -r, --remote <name>      remote to use (default: origin, else first configured)
      --open               open the URL in the default browser
  -h, --help               usage
      --version            build version
```

No positional arguments.

## Behavior

1. Resolve the repository and load `.git/config` through `gitx` (`GitPath` → `LoadConfig`). Works from any subdirectory and in bare repositories; no `Root` call is required.
2. Pick the remote: `--remote` when given (error if absent), otherwise `origin` when present, otherwise the first remote in config order.
3. Normalize its URL with `gitx.NormalizeRemoteURL` (HTTPS, `ssh://`, scp-like, Azure).
4. Always print the URL (one line, newline-terminated) to stdout. With `--open`, also launch the default browser.
5. Errors go to stderr; exit code `1` for any failure. Success is `0`.

Multiple URLs per remote (`url` repeated) are not supported: the first parsed value wins, matching the config parser. `pushurl` is ignored.

### Browser launch

`--open` uses the platform launcher, argv-based (no shell):

| OS | Command |
|----|---------|
| macOS | `open <url>` |
| Linux/BSD | `xdg-open <url>` |
| Windows | `rundll32 url.dll,FileProtocolHandler <url>` |

The opener is injected (`Options.Opener`) so tests never launch a browser. If the launcher is missing, the error names the OS and the missing command; the URL was already printed, so scripts are unaffected.

## Errors and messages

| Situation | Message (stderr) | Exit |
|-----------|------------------|------|
| Not a git repository | `not a git repository: <path>` (wrapped `gitx` error) | 1 |
| No remotes | `no remotes in this repository; add one with git remote add origin <url>` (`gitx.ErrNoRemotes`) | 1 |
| `--remote` unknown | `remote "foo" not found (available: origin, upstream)` | 1 |
| Unsupported URL scheme | `cannot convert remote URL "<raw>": <reason>` | 1 |
| Browser launch fails | `open <url> in browser: <reason>` | 1 |

## Library API

```go
package url

type Options struct {
    Dir     string                 // default "."
    Remote  string                 // default: origin, then first
    Open    bool
    Runner  gitx.Runner            // optional; created from Dir when nil
    Opener  func(string) error     // optional; platform launcher when nil
    Out     io.Writer              // required by Run
}

// Resolve returns the normalized HTTPS URL for the selected remote.
func Resolve(ctx context.Context, r gitx.Runner, remote string) (string, error)

// Run resolves, prints, and optionally opens; it never calls os.Exit.
func Run(ctx context.Context, opts Options) error
```

`Resolve` is the piece library consumers use; `Run` exists for the binary. Both return wrapped sentinels (`gitx.ErrNoRemotes`, `url.ErrRemoteNotFound`, `url.ErrUnsupportedURL`) so callers can branch with `errors.Is`.

Directory handling: empty or `"."` stays as-is; a leading `~` expands to the user's home directory before creating the runner.

## Edge cases

- **Subdirectory:** `GitPath` resolves the real git dir, so config is found without walking parents.
- **Bare repository:** works; config parsing does not need a worktree.
- **Linked worktree:** `GitPath` points at the shared git dir; URL resolution matches the main repository.
- **Detached HEAD:** irrelevant; HEAD is never read.
- **Non-TTY/CI:** only printing happens; no prompts. `--open` is explicit and not implied by a TTY.
- **Windows:** paths and `~` handling use `os.UserHomeDir` + `filepath`; binary ships as `git-url.exe`.

## Out of scope (v1)

- Opening a branch, file or commit page (path suffixes).
- Choosing between multiple URLs of one remote, or `pushurl`.
- Copying to clipboard, printing Markdown links, or emitting JSON.
- Remote-host API calls; no authentication or network access at all.

## Test plan

- Unit: remote selection (`origin` vs first vs `--remote` vs unknown), `~` expansion, error mapping.
- Integration (temp repositories): origin-only, upstream + origin, subdirectory, bare repo, no-remote error, unsupported scheme.
- `--open` tested with an injected opener; assert the exact URL and that nothing is executed for `--open=false`.
- CLI: `git url --help`, `git url --version`, exit codes for each error row.
