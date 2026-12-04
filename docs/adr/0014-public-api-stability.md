# 0014. Public API stability

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** The module ships importable packages (`gitx`, `tools/*`) used by third-party programs, but it is pre-1.0 and still evolving. Without an explicit policy, ordinary refactors silently break consumers, and interface additions (like a new `Runner` method) break every implementer even though the module version changed only in the patch position.

## Decision

Scope of the public API:

- Exported identifiers in `gitx` and `tools/*` are API.
- `cmd/*` is not API; binaries and their flags are covered by user-facing compatibility (a renamed command is still a breaking change for users, see ADR 0003).
- `internal/*` is never API.

Versioning rules:

- **Before v1.0**: a minor release may contain breaking changes. Breaking changes are called out in `CHANGELOG.md` under `Changed`/`Removed` with a migration line. Patch releases do not break the API.
- **From v1.0**: strict Semantic Versioning; breaking changes require a major release.

Interface and struct rules:

- Adding a method to `gitx.Runner` is a breaking change for every implementer (including test fakes) and is treated as such.
- Adding an exported field to a tool `Options` struct is additive and allowed in a minor release; removing or renaming fields is breaking.
- New sentinel errors may be added; consumers must use `errors.Is` rather than string matching, and sentinels are never removed without a deprecation cycle.
- JSON field names produced by `--json` are API. Adding fields is additive; renaming or removing them is breaking.

Deprecation:

- Mark with a `// Deprecated: <replacement>` comment and keep the identifier functional for at least one minor release after the replacement ships.
- Remove only in a release whose CHANGELOG explicitly lists the removal.

## Consequences

- Pre-1.0 releases stay honest: breaking changes are allowed but visible instead of accidental.
- A `Runner` addition forces fake updates across packages — accepted cost, documented so it is a deliberate decision rather than a surprise.
- Consumers can pin versions and read the CHANGELOG to know whether an upgrade is safe.
- The policy is social, not enforced by a tool; an API diff check (e.g. `apidiff`) can be added later if drift becomes a problem.
