// Package purge deletes local branches already merged into a target branch.
package purge

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/guionardo/git-tools/gitx"
	"github.com/guionardo/git-tools/internal/pathutil"
)

// Skip reasons reported in Plan.Skipped.
const (
	ReasonCurrent   = "current-branch"
	ReasonWorktree  = "checked-out-in-worktree"
	ReasonProtected = "protected"
)

var (
	ErrNotRepository       = errors.New("not a git repository")
	ErrBareRepository      = errors.New("bare repository is not supported")
	ErrOperationInProgress = errors.New("merge/rebase/cherry-pick/revert/bisect/sequencer in progress")
	ErrTargetRequired      = errors.New("detached or unborn HEAD requires --target")
	ErrNoDefaultTarget     = errors.New("no default target resolved; pass --target <ref>")
	ErrInvalidTarget       = errors.New("invalid --target ref")
	ErrInvalidPattern      = errors.New("invalid protected pattern")
	ErrAborted             = errors.New("aborted by user")
	ErrNonInteractive      = errors.New("confirmation required: pass --yes when stdin is not a terminal")
	ErrJSONRequiresYes     = errors.New("--json requires --yes unless --dry-run")
	errOutRequired         = errors.New("purge: Out writer is required")
)

// Branch is a local branch by full ref and short name.
type Branch struct {
	FullRef string `json:"fullRef"`
	Short   string `json:"short"`
}

// Skipped is a merged branch that protection rules kept.
type Skipped struct {
	Branch Branch `json:"branch"`
	Reason string `json:"reason"`
}

// Failure is a branch deletion that git refused.
type Failure struct {
	Branch Branch
	Err    error
}

// MarshalJSON renders the branch and the error message for --json output.
func (f Failure) MarshalJSON() ([]byte, error) {
	type failure struct {
		Branch Branch `json:"branch"`
		Error  string `json:"error"`
	}
	message := ""
	if f.Err != nil {
		message = f.Err.Error()
	}
	return json.Marshal(failure{Branch: f.Branch, Error: message})
}

// Plan is the immutable outcome of BuildPlan.
type Plan struct {
	Target    string    `json:"target"`
	ToDelete  []Branch  `json:"toDelete"`
	Skipped   []Skipped `json:"skipped"`
	Protected []string  `json:"protected"`
}

// Report is the outcome of Execute.
type Report struct {
	Plan    Plan      `json:"plan"`
	Deleted []Branch  `json:"deleted"`
	Failed  []Failure `json:"failed"`
}

// Options configures Run.
type Options struct {
	Dir     string
	Target  string
	Protect []string
	DryRun  bool
	Yes     bool
	Verbose bool
	JSON    bool
	Runner  gitx.Runner
	Out     io.Writer
	In      io.Reader
	Log     io.Writer
	IsTTY   func() bool
	Confirm func(Plan) (bool, error)
}

// BuildPlan runs preflight, resolves the target and classifies merged branches.
func BuildPlan(ctx context.Context, r gitx.Runner, opts Options) (Plan, error) {
	if err := validatePatterns(opts.Protect); err != nil {
		return Plan{}, err
	}
	if err := preflight(ctx, r); err != nil {
		return Plan{}, err
	}

	current, err := r.CurrentBranch(ctx)
	if err != nil {
		return Plan{}, fmt.Errorf("resolve current branch: %s", err.Error())
	}
	_, headErr := r.ResolveRef(ctx, "HEAD")
	unborn := headErr != nil
	if (current == "" || unborn) && opts.Target == "" {
		return Plan{}, ErrTargetRequired
	}

	target, err := resolveTarget(ctx, r, opts.Target)
	if err != nil {
		return Plan{}, err
	}
	worktrees, err := r.WorktreeBranches(ctx)
	if err != nil {
		return Plan{}, fmt.Errorf("resolve worktree branches: %s", err.Error())
	}

	protected := buildProtectedSet(current, target, worktrees, opts.Protect)
	heads, err := r.ListHeads(ctx)
	if err != nil {
		return Plan{}, fmt.Errorf("list branches: %s", err.Error())
	}

	var merged []Branch
	for _, ref := range heads {
		isMerged, ancestorErr := r.IsAncestor(ctx, ref, target)
		if ancestorErr != nil {
			return Plan{}, fmt.Errorf("check merged %s: %s", ref, ancestorErr.Error())
		}
		if isMerged {
			merged = append(merged, Branch{FullRef: ref, Short: shortName(ref)})
		}
	}

	plan := Plan{Target: target, ToDelete: []Branch{}, Skipped: []Skipped{}, Protected: sortedKeys(protected)}
	worktreeSet := make(map[string]bool, len(worktrees))
	for _, name := range worktrees {
		worktreeSet[normalize(name)] = true
	}
	for _, branch := range merged {
		short := normalize(branch.Short)
		switch {
		case current != "" && short == normalize(current):
			plan.Skipped = append(plan.Skipped, Skipped{Branch: branch, Reason: ReasonCurrent})
		case worktreeSet[short]:
			plan.Skipped = append(plan.Skipped, Skipped{Branch: branch, Reason: ReasonWorktree})
		case matchesProtected(protected, short):
			plan.Skipped = append(plan.Skipped, Skipped{Branch: branch, Reason: ReasonProtected})
		default:
			plan.ToDelete = append(plan.ToDelete, branch)
		}
	}
	return plan, nil
}

