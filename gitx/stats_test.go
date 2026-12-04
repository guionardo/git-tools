package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	recordSep = "\x1e"
	unitSep   = "\x1f"
)

func statsFixture(records ...string) string {
	return recordSep + strings.Join(records, recordSep)
}

func statsRecord(hash, author, email, date, shortstat string) string {
	return hash + unitSep + author + unitSep + email + unitSep + date + "\n" + shortstat
}

func TestParseStats(t *testing.T) {
	fixture := statsFixture(
		statsRecord("abc123", "Alice", "alice@example.com", "2025-01-02T03:04:05+00:00",
			"\n 2 files changed, 5 insertions(+), 3 deletions(-)\n"),
		statsRecord("def456", "Bob", "bob@example.com", "2025-02-03T04:05:06Z",
			"\n 1 file changed, 1 insertion(+)\n"),
		statsRecord("ghi789", "Bob", "bob@example.com", "2025-03-04T05:06:07Z", ""),
	)

	commits, err := ParseStats(strings.NewReader(fixture))
	require.NoError(t, err)
	require.Len(t, commits, 3)

	require.Equal(t, Commit{
		Hash:         "abc123",
		Author:       "Alice",
		AuthorEmail:  "alice@example.com",
		Timestamp:    time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
		ChangedFiles: 2,
		Insertions:   5,
		Deletions:    3,
	}, commits[0])

	require.Equal(t, 1, commits[1].ChangedFiles)
	require.Equal(t, 1, commits[1].Insertions)
	require.Zero(t, commits[1].Deletions)
	require.Zero(t, commits[2].ChangedFiles)
}

func TestParseStatsIgnoresMalformedRecords(t *testing.T) {
	fixture := statsFixture("garbage", statsRecord("abc", "A", "a@example.com", "2025-01-01T00:00:00Z", ""))
	commits, err := ParseStats(strings.NewReader(fixture))
	require.NoError(t, err)
	require.Len(t, commits, 1)
	require.Equal(t, "abc", commits[0].Hash)
}

func TestReadStatsFromRepository(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\nc\n"), 0o600))
	gitIn(t, dir, "add", "b.txt")
	gitIn(t, dir, "commit", "-q", "-m", "second")

	commits, err := ReadStats(context.Background(), newRunner(t, dir), StatsFilter{})
	require.NoError(t, err)
	require.Len(t, commits, 2)
	require.Equal(t, "initial", firstLine(commitMessage(t, dir, commits[0].Hash)))
	require.Equal(t, 1, commits[0].ChangedFiles)
	require.Equal(t, 1, commits[1].ChangedFiles)
	require.Equal(t, 2, commits[1].Insertions)
}

func TestReadStatsFiltersByAuthorAndDate(t *testing.T) {
	dir := newEmptyRepo(t)
	commitAs(t, dir, "Other", "other@example.com", "2019-01-01T00:00:00Z", "old")
	commitAs(t, dir, "Test", "test@example.com", "2025-06-01T00:00:00Z", "recent")

	r := newRunner(t, dir)
	since := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	commits, err := ReadStats(context.Background(), r, StatsFilter{Since: since})
	require.NoError(t, err)
	require.Len(t, commits, 1)
	require.Equal(t, "recent", firstLine(commitMessage(t, dir, commits[0].Hash)))

	commits, err = ReadStats(context.Background(), r, StatsFilter{Authors: []string{"Other"}})
	require.NoError(t, err)
	require.Len(t, commits, 1)
	require.Equal(t, "old", firstLine(commitMessage(t, dir, commits[0].Hash)))

	commits, err = ReadStats(context.Background(), r, StatsFilter{Authors: []string{"Nobody"}})
	require.NoError(t, err)
	require.Empty(t, commits)
}

func TestSummarize(t *testing.T) {
	commits := []Commit{
		{Author: "Alice", AuthorEmail: "alice@example.com", Timestamp: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC), ChangedFiles: 2, Insertions: 10, Deletions: 1},
		{Author: "Bob", AuthorEmail: "bob@example.com", Timestamp: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), ChangedFiles: 1, Insertions: 2, Deletions: 3},
		{Author: "Alice", AuthorEmail: "alice@example.com", Timestamp: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), ChangedFiles: 3, Insertions: 4, Deletions: 5},
	}

	summary := Summarize(commits)
	require.Equal(t, 3, summary.Commits)
	require.Equal(t, 6, summary.ChangedFiles)
	require.Equal(t, 16, summary.Insertions)
	require.Equal(t, 9, summary.Deletions)
	require.Equal(t, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), summary.First)
	require.Equal(t, time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), summary.Last)

	require.Len(t, summary.Authors, 2)
	require.Equal(t, "alice@example.com", summary.Authors[0].Email)
	require.Equal(t, 2, summary.Authors[0].Commits)
	require.Equal(t, 5, summary.Authors[0].ChangedFiles)
	require.Equal(t, "bob@example.com", summary.Authors[1].Email)
}

func commitAs(t *testing.T, dir, name, email, date, message string) {
	t.Helper()
	enc := "GIT_AUTHOR_DATE=" + date
	comm := "GIT_COMMITTER_DATE=" + date
	cmdEnv := []string{
		enc, comm,
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + email,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + email,
	}
	file := filepath.Join(dir, strings.ReplaceAll(message, " ", "-")+".txt")
	require.NoError(t, os.WriteFile(file, []byte(message+"\n"), 0o600))
	gitInEnv(t, dir, cmdEnv, "add", file)
	gitInEnv(t, dir, cmdEnv, "commit", "-q", "-m", message)
}

func gitInEnv(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := gitCommand(dir, env, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func commitMessage(t *testing.T, dir, hash string) string {
	t.Helper()
	cmd := gitCommand(dir, nil, "log", "-1", "--format=%s", hash)
	out, err := cmd.Output()
	require.NoError(t, err)
	return string(out)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
