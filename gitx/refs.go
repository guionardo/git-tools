package gitx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// IsAncestor reports whether branchRef is an ancestor of targetRef (merged).
func (r *execRunner) IsAncestor(ctx context.Context, branchRef, targetRef string) (bool, error) {
	_, stderr, err := r.runGit(ctx, "merge-base", "--is-ancestor", branchRef, targetRef)
	if err == nil {
		return true, nil
	}
	if commandExitCode(err) == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git merge-base: %w: %s", err, strings.TrimSpace(string(stderr)))
}

// ResolveRef validates a commit-ish and returns its full symbolic name when one exists.
func (r *execRunner) ResolveRef(ctx context.Context, ref string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("%w: unsafe or empty ref %q", ErrResolve, ref)
	}
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("%w %q: %s: %s", ErrResolve, ref, err.Error(), strings.TrimSpace(string(stderr)))
	}
	symbolic, _, symbolicErr := r.runGit(ctx, "rev-parse", "--symbolic-full-name", ref)
	if symbolicErr == nil {
		if full := strings.TrimSpace(string(symbolic)); full != "" {
			return full, nil
		}
	}
	if ref == "HEAD" || strings.HasPrefix(ref, "refs/") {
		return ref, nil
	}
	// A raw commit ID has no symbolic full name; use the verified canonical ID.
	if objectID := strings.TrimSpace(string(stdout)); objectID != "" {
		return objectID, nil
	}
	return "", fmt.Errorf("%w: could not resolve %q", ErrResolve, ref)
}

// RefExists checks whether a ref resolves to a commit.
func (r *execRunner) RefExists(ctx context.Context, ref string) (bool, error) {
	_, stderr, err := r.runGit(ctx, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err == nil {
		return true, nil
	}
	if commandExitCode(err) >= 0 {
		return false, nil
	}
	return false, fmt.Errorf("git rev-parse --verify %s: %w: %s", ref, err, strings.TrimSpace(string(stderr)))
}

// InsideWorkTree reports whether the working directory is inside a worktree.
func (r *execRunner) InsideWorkTree(ctx context.Context) (bool, error) {
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false, fmt.Errorf("git rev-parse --is-inside-work-tree: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)) == "true", nil
}

// IsBare reports whether the repository is bare.
func (r *execRunner) IsBare(ctx context.Context) (bool, error) {
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--is-bare-repository")
	if err != nil {
		return false, fmt.Errorf("git rev-parse --is-bare-repository: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)) == "true", nil
}

// IsMergeInProgress checks operation marker files under the actual git dir.
func (r *execRunner) IsMergeInProgress(ctx context.Context) (bool, error) {
	gitDir, stderr, err := r.runGit(ctx, "rev-parse", "--git-dir")
	if err != nil {
		return false, fmt.Errorf("git rev-parse --git-dir: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	dirPath := strings.TrimSpace(string(gitDir))
	if !filepath.IsAbs(dirPath) {
		dirPath = filepath.Join(r.dir, dirPath)
	}
	for _, name := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_LOG", "rebase-merge", "rebase-apply", "sequencer"} {
		_, statErr := os.Stat(filepath.Join(dirPath, name))
		if statErr == nil {
			return true, nil
		}
		if !os.IsNotExist(statErr) {
			return false, fmt.Errorf("inspect repository operation marker %s: %w", name, statErr)
		}
	}
	return false, nil
}
