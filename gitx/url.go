package gitx

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	azureHTTPSRe     = regexp.MustCompile(`^https://([^@/]+)@dev\.azure\.com/([^/]+)/([^/]+)/_git/([^/]+)$`)
	azureSSHRe       = regexp.MustCompile(`^[^@]+@ssh\.dev\.azure\.com:v[0-9]+/([^/]+)/([^/]+)/(.+)$`)
	azureSSHSchemeRe = regexp.MustCompile(`^ssh://(?:[^@/]+@)?ssh\.dev\.azure\.com/v[0-9]+/([^/]+)/([^/]+)/(.+)$`)
	scpLikeRe        = regexp.MustCompile(`^(?:[^@/\s]+@)?([^:/\s]+):(.+)$`)
)

// NormalizeRemoteURL converts a git remote URL into the HTTPS URL of the
// repository page. It accepts https, ssh://, scp-like git@host:owner/repo and
// Azure DevOps URL variants.
func NormalizeRemoteURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty remote URL")
	}

	if m := azureHTTPSRe.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s", m[2], m[3], m[4]), nil
	}
	if m := azureSSHRe.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s", m[1], m[2], m[3]), nil
	}
	if m := azureSSHSchemeRe.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s", m[1], m[2], m[3]), nil
	}
	if !strings.Contains(raw, "://") {
		if m := scpLikeRe.FindStringSubmatch(raw); m != nil {
			return trimGitSuffix("https://" + m[1] + "/" + strings.TrimPrefix(m[2], "/")), nil
		}
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse remote URL %q: %w", raw, err)
	}
	switch parsed.Scheme {
	case "https", "http":
		parsed.User = nil
		return trimGitSuffix(parsed.String()), nil
	case "ssh":
		return trimGitSuffix("https://" + parsed.Hostname() + parsed.Path), nil
	default:
		return "", fmt.Errorf("unsupported remote URL scheme %q", parsed.Scheme)
	}
}

func trimGitSuffix(u string) string {
	return strings.TrimSuffix(u, ".git")
}
