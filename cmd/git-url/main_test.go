package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func testRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available on PATH")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "remote", "add", "origin", "https://github.com/guionardo/git-tools.git")
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestRunPrintsURL(t *testing.T) {
	dir := testRepo(t)
	var stdout, stderr bytes.Buffer

	code := run([]string{"--directory", dir}, &stdout, &stderr)

	require.Zero(t, code)
	require.Equal(t, "https://github.com/guionardo/git-tools\n", stdout.String())
	require.Empty(t, stderr.String())
}

func TestRunShowsVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--version"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Contains(t, stdout.String(), "git-url")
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
	require.True(t, strings.Contains(stderr.String(), "Usage: git url"))
}
