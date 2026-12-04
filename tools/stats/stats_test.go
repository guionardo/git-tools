package stats

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "user.email", "test@example.com")
	gitIn(t, dir, "config", "user.name", "Test")
	gitIn(t, dir, "remote", "add", "origin", "https://github.com/guionardo/git-tools.git")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o600))
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-q", "-m", "initial")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\nc\n"), 0o600))
	gitIn(t, dir, "add", "b.txt")
	gitIn(t, dir, "commit", "-q", "-m", "second")
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	gittest.Run(t, dir, args...)
}

func runnerFor(t *testing.T, dir string) gitx.Runner {
	t.Helper()
	r, err := gitx.NewRunner(dir)
	require.NoError(t, err)
	return r
}

func TestParseTime(t *testing.T) {
	got, err := ParseTime("2025-01-02", false)
	require.NoError(t, err)
	require.Equal(t, time.Date(2025, 1, 2, 0, 0, 0, 0, time.Local), got)

	got, err = ParseTime("2025-01-02", true)
	require.NoError(t, err)
	require.Equal(t, time.Date(2025, 1, 2, 23, 59, 59, int(time.Second)-1, time.Local), got)

	got, err = ParseTime("2025-01-02T03:04:05Z", true)
	require.NoError(t, err)
	require.Equal(t, time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC), got)

	_, err = ParseTime("2025-13-01", false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "YYYY-MM-DD or RFC3339")
}

func TestCollect(t *testing.T) {
	dir := testRepo(t)

	report, err := Collect(context.Background(), runnerFor(t, dir), gitx.StatsFilter{})
	require.NoError(t, err)
	require.Equal(t, "git-tools", report.Repository)
	require.Equal(t, "https://github.com/guionardo/git-tools", report.Remote)
	require.Equal(t, "main", report.Branch)
	require.Equal(t, 2, report.Commits)
	require.Equal(t, 2, report.ChangedFiles)
	require.Equal(t, 3, report.Insertions)
	require.NotNil(t, report.First)
	require.NotNil(t, report.Last)
	require.Len(t, report.Authors, 1)
	require.Equal(t, "test@example.com", report.Authors[0].Email)
	require.Equal(t, 2, report.Authors[0].Commits)
	require.Equal(t, 3, report.Authors[0].Insertions)
}

func TestCollectEmptyRange(t *testing.T) {
	dir := testRepo(t)

	report, err := Collect(context.Background(), runnerFor(t, dir), gitx.StatsFilter{
		Since: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	require.Zero(t, report.Commits)
	require.NotNil(t, report.Authors)
	require.Empty(t, report.Authors)
	require.Nil(t, report.First)
	require.Nil(t, report.Last)
}

func TestRunHumanOutput(t *testing.T) {
	dir := testRepo(t)
	var out bytes.Buffer

	err := Run(context.Background(), Options{Dir: dir, Out: &out})
	require.NoError(t, err)
	require.Regexp(t, `Repository:\s+git-tools`, out.String())
	require.Regexp(t, `Commits:\s+2`, out.String())
	require.Contains(t, out.String(), "test@example.com")
	require.NotContains(t, out.String(), "{")
}

func TestRunEmptyRangeMessage(t *testing.T) {
	dir := testRepo(t)
	var out bytes.Buffer

	err := Run(context.Background(), Options{
		Dir:   dir,
		Since: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		Out:   &out,
	})
	require.NoError(t, err)
	require.Contains(t, out.String(), "No commits in the selected range.")
}

func TestRunJSONOutput(t *testing.T) {
	dir := testRepo(t)
	var out bytes.Buffer

	err := Run(context.Background(), Options{Dir: dir, JSON: true, Out: &out})
	require.NoError(t, err)

	var report Report
	require.NoError(t, json.Unmarshal(out.Bytes(), &report))
	require.Equal(t, "git-tools", report.Repository)
	require.Equal(t, 2, report.Commits)
	require.Len(t, report.Authors, 1)
	require.True(t, strings.HasPrefix(out.String(), "{"))
}

func TestRunRequiresOut(t *testing.T) {
	err := Run(context.Background(), Options{Dir: testRepo(t)})
	require.Error(t, err)
}

func TestRunUsesExplicitBranch(t *testing.T) {
	dir := testRepo(t)
	gitIn(t, dir, "branch", "feature")
	var out bytes.Buffer

	err := Run(context.Background(), Options{Dir: dir, Branch: "feature", JSON: true, Out: &out})
	require.NoError(t, err)
	var report Report
	require.NoError(t, json.Unmarshal(out.Bytes(), &report))
	require.Equal(t, "feature", report.Branch)
}

func TestCollectNoMerges(t *testing.T) {
	dir := testRepo(t)
	gitIn(t, dir, "checkout", "-q", "-b", "feature")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "feature.txt"), []byte("feature\n"), 0o600))
	gitIn(t, dir, "add", "feature.txt")
	gitIn(t, dir, "commit", "-q", "-m", "feature")
	gitIn(t, dir, "checkout", "-q", "main")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.txt"), []byte("main\n"), 0o600))
	gitIn(t, dir, "add", "main.txt")
	gitIn(t, dir, "commit", "-q", "-m", "main work")
	gitIn(t, dir, "merge", "--no-ff", "-q", "-m", "merge feature", "feature")

	r := runnerFor(t, dir)
	all, err := Collect(context.Background(), r, gitx.StatsFilter{})
	require.NoError(t, err)
	require.Equal(t, 5, all.Commits)

	withoutMerges, err := Collect(context.Background(), r, gitx.StatsFilter{NoMerges: true})
	require.NoError(t, err)
	require.Equal(t, 4, withoutMerges.Commits)
}
