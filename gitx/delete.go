package gitx

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

// DeleteBranch runs git branch -d -- <short>, the only mutating git command in
// this package. It never force-deletes.
func (r *execRunner) DeleteBranch(ctx context.Context, branchShort string) DeleteResult {
	stdout, stderr, err := r.runGit(ctx, "branch", "-d", "--", branchShort)
	result := DeleteResult{
		OK:     err == nil,
		Stdout: bytes.Clone(stdout),
		Stderr: bytes.Clone(stderr),
		Exit:   commandExitCode(err),
	}
	if err != nil {
		result.Err = classifyDelete(err, stderr)
	}
	return result
}

func classifyDelete(err error, stderr []byte) error {
	message := strings.TrimSpace(string(stderr))
	if message == "" {
		message = err.Error()
	}
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "not fully merged"):
		return fmt.Errorf("%w: %s", ErrNotMerged, message)
	case strings.Contains(lower, "checked out"), strings.Contains(lower, "used by worktree"):
		return fmt.Errorf("%w: %s", ErrCheckedOut, message)
	case strings.Contains(lower, "unable to create") || strings.Contains(lower, ".lock") || strings.Contains(lower, "cannot lock ref"):
		return fmt.Errorf("%w: %s", ErrLocked, message)
	default:
		return fmt.Errorf("%w: %s", ErrDeleteFailed, message)
	}
}
