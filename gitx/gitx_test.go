package gitx

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/guionardo/git-tools/internal/gittest"
)

func newEmptyRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available on PATH")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "user.email", "test@example.com")
	gitIn(t, dir, "config", "user.name", "Test")
	return dir
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := newEmptyRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("a\n"), 0o600))
	gitIn(t, dir, "add", "file.txt")
	gitIn(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

func gitCommand(dir string, env []string, args ...string) *exec.Cmd {
	return gittest.Command(dir, env, args...)
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	gittest.Run(t, dir, args...)
}

func newRunner(t *testing.T, dir string, opts ...Option) Runner {
	t.Helper()
	r, err := NewRunner(dir, opts...)
	require.NoError(t, err)
	return r
}

func TestNewRunnerFailsWhenGitIsMissing(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := NewRunner(t.TempDir())
	require.Error(t, err)
}

func TestListHeadsReturnsFullRefs(t *testing.T) {
	dir := newRepo(t)
	gitIn(t, dir, "branch", "feature")
	r := newRunner(t, dir)

	heads, err := r.ListHeads(context.Background())
	require.NoError(t, err)
	require.Contains(t, heads, "refs/heads/main")
	require.Contains(t, heads, "refs/heads/feature")
}

func TestCurrentBranchDetectsDetachedHead(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx := context.Background()

	got, err := r.CurrentBranch(ctx)
	require.NoError(t, err)
	require.Equal(t, "main", got)

	gitIn(t, dir, "checkout", "-q", "--detach")
	got, err = r.CurrentBranch(ctx)
	require.NoError(t, err)
	require.Empty(t, got)

	got, err = r.SymbolicHead(ctx)
	require.NoError(t, err)
	require.Equal(t, "HEAD", got)
}

func TestDefaultBranchResolvesOriginHead(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx := context.Background()

	got, err := r.DefaultBranch(ctx)
	require.NoError(t, err)
	require.Empty(t, got)

	gitIn(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	got, err = r.DefaultBranch(ctx)
	require.NoError(t, err)
	require.Equal(t, "main", got)
}

func TestWorktreeBranchesListsCheckedOutBranches(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)

	branches, err := r.WorktreeBranches(context.Background())
	require.NoError(t, err)
	require.Contains(t, branches, "main")
}

func TestIsAncestor(t *testing.T) {
	dir := newRepo(t)
	gitIn(t, dir, "checkout", "-q", "-b", "feature")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "feature.txt"), []byte("b\n"), 0o600))
	gitIn(t, dir, "add", "feature.txt")
	gitIn(t, dir, "commit", "-q", "-m", "feature")
	gitIn(t, dir, "checkout", "-q", "main")

	r := newRunner(t, dir)
	ctx := context.Background()

	merged, err := r.IsAncestor(ctx, "refs/heads/main", "refs/heads/feature")
	require.NoError(t, err)
	require.True(t, merged)

	merged, err = r.IsAncestor(ctx, "refs/heads/feature", "refs/heads/main")
	require.NoError(t, err)
	require.False(t, merged)
}

func TestResolveRefAndRefExists(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx := context.Background()

	got, err := r.ResolveRef(ctx, "main")
	require.NoError(t, err)
	require.Equal(t, "refs/heads/main", got)

	exists, err := r.RefExists(ctx, "main")
	require.NoError(t, err)
	require.True(t, exists)

	exists, err = r.RefExists(ctx, "nope")
	require.NoError(t, err)
	require.False(t, exists)

	_, err = r.ResolveRef(ctx, "-evil")
	require.ErrorIs(t, err, ErrResolve)
}

func TestRepositoryState(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx := context.Background()

	inside, err := r.InsideWorkTree(ctx)
	require.NoError(t, err)
	require.True(t, inside)

	bare, err := r.IsBare(ctx)
	require.NoError(t, err)
	require.False(t, bare)

	inMerge, err := r.IsMergeInProgress(ctx)
	require.NoError(t, err)
	require.False(t, inMerge)

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "MERGE_HEAD"), []byte("deadbeef\n"), 0o600))
	inMerge, err = r.IsMergeInProgress(ctx)
	require.NoError(t, err)
	require.True(t, inMerge)

	require.NoError(t, os.Remove(filepath.Join(dir, ".git", "MERGE_HEAD")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "BISECT_LOG"), []byte("git bisect start\n"), 0o600))
	inMerge, err = r.IsMergeInProgress(ctx)
	require.NoError(t, err)
	require.True(t, inMerge)

	require.NoError(t, os.Remove(filepath.Join(dir, ".git", "BISECT_LOG")))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git", "sequencer"), 0o750))
	inMerge, err = r.IsMergeInProgress(ctx)
	require.NoError(t, err)
	require.True(t, inMerge)

	bareDir := t.TempDir()
	gitIn(t, bareDir, "init", "-q", "--bare")
	bareRunner := newRunner(t, bareDir)

	isBare, err := bareRunner.IsBare(ctx)
	require.NoError(t, err)
	require.True(t, isBare)

	inside, err = bareRunner.InsideWorkTree(ctx)
	require.NoError(t, err)
	require.False(t, inside)
}

func TestGitVersionAndVerboseLogging(t *testing.T) {
	dir := newRepo(t)
	var log bytes.Buffer
	r := newRunner(t, dir, WithVerbose(&log))

	version, err := r.GitVersion(context.Background())
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(version, "git version"))
	require.Contains(t, log.String(), "git version")
	require.Contains(t, log.String(), "exit 0")
}

func TestRunnerHonorsContextCancellation(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.ListHeads(ctx)
	require.Error(t, err)
}

func TestDeleteBranch(t *testing.T) {
	dir := newRepo(t)
	r := newRunner(t, dir)
	ctx := context.Background()

	gitIn(t, dir, "branch", "merged")
	result := r.DeleteBranch(ctx, "merged")
	require.True(t, result.OK)
	require.Zero(t, result.Exit)
	require.NoError(t, result.Err)

	gitIn(t, dir, "checkout", "-q", "-b", "wip")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "wip.txt"), []byte("c\n"), 0o600))
	gitIn(t, dir, "add", "wip.txt")
	gitIn(t, dir, "commit", "-q", "-m", "wip")
	gitIn(t, dir, "checkout", "-q", "main")

	result = r.DeleteBranch(ctx, "wip")
	require.False(t, result.OK)
	require.ErrorIs(t, result.Err, ErrNotMerged)

	gitIn(t, dir, "checkout", "-q", "wip")
	result = r.DeleteBranch(ctx, "wip")
	require.False(t, result.OK)
	require.ErrorIs(t, result.Err, ErrCheckedOut)
}

func TestClassifyDelete(t *testing.T) {
	exitErr := errors.New("exit status 1")
	tests := []struct {
		name   string
		stderr string
		want   error
	}{
		{"not merged", "error: the branch 'x' is not fully merged", ErrNotMerged},
		{"checked out", "error: cannot delete branch 'x' checked out at '/tmp'", ErrCheckedOut},
		{"used by worktree", "error: cannot delete branch 'x' used by worktree at '/tmp'", ErrCheckedOut},
		{"lock", "error: unable to create '/tmp/.git/refs/heads/x.lock'", ErrLocked},
		{"cannot lock ref", "error: cannot lock ref 'refs/heads/x': is at 1234 but expected 5678", ErrLocked},
		{"other", "error: something else", ErrDeleteFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := classifyDelete(exitErr, []byte(tt.stderr))
			require.ErrorIs(t, err, tt.want)
		})
	}
}
