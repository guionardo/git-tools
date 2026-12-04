package gitx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRemoteURL(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"github ssh", "git@github.com:guionardo/gs-dev.git", "https://github.com/guionardo/gs-dev"},
		{"github https", "https://github.com/guionardo/gs-dev.git", "https://github.com/guionardo/gs-dev"},
		{"ssh scheme with port", "ssh://domain.com.br:22/Company/Project/_git/sample-project", "https://domain.com.br/Company/Project/_git/sample-project"},
		{"ssh scheme with user", "ssh://git@github.com/guionardo/repo.git", "https://github.com/guionardo/repo"},
		{"gitlab ssh", "git@gitlab.com:wee-ops/wee-api.git", "https://gitlab.com/wee-ops/wee-api"},
		{"ssh without suffix", "git@github.com:guionardo/repo", "https://github.com/guionardo/repo"},
		{"azure ssh", "git@ssh.dev.azure.com:v3/CUSTOMER-SA/CUSTOMER-NS/ms-credit-api", "https://dev.azure.com/CUSTOMER-SA/CUSTOMER-NS/_git/ms-credit-api"},
		{"azure https with user", "https://CUSTOMER-SA@dev.azure.com/CUSTOMER-SA/CUSTOMER-NS/_git/metric-api", "https://dev.azure.com/CUSTOMER-SA/CUSTOMER-NS/_git/metric-api"},
		{"azure ssh scheme", "ssh://git@ssh.dev.azure.com/v3/CUSTOMER-SA/CUSTOMER-NS/ms-credit-api", "https://dev.azure.com/CUSTOMER-SA/CUSTOMER-NS/_git/ms-credit-api"},
		{"http remote", "http://example.com/team/repo.git", "http://example.com/team/repo"},
		{"scp without user", "github.com:guionardo/git-tools.git", "https://github.com/guionardo/git-tools"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeRemoteURL(tt.raw)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestNormalizeRemoteURLRejectsUnsupported(t *testing.T) {
	for _, raw := range []string{"", "ftp://example.com/repo.git", "not a url"} {
		_, err := NormalizeRemoteURL(raw)
		require.Error(t, err, "raw = %q", raw)
	}
}
