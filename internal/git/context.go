package git

import (
	"os/exec"
	"strings"

	"github.com/tylerai/ai-router/internal/utils"
)

// Context holds git metadata for the current repo.
type Context struct {
	IsRepo       bool
	RepoRoot     string
	Branch       string
	LatestCommit string
	Status       string
	ChangedFiles []string
	Diff         string
}

func run(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out)), err
}

// Collect gathers git context for the current directory.
func Collect(maxDiffChars int) *Context {
	root, err := run("rev-parse", "--show-toplevel")
	if err != nil {
		return &Context{IsRepo: false}
	}

	branch, _ := run("rev-parse", "--abbrev-ref", "HEAD")
	commit, _ := run("rev-parse", "--short", "HEAD")
	status, _ := run("status", "--porcelain")

	var changed []string
	for _, line := range strings.Split(status, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			changed = append(changed, parts[len(parts)-1])
		}
	}

	diffRaw, _ := run("diff", "HEAD")
	diff := utils.Truncate(diffRaw, maxDiffChars, "git diff")

	return &Context{
		IsRepo:       true,
		RepoRoot:     root,
		Branch:       branch,
		LatestCommit: commit,
		Status:       status,
		ChangedFiles: changed,
		Diff:         diff,
	}
}
