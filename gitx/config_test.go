package gitx

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const sampleConfig = `[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
[remote "origin"]
	url = git@github.com:guionardo/git-tools.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "upstream"]
	url = https://example.com/team/project.git
	fetch = +refs/heads/*:refs/remotes/upstream/*
[branch "main"]
	remote = origin
`

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig(strings.NewReader(sampleConfig))
	require.NoError(t, err)
	require.Equal(t, "git-tools", cfg.RepositoryName)
	require.Len(t, cfg.Remotes, 2)
	require.Equal(t, Remote{
		Name:  "origin",
		URL:   "git@github.com:guionardo/git-tools.git",
		URLs:  []string{"git@github.com:guionardo/git-tools.git"},
		Fetch: "+refs/heads/*:refs/remotes/origin/*",
	}, cfg.Remotes[0])
	require.Equal(t, "upstream", cfg.Remotes[1].Name)
}

func TestParseConfigKeepsRemoteWithoutFetch(t *testing.T) {
	cfg, err := ParseConfig(strings.NewReader("[remote \"origin\"]\n\turl = https://example.com/a/b.git\n"))
	require.NoError(t, err)
	require.Len(t, cfg.Remotes, 1)
	require.Empty(t, cfg.Remotes[0].Fetch)
}

func TestParseConfigWithoutRemotesFails(t *testing.T) {
	_, err := ParseConfig(strings.NewReader("[core]\n\tbare = false\n"))
	require.ErrorIs(t, err, ErrNoRemotes)
}

func TestLoadConfigFromRepository(t *testing.T) {
	dir := newRepo(t)
	gitIn(t, dir, "remote", "add", "origin", "https://github.com/guionardo/git-tools.git")

	cfg, err := LoadConfig(context.Background(), newRunner(t, dir))
	require.NoError(t, err)
	require.Equal(t, "git-tools", cfg.RepositoryName)
	require.Len(t, cfg.Remotes, 1)
	require.Equal(t, "origin", cfg.Remotes[0].Name)
	require.Equal(t, "https://github.com/guionardo/git-tools.git", cfg.Remotes[0].URL)
}

func TestLoadConfigFileMissing(t *testing.T) {
	_, err := LoadConfigFile(filepath.Join(t.TempDir(), "nope"))
	require.Error(t, err)
}

func TestParseConfigMultipleURLsPushURLAndQuotes(t *testing.T) {
	cfg, err := ParseConfig(strings.NewReader(`[remote "origin"]
	url = "https://example.com/team/repo.git"
	url = git@github.com:guionardo/other.git
	pushurl = git@github.com:guionardo/push.git
	fetch = +refs/heads/*:refs/remotes/origin/*
`))
	require.NoError(t, err)
	require.Len(t, cfg.Remotes, 1)
	remote := cfg.Remotes[0]
	require.Equal(t, "https://example.com/team/repo.git", remote.URL)
	require.Equal(t, []string{
		"https://example.com/team/repo.git",
		"git@github.com:guionardo/other.git",
	}, remote.URLs)
	require.Equal(t, "git@github.com:guionardo/push.git", remote.PushURL)
}

func TestParseConfigMergesRepeatedSections(t *testing.T) {
	cfg, err := ParseConfig(strings.NewReader(`[remote "origin"]
	url = https://example.com/team/repo.git
[remote "upstream"]
	url = https://example.com/team/upstream.git
[remote "origin"]
	fetch = +refs/heads/*:refs/remotes/origin/*
`))
	require.NoError(t, err)
	require.Len(t, cfg.Remotes, 2)
	require.Equal(t, "origin", cfg.Remotes[0].Name)
	require.Equal(t, "+refs/heads/*:refs/remotes/origin/*", cfg.Remotes[0].Fetch)
}
