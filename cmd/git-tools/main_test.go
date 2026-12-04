package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"version"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Contains(t, stdout.String(), "git-tools")
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"help"}, &stdout, &stderr)

	require.Zero(t, code)
	require.Contains(t, stdout.String(), "Usage: git tools")
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"nope"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "unknown command")
}

func TestRunInstallDryRun(t *testing.T) {
	target := filepath.Join(t.TempDir(), "bin")
	var stdout, stderr bytes.Buffer

	code := run([]string{"install", "--dry-run", "--from", "/nope", "--dir", target, "git-url"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	require.Contains(t, stdout.String(), "Would install git-url")
}

func TestRunInstallUnknownTool(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"install", "--dry-run", "--dir", t.TempDir(), "nope"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.Contains(t, stderr.String(), "unknown tool")
}

func TestRunUninstallDryRun(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"uninstall", "--dry-run", "--dir", t.TempDir(), "git-url"}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	require.Contains(t, stdout.String(), "Would remove")
}

func TestRunList(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"list", "--dir", t.TempDir()}, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	require.Contains(t, stdout.String(), "git-url")
	require.Contains(t, stdout.String(), "missing")
}

func TestRunListRejectsPositionalArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"list", "extra"}, &stdout, &stderr)

	require.Equal(t, 1, code)
	require.True(t, strings.Contains(stderr.String(), "positional arguments"))
}
