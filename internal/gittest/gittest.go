// Package gittest provides hermetic git helpers for tests.
package gittest

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Env returns the process environment with git repo-locating variables and
// inherited author/committer identities removed, so tests behave the same when
// run from a git hook (which exports those variables).
func Env(extra ...string) []string {
	env := make([]string, 0, len(os.Environ())+2+len(extra))
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_PREFIX", "EMAIL":
			continue
		}
		if strings.HasPrefix(key, "GIT_AUTHOR_") || strings.HasPrefix(key, "GIT_COMMITTER_") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	return append(env, extra...)
}

// Command builds a git command in dir with a hermetic environment.
func Command(dir string, extraEnv []string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = Env(extraEnv...)
	return cmd
}

// Run executes git in dir and fails the test on error.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	RunEnv(t, dir, nil, args...)
}

// RunEnv executes git in dir with extra environment and fails the test on error.
func RunEnv(t *testing.T, dir string, extraEnv []string, args ...string) {
	t.Helper()
	if out, err := Command(dir, extraEnv, args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
