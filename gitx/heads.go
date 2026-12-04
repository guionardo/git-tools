package gitx

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strings"
)

// ListHeads returns fully qualified refs/heads/* entries.
func (r *execRunner) ListHeads(ctx context.Context) ([]string, error) {
	stdout, stderr, err := r.runGit(ctx, "for-each-ref", "--format=%(refname)%00", "refs/heads")
	if err != nil {
		return nil, fmt.Errorf("git for-each-ref: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	parts := bytes.Split(stdout, []byte{0})
	heads := make([]string, 0, len(parts))
	for _, part := range parts {
		// for-each-ref terminates each formatted record with NUL + newline.
		part = bytes.TrimPrefix(part, []byte("\r\n"))
		part = bytes.TrimPrefix(part, []byte("\n"))
		if len(part) == 0 {
			continue
		}
		heads = append(heads, string(part))
	}
	return heads, nil
}

// CurrentBranch returns the short branch name, or "" when HEAD is detached.
func (r *execRunner) CurrentBranch(ctx context.Context) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		if commandExitCode(err) == 1 {
			return "", nil
		}
		return "", fmt.Errorf("git symbolic-ref HEAD: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), nil
}

// SymbolicHead returns HEAD when detached, and an error for an unborn HEAD.
func (r *execRunner) SymbolicHead(ctx context.Context) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --abbrev-ref HEAD: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), nil
}

// DefaultBranch resolves origin/HEAD to its short branch name, if configured.
func (r *execRunner) DefaultBranch(ctx context.Context) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")
	if err != nil {
		if commandExitCode(err) == 1 {
			return "", nil
		}
		return "", fmt.Errorf("git symbolic-ref origin/HEAD: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	ref := strings.TrimSpace(string(stdout))
	const prefix = "refs/remotes/origin/"
	if short, ok := strings.CutPrefix(ref, prefix); ok {
		return short, nil
	}
	return "", nil
}

// WorktreeBranches returns the short names of branches checked out in any worktree.
func (r *execRunner) WorktreeBranches(ctx context.Context) ([]string, error) {
	stdout, stderr, err := r.runGit(ctx, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("git worktree list: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	var branches []string
	scanner := bufio.NewScanner(bytes.NewReader(stdout))
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		ref, ok := strings.CutPrefix(line, "branch ")
		if !ok {
			continue
		}
		if short, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			branches = append(branches, short)
		}
	}
	return branches, scanner.Err()
}

// GitVersion returns git's version output.
func (r *execRunner) GitVersion(ctx context.Context) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "version")
	if err != nil {
		return "", fmt.Errorf("git version: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), nil
}
