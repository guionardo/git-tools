// Package stats reports repository history totals and per-author aggregates.
package stats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/guionardo/git-tools/gitx"
)

const dateLayout = "2006-01-02"

// Author is one row of the per-author summary.
type Author struct {
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Commits      int       `json:"commits"`
	ChangedFiles int       `json:"changedFiles"`
	Insertions   int       `json:"insertions"`
	Deletions    int       `json:"deletions"`
	First        time.Time `json:"first"`
	Last         time.Time `json:"last"`
}

// Report is the machine-readable summary; also the shape of --json output.
type Report struct {
	Repository   string     `json:"repository"`
	Remote       string     `json:"remote"`
	Branch       string     `json:"branch"`
	Commits      int        `json:"commits"`
	ChangedFiles int        `json:"changedFiles"`
	Insertions   int        `json:"insertions"`
	Deletions    int        `json:"deletions"`
	First        *time.Time `json:"first,omitempty"`
	Last         *time.Time `json:"last,omitempty"`
	Authors      []Author   `json:"authors"`
}

// Options configures Run.
type Options struct {
	Dir     string
	Since   time.Time
	Until   time.Time
	Authors []string
	Branch  string
	JSON    bool
	Runner  gitx.Runner
	Out     io.Writer
}

// ParseTime accepts YYYY-MM-DD or RFC3339. Date-only values use the local time
// zone; with endOfDay the result is the last instant of that day.
func ParseTime(value string, endOfDay bool) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, nil
	}
	date, err := time.ParseInLocation(dateLayout, value, time.Local)
	if err != nil {
		return time.Time{}, errors.New("expected YYYY-MM-DD or RFC3339")
	}
	if endOfDay {
		return date.AddDate(0, 0, 1).Add(-time.Nanosecond), nil
	}
	return date, nil
}

// Collect reads and aggregates stats without printing.
func Collect(ctx context.Context, r gitx.Runner, filter gitx.StatsFilter) (Report, error) {
	commits, err := gitx.ReadStats(ctx, r, filter)
	if err != nil {
		return Report{}, err
	}
	summary := gitx.Summarize(commits)

	report := Report{
		Branch:       filter.Branch,
		Commits:      summary.Commits,
		ChangedFiles: summary.ChangedFiles,
		Insertions:   summary.Insertions,
		Deletions:    summary.Deletions,
		Authors:      make([]Author, 0, len(summary.Authors)),
	}
	if summary.Commits > 0 {
		first, last := summary.First, summary.Last
		report.First, report.Last = &first, &last
	}
	for _, author := range summary.Authors {
		report.Authors = append(report.Authors, Author{
			Name:         author.Name,
			Email:        author.Email,
			Commits:      author.Commits,
			ChangedFiles: author.ChangedFiles,
			Insertions:   author.Insertions,
			Deletions:    author.Deletions,
			First:        author.First,
			Last:         author.Last,
		})
	}
	if report.Branch == "" {
		report.Branch, _ = r.CurrentBranch(ctx)
	}
	if cfg, cfgErr := gitx.LoadConfig(ctx, r); cfgErr == nil {
		report.Repository = cfg.RepositoryName
		if remote, ok := preferredRemote(cfg.Remotes); ok {
			report.Remote, _ = gitx.NormalizeRemoteURL(remote.URL)
		}
	}
	return report, nil
}

// Run collects stats and prints the human table or JSON. It never calls os.Exit.
func Run(ctx context.Context, opts Options) error {
	if opts.Out == nil {
		return errors.New("stats: Out writer is required")
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	expanded, err := expandHome(dir)
	if err != nil {
		return err
	}
	r := opts.Runner
	if r == nil {
		if r, err = gitx.NewRunner(expanded); err != nil {
			return err
		}
	}
	report, err := Collect(ctx, r, gitx.StatsFilter{
		Since:   opts.Since,
		Until:   opts.Until,
		Authors: opts.Authors,
		Branch:  opts.Branch,
	})
	if err != nil {
		return err
	}
	if opts.JSON {
		return writeJSON(opts.Out, report)
	}
	return writeHuman(opts.Out, report)
}

func writeHuman(w io.Writer, report Report) error {
	repository := report.Repository
	if repository == "" {
		repository = "---"
	}
	if report.Remote != "" {
		repository += " (" + report.Remote + ")"
	}
	branch := report.Branch
	if branch == "" {
		branch = "(detached)"
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	rows := [][2]string{
		{"Repository:", repository},
		{"Branch:", branch},
		{"Commits:", strconv.Itoa(report.Commits)},
		{"Files:", strconv.Itoa(report.ChangedFiles)},
		{"Lines:", fmt.Sprintf("+%d -%d", report.Insertions, report.Deletions)},
		{"First:", formatDate(report.First)},
		{"Last:", formatDate(report.Last)},
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(tw, "%s\t%s\n", row[0], row[1]); err != nil {
			return fmt.Errorf("write stats: %w", err)
		}
	}
	if report.Commits == 0 {
		if _, err := fmt.Fprintln(tw, "\nNo commits in the selected range."); err != nil {
			return fmt.Errorf("write stats: %w", err)
		}
		return tw.Flush()
	}

	if _, err := fmt.Fprintln(tw); err != nil {
		return fmt.Errorf("write stats: %w", err)
	}
	if _, err := fmt.Fprintln(tw, "AUTHOR\tCOMMITS\tFILES\t+LINES\t-LINES\tFIRST\tLAST"); err != nil {
		return fmt.Errorf("write stats: %w", err)
	}
	for _, author := range report.Authors {
		name := author.Name
		if name == "" {
			name = author.Email
		} else {
			name += " <" + author.Email + ">"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%s\t%s\n",
			name, author.Commits, author.ChangedFiles, author.Insertions, author.Deletions,
			formatDate(&author.First), formatDate(&author.Last)); err != nil {
			return fmt.Errorf("write stats: %w", err)
		}
	}
	return tw.Flush()
}

func writeJSON(w io.Writer, report Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("write stats: %w", err)
	}
	return nil
}

func formatDate(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format(dateLayout)
}

func preferredRemote(remotes []gitx.Remote) (gitx.Remote, bool) {
	if len(remotes) == 0 {
		return gitx.Remote{}, false
	}
	for _, remote := range remotes {
		if remote.Name == "origin" {
			return remote, true
		}
	}
	return remotes[0], true
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
}
