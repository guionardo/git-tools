package purge

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/guionardo/git-tools/gitx"
)

type fakeRunner struct {
	heads         []string
	ancestors     map[string]bool
	current       string
	symbolic      string
	defaultBranch string
	worktrees     []string
	version       string
	bare          bool
	inside        bool
	merging       bool
	resolve       map[string]string
	headErr       bool
	refs          map[string]bool
	deleted       []string
	deleteResults map[string]gitx.DeleteResult
}

func (f *fakeRunner) ListHeads(context.Context) ([]string, error) { return f.heads, nil }

func (f *fakeRunner) IsAncestor(_ context.Context, branchRef, _ string) (bool, error) {
	return f.ancestors[branchRef], nil
}

func (f *fakeRunner) CurrentBranch(context.Context) (string, error) { return f.current, nil }

func (f *fakeRunner) SymbolicHead(context.Context) (string, error) { return f.symbolic, nil }

func (f *fakeRunner) DefaultBranch(context.Context) (string, error) { return f.defaultBranch, nil }

func (f *fakeRunner) WorktreeBranches(context.Context) ([]string, error) { return f.worktrees, nil }

func (f *fakeRunner) GitVersion(context.Context) (string, error) { return f.version, nil }

func (f *fakeRunner) DeleteBranch(_ context.Context, branchShort string) gitx.DeleteResult {
	if result, ok := f.deleteResults[branchShort]; ok {
		return result
	}
	f.deleted = append(f.deleted, branchShort)
	return gitx.DeleteResult{OK: true}
}

func (f *fakeRunner) InsideWorkTree(context.Context) (bool, error) { return f.inside, nil }

func (f *fakeRunner) IsBare(context.Context) (bool, error) { return f.bare, nil }

func (f *fakeRunner) IsMergeInProgress(context.Context) (bool, error) { return f.merging, nil }

func (f *fakeRunner) ResolveRef(_ context.Context, ref string) (string, error) {
	if ref == "HEAD" && f.headErr {
		return "", errors.New("unborn HEAD")
	}
	if full, ok := f.resolve[ref]; ok {
		return full, nil
	}
	return "", errors.New("cannot resolve " + ref)
}

func (f *fakeRunner) RefExists(_ context.Context, ref string) (bool, error) {
	return f.refs[ref], nil
}

func (f *fakeRunner) Root(context.Context) (string, error) { return "/repo", nil }

func (f *fakeRunner) GitPath(context.Context, string) (string, error) {
	return "/repo/.git/config", nil
}

func (f *fakeRunner) Log(context.Context, gitx.StatsFilter) ([]byte, error) { return nil, nil }

func validFake() *fakeRunner {
	return &fakeRunner{
		inside:        true,
		current:       "main",
		heads:         []string{"refs/heads/main"},
		refs:          map[string]bool{"refs/heads/main": true},
		resolve:       map[string]string{"main": "refs/heads/main", "HEAD": "refs/heads/main"},
		defaultBranch: "",
	}
}

func TestResolveTarget(t *testing.T) {
	ctx := context.Background()

	r := validFake()
	r.resolve["v1"] = "refs/heads/v1"
	got, err := resolveTarget(ctx, r, "v1")
	require.NoError(t, err)
	require.Equal(t, "refs/heads/v1", got)

	_, err = resolveTarget(ctx, validFake(), "nope")
	require.ErrorIs(t, err, ErrInvalidTarget)

	r = validFake()
	r.defaultBranch = "develop"
	r.refs["refs/remotes/origin/develop"] = true
	got, err = resolveTarget(ctx, r, "")
	require.NoError(t, err)
	require.Equal(t, "refs/remotes/origin/develop", got)

	r = validFake()
	r.refs["refs/heads/master"] = true
	got, err = resolveTarget(ctx, r, "")
	require.NoError(t, err)
	require.Equal(t, "refs/heads/main", got) // main is checked before master

	r = validFake()
	r.refs = map[string]bool{}
	_, err = resolveTarget(ctx, r, "")
	require.ErrorIs(t, err, ErrNoDefaultTarget)
}

