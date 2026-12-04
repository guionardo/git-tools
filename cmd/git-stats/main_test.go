package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/guionardo/git-tools/internal/gittest"
	"github.com/guionardo/git-tools/tools/stats"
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
	if err := os.WriteFile(dir+"/a.txt", []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	gittest.Run(t, dir, args...)
}

func TestRunJSON(t *testing.T) {
	dir := testRepo(t)
	var stdout, stderr bytes.Buffer

	code := run([]string{"--directory", dir, "--json"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Empty(t, stderr.String())
	var report stats.Report
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &report))
	require.Equal(t, 1, report.Commits)
	require.Equal(t, "main", report.Branch)
}

func TestRunInvalidSince(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--since", "2025-13-01"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "invalid --since")
}

func TestRunRepeatedAuthor(t *testing.T) {
	dir := testRepo(t)
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--author", "Test", "--author", "Other", "--json"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	var report stats.Report
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &report))
	require.Equal(t, 1, report.Commits)
}

func TestRunShowsVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--version"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Contains(t, stdout.String(), "git-stats")
}

func TestRunFailsOutsideRepository(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", t.TempDir()}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.NotEmpty(t, stderr.String())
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
	require.True(t, strings.Contains(stderr.String(), "Usage: git stats"))
}

func TestRunNoMergesFlag(t *testing.T) {
	dir := testRepo(t)
	var stdout, stderr bytes.Buffer

	code := run([]string{"-d", dir, "--no-merges", "--json"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	var report stats.Report
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &report))
	require.Equal(t, 1, report.Commits)
}
