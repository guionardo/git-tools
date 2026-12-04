// Package url resolves a repository's remote into its HTTPS web URL.
package url

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/guionardo/git-tools/gitx"
)

// Sentinel errors returned by Resolve and Run.
var (
	ErrRemoteNotFound = errors.New("remote not found")
	ErrUnsupportedURL = errors.New("unsupported remote URL")
)

// Options configures Run.
type Options struct {
	Dir    string
	Remote string
	Open   bool
	Runner gitx.Runner
	Opener func(string) error
	Out    io.Writer
}

// Resolve returns the normalized HTTPS URL for the selected remote: origin when
// present, otherwise the first configured remote, unless remote names one.
func Resolve(ctx context.Context, r gitx.Runner, remote string) (string, error) {
	cfg, err := gitx.LoadConfig(ctx, r)
	if err != nil {
		return "", err
	}
	selected, err := selectRemote(cfg.Remotes, remote)
	if err != nil {
		return "", err
	}
	target, err := gitx.NormalizeRemoteURL(selected.URL)
	if err != nil {
		return "", fmt.Errorf("%w: %q: %w", ErrUnsupportedURL, selected.URL, err)
	}
	return target, nil
}

// Run resolves the URL, prints it, and optionally opens it in a browser. It
// never calls os.Exit and never prints anything itself.
func Run(ctx context.Context, opts Options) error {
	if opts.Out == nil {
		return errors.New("url: Out writer is required")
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
	target, err := Resolve(ctx, r, opts.Remote)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(opts.Out, target); err != nil {
		return fmt.Errorf("write URL: %w", err)
	}
	if !opts.Open {
		return nil
	}
	opener := opts.Opener
	if opener == nil {
		opener = defaultOpener()
	}
	if err := opener(target); err != nil {
		return fmt.Errorf("open %s in browser: %w", target, err)
	}
	return nil
}

func selectRemote(remotes []gitx.Remote, name string) (gitx.Remote, error) {
	if len(remotes) == 0 {
		return gitx.Remote{}, gitx.ErrNoRemotes
	}
	if name != "" {
		for _, remote := range remotes {
			if remote.Name == name {
				return remote, nil
			}
		}
		return gitx.Remote{}, fmt.Errorf("%w: %q (available: %s)", ErrRemoteNotFound, name, remoteNames(remotes))
	}
	for _, remote := range remotes {
		if remote.Name == "origin" {
			return remote, nil
		}
	}
	return remotes[0], nil
}

func remoteNames(remotes []gitx.Remote) string {
	names := make([]string, len(remotes))
	for i, remote := range remotes {
		names[i] = remote.Name
	}
	return strings.Join(names, ", ")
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

func defaultOpener() func(string) error {
	switch runtime.GOOS {
	case "darwin":
		return commandOpener("open")
	case "windows":
		return commandOpener("rundll32", "url.dll,FileProtocolHandler")
	default:
		return commandOpener("xdg-open")
	}
}

func commandOpener(name string, args ...string) func(string) error {
	return func(target string) error {
		cmd := exec.Command(name, append(args, target)...)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("%s (%s): %w", name, runtime.GOOS, err)
		}
		return cmd.Process.Release()
	}
}
