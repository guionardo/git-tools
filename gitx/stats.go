package gitx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Commit is one parsed entry of git log --shortstat.
type Commit struct {
	Hash         string
	Author       string
	AuthorEmail  string
	Timestamp    time.Time
	ChangedFiles int
	Insertions   int
	Deletions    int
}

// StatsFilter narrows ReadStats results. Zero time values mean unbounded.
type StatsFilter struct {
	Since    time.Time
	Until    time.Time
	Authors  []string
	Branch   string
	NoMerges bool
}

var shortStatRe = regexp.MustCompile(`(\d+) files? changed(?:, (\d+) insertions?\(\+\))?(?:, (\d+) deletions?\(-\))?`)

// Log returns raw git log output for the filter, using a NUL-free record
// format that ParseStats understands.
func (r *execRunner) Log(ctx context.Context, filter StatsFilter) ([]byte, error) {
	args := []string{"log", "--shortstat", "--reverse", "--format=%x1e%H%x1f%an%x1f%ae%x1f%aI"}
	if filter.NoMerges {
		args = append(args, "--no-merges")
	}
	if !filter.Since.IsZero() {
		args = append(args, "--since="+filter.Since.Format(time.RFC3339))
	}
	if !filter.Until.IsZero() {
		args = append(args, "--until="+filter.Until.Format(time.RFC3339))
	}
	for _, author := range filter.Authors {
		args = append(args, "--author="+author)
	}
	if filter.Branch != "" {
		if strings.HasPrefix(filter.Branch, "-") {
			return nil, fmt.Errorf("invalid branch %q for stats", filter.Branch)
		}
		args = append(args, filter.Branch)
	}
	stdout, stderr, err := r.runGit(ctx, args...)
	if err != nil {
		return nil, fmt.Errorf("git log: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return stdout, nil
}

// ReadStats runs git log through the runner and parses the result.
func ReadStats(ctx context.Context, r Runner, filter StatsFilter) ([]Commit, error) {
	output, err := r.Log(ctx, filter)
	if err != nil {
		return nil, err
	}
	return ParseStats(bytes.NewReader(output))
}

// ParseStats parses the record format emitted by Log.
func ParseStats(r io.Reader) ([]Commit, error) {
	output, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read git log: %w", err)
	}
	var commits []Commit
	for record := range strings.SplitSeq(string(output), "\x1e") {
		if record == "" {
			continue
		}
		parts := strings.SplitN(record, "\x1f", 4)
		if len(parts) != 4 {
			continue
		}
		dateLine, rest, _ := strings.Cut(parts[3], "\n")
		timestamp, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(dateLine))
		if parseErr != nil {
			continue
		}
		commit := Commit{
			Hash:        parts[0],
			Author:      parts[1],
			AuthorEmail: parts[2],
			Timestamp:   timestamp.UTC(),
		}
		if m := shortStatRe.FindStringSubmatch(rest); m != nil {
			commit.ChangedFiles, _ = strconv.Atoi(m[1])
			commit.Insertions, _ = strconv.Atoi(m[2])
			commit.Deletions, _ = strconv.Atoi(m[3])
		}
		commits = append(commits, commit)
	}
	return commits, nil
}

// AuthorStats aggregates one author's commits.
type AuthorStats struct {
	Name         string
	Email        string
	Commits      int
	ChangedFiles int
	Insertions   int
	Deletions    int
	First        time.Time
	Last         time.Time
}

// Summary aggregates a commit list, sorted by commit count (descending) then email.
type Summary struct {
	Commits      int
	ChangedFiles int
	Insertions   int
	Deletions    int
	First        time.Time
	Last         time.Time
	Authors      []AuthorStats
}

// Summarize aggregates commits per author and in total.
func Summarize(commits []Commit) Summary {
	summary := Summary{Commits: len(commits)}
	byEmail := make(map[string]*AuthorStats)
	for _, commit := range commits {
		summary.ChangedFiles += commit.ChangedFiles
		summary.Insertions += commit.Insertions
		summary.Deletions += commit.Deletions
		if summary.First.IsZero() || commit.Timestamp.Before(summary.First) {
			summary.First = commit.Timestamp
		}
		if summary.Last.IsZero() || commit.Timestamp.After(summary.Last) {
			summary.Last = commit.Timestamp
		}

		author, ok := byEmail[commit.AuthorEmail]
		if !ok {
			author = &AuthorStats{Name: commit.Author, Email: commit.AuthorEmail}
			byEmail[commit.AuthorEmail] = author
		}
		author.Commits++
		author.ChangedFiles += commit.ChangedFiles
		author.Insertions += commit.Insertions
		author.Deletions += commit.Deletions
		if author.First.IsZero() || commit.Timestamp.Before(author.First) {
			author.First = commit.Timestamp
		}
		if author.Last.IsZero() || commit.Timestamp.After(author.Last) {
			author.Last = commit.Timestamp
		}
	}

	summary.Authors = make([]AuthorStats, 0, len(byEmail))
	for _, author := range byEmail {
		summary.Authors = append(summary.Authors, *author)
	}
	slices.SortFunc(summary.Authors, func(a, b AuthorStats) int {
		if a.Commits != b.Commits {
			return b.Commits - a.Commits
		}
		return strings.Compare(a.Email, b.Email)
	})
	return summary
}