// Execute deletes the plan's branches in order with git branch -d.
func Execute(ctx context.Context, r gitx.Runner, plan Plan) Report {
	report := Report{Plan: plan, Deleted: []Branch{}, Failed: []Failure{}}
	for _, branch := range plan.ToDelete {
		result := r.DeleteBranch(ctx, branch.Short)
		if result.OK {
			report.Deleted = append(report.Deleted, branch)
			continue
		}
		report.Failed = append(report.Failed, Failure{Branch: branch, Err: result.Err})
	}
	return report
}

// Run builds the plan, prints it, confirms and executes. A non-empty Failed set
// means partial failure; the caller maps it to exit code 2.
func Run(ctx context.Context, opts Options) (Report, error) {
	if opts.Out == nil {
		return Report{}, errOutRequired
	}
	if opts.In == nil {
		opts.In = os.Stdin
	}
	r := opts.Runner
	if r == nil {
		dir := opts.Dir
		if dir == "" {
			dir = "."
		}
		expanded, err := pathutil.ExpandHome(dir)
		if err != nil {
			return Report{}, err
		}
		newRunner, err := gitx.NewRunner(expanded, runnerOption(opts)...)
		if err != nil {
			return Report{}, err
		}
		r = newRunner
	}

	plan, err := BuildPlan(ctx, r, opts)
	if err != nil {
		return Report{}, err
	}
	if opts.DryRun {
		if opts.JSON {
			return Report{Plan: plan}, writeJSON(opts.Out, plan)
		}
		return Report{Plan: plan}, writePlan(opts.Out, plan, true)
	}
	if len(plan.ToDelete) == 0 {
		report := Report{Plan: plan, Deleted: []Branch{}, Failed: []Failure{}}
		if opts.JSON {
			return report, writeJSON(opts.Out, report)
		}
		if err := writePlan(opts.Out, plan, false); err != nil {
			return report, err
		}
		return report, writeString(opts.Out, "Nothing to delete.\n")
	}
	if !opts.Yes {
		if opts.JSON {
			return Report{Plan: plan}, ErrJSONRequiresYes
		}
		if err := writePlan(opts.Out, plan, false); err != nil {
			return Report{Plan: plan}, err
		}
		confirmed, confirmErr := opts.confirm(plan)
		if confirmErr != nil {
			return Report{Plan: plan}, confirmErr
		}
		if !confirmed {
			return Report{Plan: plan}, ErrAborted
		}
	} else if !opts.JSON {
		if err := writePlan(opts.Out, plan, false); err != nil {
			return Report{Plan: plan}, err
		}
	}

	report := Execute(ctx, r, plan)
	if opts.JSON {
		return report, writeJSON(opts.Out, report)
	}
	if err := writeReport(opts.Out, report); err != nil {
		return report, err
	}
	return report, nil
}

func preflight(ctx context.Context, r gitx.Runner) error {
	bare, err := r.IsBare(ctx)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrNotRepository, err.Error())
	}
	if bare {
		return ErrBareRepository
	}
	inside, err := r.InsideWorkTree(ctx)
	if err != nil || !inside {
		return ErrNotRepository
	}
	merging, err := r.IsMergeInProgress(ctx)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrOperationInProgress, err.Error())
	}
	if merging {
		return ErrOperationInProgress
	}
	return nil
}

