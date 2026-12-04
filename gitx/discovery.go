package gitx

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Root returns the absolute path of the repository worktree root.
func (r *execRunner) Root(ctx context.Context) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --show-toplevel: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return filepath.FromSlash(strings.TrimSpace(string(stdout))), nil
}

// GitPath resolves name to an absolute path inside the repository's git dir.
func (r *execRunner) GitPath(ctx context.Context, name string) (string, error) {
	stdout, stderr, err := r.runGit(ctx, "rev-parse", "--path-format=absolute", "--git-path", name)
	if err != nil {
		return "", fmt.Errorf("git rev-parse --git-path %s: %w: %s", name, err, strings.TrimSpace(string(stderr)))
	}
	path := filepath.FromSlash(strings.TrimSpace(string(stdout)))
	if !filepath.IsAbs(path) {
		path = filepath.Join(r.dir, path)
	}
	return path, nil
}
