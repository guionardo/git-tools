package url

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

	"github.com/guionardo/git-tools/gitx"
)

func testRepo(t *testing.T, remotes ...[2]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available on PATH")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	for _, remote := range remotes {
		gitIn(t, dir, "remote", "add", remote[0], remote[1])
	}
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

func runnerFor(t *testing.T, dir string) gitx.Runner {
	t.Helper()
	r, err := gitx.NewRunner(dir)
	require.NoError(t, err)
	return r
}

func TestResolvePrefersOrigin(t *testing.T) {
	dir := testRepo(t,
		[2]string{"upstream", "https://example.com/team/upstream.git"},
		[2]string{"origin", "git@github.com:guionardo/git-tools.git"},
	)

	got, err := Resolve(context.Background(), runnerFor(t, dir), "")
	require.NoError(t, err)
	require.Equal(t, "https://github.com/guionardo/git-tools", got)
}

func TestResolveFallsBackToFirstRemote(t *testing.T) {
	dir := testRepo(t, [2]string{"upstream", "https://example.com/team/upstream.git"})

	got, err := Resolve(context.Background(), runnerFor(t, dir), "")
	require.NoError(t, err)
	require.Equal(t, "https://example.com/team/upstream", got)
}

func TestResolveExplicitRemote(t *testing.T) {
	dir := testRepo(t,
		[2]string{"origin", "https://github.com/guionardo/git-tools.git"},
		[2]string{"upstream", "https://example.com/team/upstream.git"},
	)

	got, err := Resolve(context.Background(), runnerFor(t, dir), "upstream")
	require.NoError(t, err)
	require.Equal(t, "https://example.com/team/upstream", got)
}

func TestResolveUnknownRemoteListsAvailable(t *testing.T) {
	dir := testRepo(t,
		[2]string{"origin", "https://github.com/guionardo/git-tools.git"},
		[2]string{"upstream", "https://example.com/team/upstream.git"},
	)

	_, err := Resolve(context.Background(), runnerFor(t, dir), "missing")
	require.ErrorIs(t, err, ErrRemoteNotFound)
	require.Contains(t, err.Error(), "origin")
	require.Contains(t, err.Error(), "upstream")
}

func TestResolveWithoutRemotes(t *testing.T) {
	dir := testRepo(t)

	_, err := Resolve(context.Background(), runnerFor(t, dir), "")
	require.ErrorIs(t, err, gitx.ErrNoRemotes)
}

func TestResolveUnsupportedURL(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "ftp://example.com/repo.git"})

	_, err := Resolve(context.Background(), runnerFor(t, dir), "")
	require.ErrorIs(t, err, ErrUnsupportedURL)
}

func TestResolveFromSubdirectoryAndBareRepo(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "https://github.com/guionardo/git-tools.git"})
	sub := filepath.Join(dir, "nested", "dir")
	require.NoError(t, os.MkdirAll(sub, 0o750))

	got, err := Resolve(context.Background(), runnerFor(t, sub), "")
	require.NoError(t, err)
	require.Equal(t, "https://github.com/guionardo/git-tools", got)

	bare := t.TempDir()
	gitIn(t, bare, "init", "-q", "--bare")
	gitIn(t, bare, "remote", "add", "origin", "git@gitlab.com:team/project.git")
	got, err = Resolve(context.Background(), runnerFor(t, bare), "")
	require.NoError(t, err)
	require.Equal(t, "https://gitlab.com/team/project", got)
}

func TestRunPrintsAndOpens(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "git@github.com:guionardo/git-tools.git"})
	var (
		out    bytes.Buffer
		opened string
	)
	err := Run(context.Background(), Options{
		Dir:  dir,
		Open: true,
		Opener: func(target string) error {
			opened = target
			return nil
		},
		Out: &out,
	})
	require.NoError(t, err)
	require.Equal(t, "https://github.com/guionardo/git-tools\n", out.String())
	require.Equal(t, "https://github.com/guionardo/git-tools", opened)
}

func TestRunDoesNotOpenByDefault(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "https://github.com/guionardo/git-tools.git"})
	var out bytes.Buffer
	err := Run(context.Background(), Options{
		Dir: dir,
		Opener: func(string) error {
			t.Fatal("opener must not be called without --open")
			return nil
		},
		Out: &out,
	})
	require.NoError(t, err)
	require.Equal(t, "https://github.com/guionardo/git-tools\n", out.String())
}

func TestRunOpenFailure(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "https://github.com/guionardo/git-tools.git"})
	var out bytes.Buffer
	err := Run(context.Background(), Options{
		Dir:    dir,
		Open:   true,
		Opener: func(string) error { return errors.New("no browser") },
		Out:    &out,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "no browser")
}

func TestRunRequiresOut(t *testing.T) {
	dir := testRepo(t, [2]string{"origin", "https://github.com/guionardo/git-tools.git"})
	err := Run(context.Background(), Options{Dir: dir})
	require.Error(t, err)
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)

	got, err := expandHome("~/projects")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "projects"), got)

	got, err = expandHome("~")
	require.NoError(t, err)
	require.Equal(t, home, got)

	got, err = expandHome("relative/path")
	require.NoError(t, err)
	require.Equal(t, "relative/path", got)
}

func TestExpandHomeUsedByRun(t *testing.T) {
	if _, err := os.UserHomeDir(); err != nil {
		t.Skip("no home directory")
	}
	dir := testRepo(t, [2]string{"origin", "https://github.com/guionardo/git-tools.git"})
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	rel, err := filepath.Rel(home, dir)
	require.NoError(t, err)
	if strings.HasPrefix(rel, "..") {
		t.Skip("temp dir is outside the home directory")
	}

	var out bytes.Buffer
	err = Run(context.Background(), Options{Dir: "~/" + filepath.ToSlash(rel), Out: &out})
	require.NoError(t, err)
	require.Equal(t, "https://github.com/guionardo/git-tools\n", out.String())
}
