package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/guionardo/git-tools/tools/stats"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func run(args []string, stdout, stderr io.Writer) int {
	var (
		dir, since, until, branch     string
		authors                       stringList
		asJSON, noMerges, showVersion bool
	)
	fs := flag.NewFlagSet("git stats", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&dir, "d", ".", "repository directory")
	fs.StringVar(&dir, "directory", ".", "repository directory")
	fs.StringVar(&since, "since", "", "include commits on/after this date or timestamp")
	fs.StringVar(&until, "until", "", "include commits on/before this date or timestamp")
	fs.Var(&authors, "author", "author filter (repeatable, git --author syntax)")
	fs.StringVar(&branch, "branch", "", "history to read (default: current branch)")
	fs.BoolVar(&asJSON, "json", false, "emit JSON instead of the human table")
	fs.BoolVar(&noMerges, "no-merges", false, "exclude merge commits")
	fs.BoolVar(&showVersion, "version", false, "print build version and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: git stats [flags]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "stats: positional arguments are not accepted")
		return 1
	}
	if showVersion {
		_, _ = fmt.Fprintf(stdout, "git-stats %s\n", version)
		return 0
	}

	opts := stats.Options{
		Dir:      dir,
		Branch:   branch,
		Authors:  authors,
		NoMerges: noMerges,
		JSON:     asJSON,
		Out:      stdout,
	}
	if since != "" {
		parsed, err := stats.ParseTime(since, false)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "invalid --since value %q: %v\n", since, err)
			return 1
		}
		opts.Since = parsed
	}
	if until != "" {
		parsed, err := stats.ParseTime(until, true)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "invalid --until value %q: %v\n", until, err)
			return 1
		}
		opts.Until = parsed
	}

	if err := stats.Run(context.Background(), opts); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
