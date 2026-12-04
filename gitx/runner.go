package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// DeleteResult carries the outcome of a single branch deletion.
type DeleteResult struct {
	OK     bool
	Err    error
	Stdout []byte
	Stderr []byte
	Exit   int
}

// Runner is the only seam through which git-tools executes the git binary.
type Runner interface {
	ListHeads(ctx context.Context) ([]string, error)
	IsAncestor(ctx context.Context, branchRef, targetRef string) (bool, error)
	CurrentBranch(ctx context.Context) (string, error)
	SymbolicHead(ctx context.Context) (string, error)
	DefaultBranch(ctx context.Context) (string, error)
	WorktreeBranches(ctx context.Context) ([]string, error)
	GitVersion(ctx context.Context) (string, error)
	DeleteBranch(ctx context.Context, branchShort string) DeleteResult
	InsideWorkTree(ctx context.Context) (bool, error)
	IsBare(ctx context.Context) (bool, error)
	IsMergeInProgress(ctx context.Context) (bool, error)
	ResolveRef(ctx context.Context, ref string) (string, error)
	RefExists(ctx context.Context, ref string) (bool, error)
	Root(ctx context.Context) (string, error)
	GitPath(ctx context.Context, name string) (string, error)
	Log(ctx context.Context, filter StatsFilter) ([]byte, error)
}

// Option configures the exec-based Runner.
type Option func(*execRunner)

// WithVerbose echoes every git invocation and its exit status to w.
func WithVerbose(w io.Writer) Option {
	return func(r *execRunner) {
		r.logw = w
	}
}

type execRunner struct {
	dir  string
	git  string
	env  []string
	logw io.Writer
}

// NewRunner resolves git on PATH once and returns an actionable error when it
// is missing. All commands run with dir as their working directory.
func NewRunner(dir string, options ...Option) (Runner, error) {
	gitBin, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("git not found on PATH: %w", err)
	}
	r := &execRunner{
		dir:  dir,
		git:  gitBin,
		env:  deterministicEnv(),
		logw: io.Discard,
	}
	for _, option := range options {
		option(r)
	}
	if err := r.checkGitVersion(); err != nil {
		return nil, err
	}
	return r, nil
}

// deterministicEnv removes locale settings that would change parsed output and
// disables optional locks during read commands.
func deterministicEnv() []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "LC_ALL", "LANG", "GIT_OPTIONAL_LOCKS":
			continue
		default:
			env = append(env, entry)
		}
	}
	return append(env, "LC_ALL=C", "LANG=C", "GIT_OPTIONAL_LOCKS=0")
}

// runGit executes git with an argv slice and captures stdout/stderr.
func (r *execRunner) runGit(ctx context.Context, args ...string) (stdout []byte, stderr []byte, err error) {
	cmd := exec.CommandContext(ctx, r.git, args...)
	cmd.Dir = r.dir
	cmd.Env = r.env
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	_, _ = fmt.Fprintf(r.logw, "%s (exit %d)\n", formatCommand(args), commandExitCode(err))
	return outBuf.Bytes(), errBuf.Bytes(), err
}

func formatCommand(args []string) string {
	var command strings.Builder
	command.WriteString("git")
	for _, arg := range args {
		command.WriteByte(' ')
		if arg == "" || strings.ContainsAny(arg, " \t\r\n\"") {
			command.WriteString(strconv.Quote(arg))
		} else {
			command.WriteString(arg)
		}
	}
	return command.String()
}

func commandExitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	return -1
}
