package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/guionardo/git-tools/tools/purge"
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
		dir, target                               string
		protect                                   stringList
		dryRun, yes, verbose, asJSON, showVersion bool
	)
	fs := flag.NewFlagSet("git purge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&dir, "d", ".", "repository directory")
	fs.StringVar(&dir, "directory", ".", "repository directory")
	fs.StringVar(&target, "target", "", "merge target (default: auto-detect)")
	fs.Var(&protect, "protect", "protected branch name or glob (repeatable, comma-separated)")
	fs.BoolVar(&dryRun, "dry-run", false, "print the plan, mutate nothing")
	fs.BoolVar(&yes, "yes", false, "confirm without prompting")
	fs.BoolVar(&verbose, "verbose", false, "echo every git invocation")
	fs.BoolVar(&asJSON, "json", false, "emit JSON instead of the human plan/report")
	fs.BoolVar(&showVersion, "version", false, "print build version and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: git purge [flags]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "purge: positional arguments are not accepted")
		return 1
	}
	if showVersion {
		_, _ = fmt.Fprintf(stdout, "git-purge %s\n", version)
		return 0
	}

	report, err := purge.Run(context.Background(), purge.Options{
		Dir:     dir,
		Target:  target,
		Protect: protect,
		DryRun:  dryRun,
		Yes:     yes,
		Verbose: verbose,
		JSON:    asJSON,
		Out:     stdout,
		In:      os.Stdin,
		Log:     stderr,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	if len(report.Failed) > 0 {
		return 2
	}
	return 0
}