func resolveTarget(ctx context.Context, r gitx.Runner, explicit string) (string, error) {
	if explicit != "" {
		ref, err := r.ResolveRef(ctx, explicit)
		if err != nil {
			return "", fmt.Errorf("%w: %s", ErrInvalidTarget, err.Error())
		}
		return ref, nil
	}
	if branch, _ := r.DefaultBranch(ctx); branch != "" {
		full := "refs/remotes/origin/" + branch
		if exists, _ := r.RefExists(ctx, full); exists {
			return full, nil
		}
	}
	for _, candidate := range []string{"main", "master", "dev"} {
		full := "refs/heads/" + candidate
		if exists, _ := r.RefExists(ctx, full); exists {
			return full, nil
		}
	}
	return "", ErrNoDefaultTarget
}

func buildProtectedSet(current, target string, worktrees, extra []string) map[string]bool {
	protected := make(map[string]bool)
	add := func(value string) {
		if value = normalize(value); value != "" {
			protected[value] = true
		}
	}
	for _, name := range []string{"main", "master", "dev", "develop"} {
		add(name)
	}
	add(current)
	add(shortName(target))
	for _, name := range worktrees {
		add(name)
	}
	for _, entry := range extra {
		for part := range strings.SplitSeq(entry, ",") {
			add(part)
		}
	}
	return protected
}

func validatePatterns(extra []string) error {
	for _, entry := range extra {
		for part := range strings.SplitSeq(entry, ",") {
			pattern := normalize(part)
			if pattern == "" {
				continue
			}
			if _, err := path.Match(pattern, ""); err != nil {
				return fmt.Errorf("%w: %q", ErrInvalidPattern, strings.TrimSpace(part))
			}
		}
	}
	return nil
}

func matchesProtected(protected map[string]bool, short string) bool {
	for pattern := range protected {
		if pattern == short {
			return true
		}
		if matched, _ := path.Match(pattern, short); matched {
			return true
		}
	}
	return false
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func normalize(ref string) string {
	return strings.ToLower(shortName(ref))
}

func shortName(ref string) string {
	ref = strings.TrimSpace(ref)
	ref = strings.TrimPrefix(ref, "refs/heads/")
	ref = strings.TrimPrefix(ref, "refs/remotes/origin/")
	return ref
}

func writePlan(w io.Writer, plan Plan, dryRun bool) error {
	var b strings.Builder
	if dryRun {
		b.WriteString("Dry run — no changes will be made.\n")
	}
	fmt.Fprintf(&b, "Target: %s\n", plan.Target)
	fmt.Fprintf(&b, "Protected (%d): %s\n", len(plan.Protected), strings.Join(plan.Protected, ", "))
	fmt.Fprintf(&b, "To delete (%d):\n", len(plan.ToDelete))
	for _, branch := range plan.ToDelete {
		fmt.Fprintf(&b, "  %s  (git branch -d -- %s)\n", branch.Short, branch.Short)
	}
	fmt.Fprintf(&b, "Skipped (%d):\n", len(plan.Skipped))
	for _, skipped := range plan.Skipped {
		fmt.Fprintf(&b, "  %s  (%s)\n", skipped.Branch.Short, skipped.Reason)
	}
	if dryRun {
		b.WriteString("Operations previewed above; no repository mutation performed.\n")
	}
	return writeString(w, b.String())
}

func writeReport(w io.Writer, report Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Deleted: %d\n", len(report.Deleted))
	for _, branch := range report.Deleted {
		fmt.Fprintf(&b, "  - %s\n", branch.Short)
	}
	if len(report.Failed) > 0 {
		fmt.Fprintf(&b, "Failed: %d\n", len(report.Failed))
		for _, failure := range report.Failed {
			fmt.Fprintf(&b, "  - %s: %v\n", failure.Branch.Short, failure.Err)
		}
	}
	return writeString(w, b.String())
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func writeString(w io.Writer, s string) error {
	if _, err := io.WriteString(w, s); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func runnerOption(opts Options) []gitx.Option {
	if !opts.Verbose {
		return nil
	}
	log := opts.Log
	if log == nil {
		log = os.Stderr
	}
	return []gitx.Option{gitx.WithVerbose(log)}
}

func (o Options) confirm(plan Plan) (bool, error) {
	if o.Confirm != nil {
		return o.Confirm(plan)
	}
	if !o.isTTY() {
		return false, ErrNonInteractive
	}
	if _, err := fmt.Fprintf(o.Out, "Delete %d branches? [y/N] ", len(plan.ToDelete)); err != nil {
		return false, fmt.Errorf("write confirmation: %w", err)
	}
	line, err := bufio.NewReader(o.In).ReadString('\n')
	if err != nil && line == "" {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

func (o Options) isTTY() bool {
	if o.IsTTY != nil {
		return o.IsTTY()
	}
	file, ok := o.In.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