func TestBuildPlanPreflight(t *testing.T) {
	ctx := context.Background()

	r := validFake()
	r.bare = true
	_, err := BuildPlan(ctx, r, Options{})
	require.ErrorIs(t, err, ErrBareRepository)

	r = validFake()
	r.inside = false
	_, err = BuildPlan(ctx, r, Options{})
	require.ErrorIs(t, err, ErrNotRepository)

	r = validFake()
	r.merging = true
	_, err = BuildPlan(ctx, r, Options{})
	require.ErrorIs(t, err, ErrOperationInProgress)

	r = validFake()
	r.current = ""
	_, err = BuildPlan(ctx, r, Options{})
	require.ErrorIs(t, err, ErrTargetRequired)

	r = validFake()
	r.current = ""
	r.headErr = true
	_, err = BuildPlan(ctx, r, Options{})
	require.ErrorIs(t, err, ErrTargetRequired)
}

func TestBuildPlanClassifiesBranches(t *testing.T) {
	r := validFake()
	r.heads = []string{
		"refs/heads/dev",
		"refs/heads/feature/a",
		"refs/heads/feature/b",
		"refs/heads/hotfix",
		"refs/heads/release/1",
		"refs/heads/unmerged",
		"refs/heads/main",
	}
	r.ancestors = map[string]bool{
		"refs/heads/dev":       true,
		"refs/heads/feature/a": true,
		"refs/heads/feature/b": true,
		"refs/heads/hotfix":    true,
		"refs/heads/release/1": true,
		"refs/heads/unmerged":  false,
		"refs/heads/main":      true,
	}
	r.current = "feature/a"
	r.worktrees = []string{"hotfix"}
	r.refs["refs/heads/main"] = true

	plan, err := BuildPlan(context.Background(), r, Options{Protect: []string{"release/*"}})
	require.NoError(t, err)
	require.Equal(t, "refs/heads/main", plan.Target)
	require.Equal(t, []Branch{{FullRef: "refs/heads/feature/b", Short: "feature/b"}}, plan.ToDelete)
	require.Equal(t, []string{"dev", "develop", "feature/a", "hotfix", "main", "master", "release/*"}, plan.Protected)

	reasons := map[string]string{}
	for _, skipped := range plan.Skipped {
		reasons[skipped.Branch.Short] = skipped.Reason
	}
	require.Equal(t, ReasonCurrent, reasons["feature/a"])
	require.Equal(t, ReasonWorktree, reasons["hotfix"])
	require.Equal(t, ReasonProtected, reasons["dev"])
	require.Equal(t, ReasonProtected, reasons["release/1"])
	require.NotContains(t, reasons, "unmerged")
}

func TestBuildPlanRejectsInvalidPattern(t *testing.T) {
	_, err := BuildPlan(context.Background(), validFake(), Options{Protect: []string{"["}})
	require.ErrorIs(t, err, ErrInvalidPattern)
}

func TestExecuteReportsPartialFailure(t *testing.T) {
	r := validFake()
	r.deleteResults = map[string]gitx.DeleteResult{
		"bad": {OK: false, Err: gitx.ErrLocked, Exit: 1},
	}
	plan := Plan{ToDelete: []Branch{
		{FullRef: "refs/heads/good", Short: "good"},
		{FullRef: "refs/heads/bad", Short: "bad"},
	}}

	report := Execute(context.Background(), r, plan)
	require.Equal(t, []Branch{{FullRef: "refs/heads/good", Short: "good"}}, report.Deleted)
	require.Len(t, report.Failed, 1)
	require.ErrorIs(t, report.Failed[0].Err, gitx.ErrLocked)
}

func TestFailureJSON(t *testing.T) {
	data, err := json.Marshal(Failure{Branch: Branch{FullRef: "refs/heads/x", Short: "x"}, Err: gitx.ErrLocked})
	require.NoError(t, err)
	require.Contains(t, string(data), `"error":"branch lock contention"`)
	require.Contains(t, string(data), `"short":"x"`)
}
