// Package gitx is the shared plumbing for git-tools.
//
// It owns the only seam through which the git binary is executed (Runner),
// plus repository discovery, .git/config and remote parsing, remote URL
// normalization, and commit statistics. Tool packages under tools/<command>
// depend on gitx and never call os/exec directly.
//
// NewRunner requires git >= 2.31 on PATH.
package gitx
