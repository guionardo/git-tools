package gitx

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MinimumGitVersion is the oldest git release git-tools supports. It is the
// first version with `rev-parse --path-format=absolute`.
const MinimumGitVersion = "2.31"

// ErrGitTooOld reports a git binary older than MinimumGitVersion.
var ErrGitTooOld = errors.New("git version too old")

var (
	gitVersionRe = regexp.MustCompile(`git version (\d+)\.(\d+)(?:\.(\d+))?`)
	minimumGit   = gitVersion{major: 2, minor: 31}
)

type gitVersion struct {
	major int
	minor int
	patch int
}

func (v gitVersion) atLeast(other gitVersion) bool {
	if v.major != other.major {
		return v.major > other.major
	}
	if v.minor != other.minor {
		return v.minor > other.minor
	}
	return v.patch >= other.patch
}

func (v gitVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

func parseGitVersion(output string) (gitVersion, bool) {
	match := gitVersionRe.FindStringSubmatch(output)
	if match == nil {
		return gitVersion{}, false
	}
	major, err := strconv.Atoi(match[1])
	if err != nil {
		return gitVersion{}, false
	}
	minor, err := strconv.Atoi(match[2])
	if err != nil {
		return gitVersion{}, false
	}
	patch := 0
	if match[3] != "" {
		if patch, err = strconv.Atoi(match[3]); err != nil {
			return gitVersion{}, false
		}
	}
	return gitVersion{major: major, minor: minor, patch: patch}, true
}

func (r *execRunner) checkGitVersion() error {
	output, stderr, err := r.runGit(context.Background(), "version")
	if err != nil {
		return fmt.Errorf("git version: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	version, ok := parseGitVersion(string(output))
	if !ok {
		return fmt.Errorf("cannot parse git version from %q", strings.TrimSpace(string(output)))
	}
	if !version.atLeast(minimumGit) {
		return fmt.Errorf("%w: found %s, require >= %s (upgrade git)", ErrGitTooOld, version, MinimumGitVersion)
	}
	return nil
}
