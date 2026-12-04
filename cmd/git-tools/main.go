package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/guionardo/git-tools/tools/install"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stdout)
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	case "version", "--version":
		_, _ = fmt.Fprintf(stdout, "git-tools %s\n", version)
		return 0
	case "install":
		return runInstall("install", args[1:], stdout, stderr)
	case "update":
		return runInstall("update", args[1:], stdout, stderr)
	case "uninstall":
		return runUninstall(args[1:], stdout, stderr)
	case "list":
		return runList(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		usage(stderr)
		return 1
	}
}

func usage(w io.Writer) {
	_, _ = fmt.Fprint(w, `Usage: git tools <command>

Commands:
  install [tool...]    install release binaries (default: all)
  update [tool...]     install the latest release
  uninstall [tool...]  remove installed binaries
  list                 show installed tools
  version              print build version
  help                 show this help

Run "git tools <command> --help" for command flags.
`)
}

type sourceFlags struct {
	dir, from, tag string
	dryRun         bool
}

func (f *sourceFlags) register(fs *flag.FlagSet, withSource bool) {
	fs.StringVar(&f.dir, "dir", "", "install directory (default: per-user bin)")
	fs.BoolVar(&f.dryRun, "dry-run", false, "print actions, change nothing")
	if withSource {
		fs.StringVar(&f.from, "from", "", "local archive or release directory")
		fs.StringVar(&f.tag, "version", "", "release tag (default: latest)")
	}
}

func runInstall(command string, args []string, stdout, stderr io.Writer) int {
	var flags sourceFlags
	fs := flag.NewFlagSet("git tools "+command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	flags.register(fs, true)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "Usage: git tools %s [tool...] [flags]\n", command)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	err := install.Install(context.Background(), install.Options{
		Dir:     flags.dir,
		From:    flags.from,
		Version: flags.tag,
		DryRun:  flags.dryRun,
		Tools:   fs.Args(),
		Out:     stdout,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runUninstall(args []string, stdout, stderr io.Writer) int {
	var flags sourceFlags
	fs := flag.NewFlagSet("git tools uninstall", flag.ContinueOnError)
	fs.SetOutput(stderr)
	flags.register(fs, false)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: git tools uninstall [tool...] [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	err := install.Uninstall(context.Background(), install.Options{
		Dir:    flags.dir,
		DryRun: flags.dryRun,
		Tools:  fs.Args(),
		Out:    stdout,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runList(args []string, stdout, stderr io.Writer) int {
	var flags sourceFlags
	fs := flag.NewFlagSet("git tools list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	flags.register(fs, false)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: git tools list [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "list: positional arguments are not accepted")
		return 1
	}
	if err := install.List(context.Background(), install.Options{Dir: flags.dir, Out: stdout}); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
