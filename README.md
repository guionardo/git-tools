# git-tools

[![ci](https://github.com/guionardo/git-tools/actions/workflows/ci.yml/badge.svg)](https://github.com/guionardo/git-tools/actions/workflows/ci.yml)

Opinionated git tools in Go: importable packages plus `git <command>` binaries, following the [git-extras](https://github.com/tj/git-extras) invocation model.

Early stage: the repository currently contains the `gitx` plumbing and the first tools, `git url`, `git stats` and `git purge`. Further tools are added one at a time after their use cases are agreed.

## Documentation

- [Tool catalog](docs/catalog.md) — implemented, planned and reference git-extras commands
- [Roadmap](docs/roadmap.md) — phase order and quality gates
- [Architecture](docs/architecture.md) — package layout and design rationale
- [ADRs](docs/adr/README.md) — individual decisions
- [Changelog](CHANGELOG.md) — released changes

## Development

```sh
make hooks   # install git hooks (commit-msg + pre-commit) and the commit template
make build   # build commands into bin/ (version from HEAD tag, "dev" if untagged)
make fix     # modernize, lint autofix, format
make check   # format diff, lint, tests
```

Requires Go 1.27.x and golangci-lint v2.

## Install

Planned: `git tools install`. Releases will ship `git-<command>` binaries for macOS, Linux and Windows (see ADR 0009–0011).
