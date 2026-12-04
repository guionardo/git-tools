package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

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

func branchExists(t *testing.T, dir, name string) bool {
	t.Helper()
	return gittest.Command(dir, nil, "rev-parse", "--verify", "--quiet", "refs/heads/"+name).Run() == nil
}

func TestRunDryRun(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--dry-run"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	require.Contains(t, stdout.String(), "Dry run")
	require.Contains(t, stdout.String(), "merged")
	require.True(t, branchExists(t, dir, "merged"))
}

func TestRunPartialFailureExitsTwo(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "locked")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "refs", "heads", "locked.lock"), nil, 0o600))
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--yes"}, &stdout, &stderr)

	require.Equal(t, 2, code, stderr.String())
	require.Contains(t, stdout.String(), "Failed: 1")
	require.True(t, branchExists(t, dir, "locked"))
}

func TestRunDetachedRequiresTarget(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "checkout", "-q", "--detach")
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--yes"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "--target")
}

func TestRunInvalidTarget(t *testing.T) {
	dir := testRepo(t)
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--target", "missing"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "invalid --target")
}

func TestRunShowsVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--version"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Contains(t, stdout.String(), "git-purge")
}

func TestRunRejectsPositionalArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"extra"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "positional arguments")
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--help"}, &stdout, &stderr)

	require.Zero(t, code)
	require.True(t, strings.Contains(stderr.String(), "Usage: git purge"))
}

func TestRunJSONDryRun(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--dry-run", "--json"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	require.True(t, strings.HasPrefix(strings.TrimSpace(stdout.String()), "{"))
}

func TestRunJSONRequiresYes(t *testing.T) {
	dir := testRepo(t)
	gittest.Run(t, dir, "branch", "merged")
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--json"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "requires --yes")
}
