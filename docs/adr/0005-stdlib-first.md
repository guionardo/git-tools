# 0005. Standard library first

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** The reference implementation (`git-purge-branches`) ships with zero module dependencies, while gs-dev carries cobra, survey, color, tview, grpc and more. The command surface here is small and stable. Runtime dependencies increase build, audit and compatibility cost, especially for a tool that must build everywhere git runs.

## Decision

- Core functionality uses only the Go standard library: `flag` for parsing, `log/slog` for diagnostics, `text/tabwriter` for aligned output, `os/exec` (inside `gitx`) for git.
- No CLI framework (cobra, urfave/cli), no config framework (viper), no color library, no TUI framework.
- New third-party dependencies are allowed only when the alternative is a large, security-sensitive or unmaintainable reimplementation, and must be justified in the PR or a new ADR.
- Host-API tools use `net/http` with an injectable client; no vendor SDKs in the core.
- The only runtime prerequisite is the `git` binary on `PATH`.

## Consequences

- Help text, shell completion and subcommand routing are hand-written; acceptable at the current scale.
- Revisit this decision with a new ADR if the command tree or global options grow enough that `flag` becomes a liability.
- Keeping dependencies out makes cross-compilation and supply-chain review trivial.
