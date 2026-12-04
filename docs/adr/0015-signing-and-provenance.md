# 0015. Signing and provenance strategy

- **Status:** Accepted
- **Date:** 2026-12-04
- **Context:** R13: release binaries are unsigned, so Windows shows “Unknown publisher” and macOS browser downloads can hit Gatekeeper. Research into free options found: SignPath Foundation (free Windows Authenticode for eligible OSS, manual per-release approval, publisher shown as “SignPath Foundation”); Certum Open Source (€49/yr, your name); Azure Artifact Signing (paid, region-limited); no free macOS notarization (Apple Developer Program is $99/yr); full ad-hoc `codesign --sign -` is free and required on macOS 26+ which rejects linker-signed ad-hoc binaries; GitHub artifact attestations (Sigstore) are free for public repositories.

## Decision

1. **Build provenance for every release.** The release workflow attests archives and `checksums.txt` with `actions/attest-build-provenance` (Sigstore public good instance). Users verify with `gh attestation verify <file> --repo guionardo/git-tools`.
2. **macOS: full ad-hoc signing, no Apple identity.** The release runs on a macOS runner and post-build hooks run `codesign --force --sign -` on darwin binaries before archiving. No Developer ID, no notarization in v1.
3. **Windows: apply to SignPath Foundation.** Free Authenticode signing for OSS, pending the foundation's approval (tracked as F26). Self-signed certificates are not used; they do not remove SmartScreen warnings.
4. **Apple Developer ID/notarization deferred.** $99/yr buys warning-free browser downloads; the installer downloads without the quarantine attribute, so managed installs are already unaffected.
5. **Linux relies on attestations.** GPG detached signatures remain optional and are not shipped by default.

## Consequences

- Provenance is verifiable for every archive without spending money or holding long-lived keys.
- Publisher identity stays “unknown” on Windows until SignPath approves the project; macOS browser downloads can still warn despite the ad-hoc signature.
- Ad-hoc signing must happen before archiving; any later binary modification invalidates the signature.
- The release job runs on macOS (free for public repositories) to have `codesign` available; cross-compilation for Linux/Windows is unchanged.
- SignPath requires a manual approval per release and an external application; until then, R13 is only partially mitigated.
