package gitx

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseGitVersion(t *testing.T) {
	tests := []struct {
		output string
		want   gitVersion
		ok     bool
	}{
		{"git version 2.31.0", gitVersion{2, 31, 0}, true},
		{"git version 2.39.3 (Apple Git-145)", gitVersion{2, 39, 3}, true},
		{"git version 2.39.3.windows.1", gitVersion{2, 39, 3}, true},
		{"git version 2.31", gitVersion{2, 31, 0}, true},
		{"git version" + "\n", gitVersion{}, false},
		{"not a version", gitVersion{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.output, func(t *testing.T) {
			got, ok := parseGitVersion(tt.output)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGitVersionAtLeast(t *testing.T) {
	minimum := gitVersion{2, 31, 0}
	require.True(t, gitVersion{2, 31, 0}.atLeast(minimum))
	require.True(t, gitVersion{2, 31, 1}.atLeast(minimum))
	require.True(t, gitVersion{3, 0, 0}.atLeast(minimum))
	require.False(t, gitVersion{2, 30, 9}.atLeast(minimum))
	require.False(t, gitVersion{1, 99, 99}.atLeast(minimum))
}

func TestNewRunnerRejectsOldGit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell shim is not portable to Windows")
	}
	dir := t.TempDir()
	shim := filepath.Join(dir, "git")
	require.NoError(t, os.WriteFile(shim, []byte("#!/bin/sh\necho 'git version 2.30.0'\n"), 0o700))
	t.Setenv("PATH", dir)

	_, err := NewRunner(t.TempDir())
	require.ErrorIs(t, err, ErrGitTooOld)
	require.Contains(t, err.Error(), "2.30.0")
	require.Contains(t, err.Error(), MinimumGitVersion)
}

func TestNewRunnerAcceptsMinimumGit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell shim is not portable to Windows")
	}
	dir := t.TempDir()
	shim := filepath.Join(dir, "git")
	require.NoError(t, os.WriteFile(shim, []byte("#!/bin/sh\necho 'git version 2.31.0'\n"), 0o700))
	t.Setenv("PATH", dir)

	_, err := NewRunner(t.TempDir())
	require.NoError(t, err)
}
