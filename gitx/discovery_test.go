package gitx

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRootAndGitPath(t *testing.T) {
	dir := newRepo(t)
	resolved, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)

	root, err := newRunner(t, dir).Root(context.Background())
	require.NoError(t, err)
	require.Equal(t, resolved, root)

	configPath, err := newRunner(t, dir).GitPath(context.Background(), "config")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(resolved, ".git", "config"), configPath)

	sub := filepath.Join(dir, "sub", "dir")
	require.NoError(t, os.MkdirAll(sub, 0o750))
	subRunner := newRunner(t, sub)
	root, err = subRunner.Root(context.Background())
	require.NoError(t, err)
	require.Equal(t, resolved, root)
	configPath, err = subRunner.GitPath(context.Background(), "config")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(resolved, ".git", "config"), configPath)
}
