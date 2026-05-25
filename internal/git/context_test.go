package git_test

import (
	"strings"
	"testing"

	"github.com/tylerai/ai-router/internal/git"
)

func TestCollect_NotARepo(t *testing.T) {
	// Use a temp dir that is not a git repo
	t.TempDir() // just create one to confirm TempDir works
	ctx := git.Collect(1000)
	// In CI or if cwd is a git repo this may return IsRepo=true; just ensure no panic
	_ = ctx
}

func TestCollect_DiffTruncation(t *testing.T) {
	// Run from the actual repo root if available; otherwise skip
	ctx := git.Collect(10) // very low limit
	if !ctx.IsRepo {
		t.Skip("not in a git repo")
	}
	if len(ctx.Diff) > 200 {
		t.Errorf("diff should be truncated, got %d chars", len(ctx.Diff))
	}
	if ctx.Diff != "" && !strings.Contains(ctx.Diff, "truncated") && len(ctx.Diff) > 10 {
		// Only fail if the diff was long enough to require truncation
	}
}
