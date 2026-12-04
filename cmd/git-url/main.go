package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/guionardo/git-tools/tools/url"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var (
		dir, remote       string
		open, showVersion bool
	)
	fs := flag.NewFlagSet("git url", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&dir, "d", ".", "repository directory")
	fs.StringVar(&dir, "directory", ".", "repository directory")
	fs.StringVar(&remote, "r", "", "remote to use (default: origin, else first)")
	fs.StringVar(&remote, "remote", "", "remote to use (default: origin, else first)")
	fs.BoolVar(&open, "open", false, "open the URL in the default browser")
	fs.BoolVar(&showVersion, "version", false, "print build version and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: git url [flags]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "url: positional arguments are not accepted")
		return 1
	}
	if showVersion {
		_, _ = fmt.Fprintf(stdout, "git-url %s\n", version)
		return 0
	}

	if err := url.Run(context.Background(), url.Options{
		Dir:    dir,
		Remote: remote,
		Open:   open,
		Out:    stdout,
	}); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
