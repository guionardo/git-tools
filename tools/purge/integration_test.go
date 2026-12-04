package purge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/guionardo/git-tools/gitx"
	"github.com/guionardo/git-tools/internal/gittest"
)

func testRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available on PATH")
	}
	dir := t.TempDir()
	gittest.Run(t, dir, "init", "-q", "-b", "main")
	gittest.Run(t, dir, "config", "user.email", "test@example.com")
	gittest.Run(t, dir, "config", "user.name", "Test")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("a\n"), 0o600))
	gittest.Run(t, dir, "add", "file.txt")
	gittest.Run(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

func runnerFor(t *testing.T, dir string) gitx.Runner {
	t.Helper()
	r, err := gitx.NewRunner(dir)
	require.NoError(t, err)
	return r
}

func branchExists(t *testing.T, dir, name string) bool {
	t.Helper()
	cmd := gittest.Command(dir, nil, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	return cmd.Run() == nil
}

func TestIntegrationPlanAndDryRun(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	gittest.Run(t, dir, "checkout", "-q", "-b", "unmerged")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "work.txt"), []byte("b\n"), 0o600))
	gittest.Run(t, dir, "add", "work.txt")
	gittest.Run(t, dir, "commit", "-q", "-m", "work")
	gittest.Run(t, dir, "checkout", "-q", "main")

	r := runnerFor(t, dir)
	plan, err := BuildPlan(context.Background(), r, Options{})
	require.NoError(t, err)
	require.Equal(t, "refs/heads/main", plan.Target)
	require.Equal(t, []Branch{{FullRef: "refs/heads/merged", Short: "merged"}}, plan.ToDelete)

	var out bytes.Buffer
	report, err := Run(context.Background(), Options{
		Runner: r,
		DryRun: true,
		Out:    &out,
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)
	require.Empty(t, report.Deleted)
	require.Contains(t, out.String(), "Dry run")
	require.True(t, branchExists(t, dir, "merged"))
}

func TestIntegrationDeletesWithYes(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")

	var out bytes.Buffer
	report, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		Yes:    true,
		Out:    &out,
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)
	require.Len(t, report.Deleted, 1)
	require.Equal(t, "merged", report.Deleted[0].Short)
	require.Empty(t, report.Failed)
	require.False(t, branchExists(t, dir, "merged"))
	require.Contains(t, out.String(), "Deleted: 1")
}

func TestIntegrationNonInteractiveRequiresYes(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")

	_, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		Out:    &bytes.Buffer{},
		In:     strings.NewReader(""),
	})
	require.ErrorIs(t, err, ErrNonInteractive)
	require.True(t, branchExists(t, dir, "merged"))
}

func TestIntegrationAbortKeepsBranches(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")

	_, err := Run(context.Background(), Options{
		Runner:  runnerFor(t, dir),
		Out:     &bytes.Buffer{},
		Confirm: func(Plan) (bool, error) { return false, nil },
	})
	require.ErrorIs(t, err, ErrAborted)
	require.True(t, branchExists(t, dir, "merged"))
}

func TestIntegrationWorktreeProtection(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "wt")
	worktree := filepath.Join(t.TempDir(), "wt")
	gittest.Run(t, dir, "worktree", "add", "-q", worktree, "wt")

	r := runnerFor(t, dir)
	plan, err := BuildPlan(context.Background(), r, Options{})
	require.NoError(t, err)
	found := false
	for _, skipped := range plan.Skipped {
		if skipped.Branch.Short == "wt" {
			found = true
			require.Equal(t, ReasonWorktree, skipped.Reason)
		}
	}
	require.True(t, found, "wt should be skipped as a worktree branch")
}

func TestIntegrationPartialFailure(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "locked")
	lock := filepath.Join(dir, ".git", "refs", "heads", "locked.lock")
	require.NoError(t, os.WriteFile(lock, nil, 0o600))

	report, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		Yes:    true,
		Out:    &bytes.Buffer{},
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)
	require.Len(t, report.Failed, 1)
	require.True(t, branchExists(t, dir, "locked"))
}

func TestIntegrationPreflightErrors(t *testing.T) {
	ctx := context.Background()

	bare := t.TempDir()
	gittest.Run(t, bare, "init", "-q", "--bare")
	_, err := BuildPlan(ctx, runnerFor(t, bare), Options{})
	require.ErrorIs(t, err, ErrBareRepository)

	dir := testRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "MERGE_HEAD"), []byte("deadbeef\n"), 0o600))
	_, err = BuildPlan(ctx, runnerFor(t, dir), Options{})
	require.ErrorIs(t, err, ErrOperationInProgress)

	require.NoError(t, os.Remove(filepath.Join(dir, ".git", "MERGE_HEAD")))
	gittest.Run(t, dir, "checkout", "-q", "--detach")
	_, err = BuildPlan(ctx, runnerFor(t, dir), Options{})
	require.ErrorIs(t, err, ErrTargetRequired)

	plan, err := BuildPlan(ctx, runnerFor(t, dir), Options{Target: "main"})
	require.NoError(t, err)
	require.Equal(t, "refs/heads/main", plan.Target)
}

func TestIntegrationInvalidTarget(t *testing.T) {
	dir := testRepo(t)
	_, err := BuildPlan(context.Background(), runnerFor(t, dir), Options{Target: "missing"})
	require.ErrorIs(t, err, ErrInvalidTarget)
}

func TestIntegrationNothingToDelete(t *testing.T) {
	dir := testRepo(t)
	var out bytes.Buffer

	report, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		Yes:    true,
		Out:    &out,
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)
	require.Empty(t, report.Deleted)
	require.Contains(t, out.String(), "Nothing to delete.")
}

func TestRunRequiresOut(t *testing.T) {
	_, err := Run(context.Background(), Options{Runner: validFake()})
	require.True(t, errors.Is(err, errOutRequired))
}

func TestIntegrationJSONPlan(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	var out bytes.Buffer

	_, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		DryRun: true,
		JSON:   true,
		Out:    &out,
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(strings.TrimSpace(out.String()), "{"))

	var plan Plan
	require.NoError(t, json.Unmarshal(out.Bytes(), &plan))
	require.Equal(t, "refs/heads/main", plan.Target)
	require.Len(t, plan.ToDelete, 1)
	require.Equal(t, "merged", plan.ToDelete[0].Short)
}

func TestIntegrationJSONReport(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	var out bytes.Buffer

	_, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		Yes:    true,
		JSON:   true,
		Out:    &out,
		In:     strings.NewReader(""),
	})
	require.NoError(t, err)

	var report Report
	require.NoError(t, json.Unmarshal(out.Bytes(), &report))
	require.Len(t, report.Deleted, 1)
	require.Empty(t, report.Failed)
	require.Equal(t, "merged", report.Deleted[0].Short)
	require.False(t, branchExists(t, dir, "merged"))
}

func TestIntegrationJSONRequiresYes(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")

	_, err := Run(context.Background(), Options{
		Runner: runnerFor(t, dir),
		JSON:   true,
		Out:    &bytes.Buffer{},
		In:     strings.NewReader(""),
	})
	require.ErrorIs(t, err, ErrJSONRequiresYes)
	require.True(t, branchExists(t, dir, "merged"))
}
