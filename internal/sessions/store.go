package sessions

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/utils"
)

// Run records a single provider execution within a session.
type Run struct {
	Agent          string               `json:"agent"`
	Prompt         string               `json:"prompt"`
	Status         string               `json:"status"`
	ExitCode       int                  `json:"exit_code"`
	StdoutSummary  string               `json:"stdout_summary"`
	StderrSummary  string               `json:"stderr_summary"`
	DetectedFail   providers.FailureClass `json:"detected_failure,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
}

// Session is the persisted state for one task.
type Session struct {
	ID             string    `json:"id"`
	RepoPath       string    `json:"repo_path"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	OriginalPrompt string    `json:"original_prompt"`
	ActiveAgent    string    `json:"active_agent"`
	Branch         string    `json:"branch,omitempty"`
	LatestCommit   string    `json:"latest_commit,omitempty"`
	Runs           []Run     `json:"runs"`
}

func sessionPath(id string) string {
	return filepath.Join(utils.SessionsDir(), id+".json")
}

// Save persists a session to disk.
func Save(s *Session) error {
	s.UpdatedAt = time.Now()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(sessionPath(s.ID), data, 0o644)
}

// Load reads a session by id.
func Load(id string) (*Session, error) {
	data, err := os.ReadFile(sessionPath(id))
	if err != nil {
		return nil, fmt.Errorf("session %q not found", id)
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// New creates and saves a new session.
func New(prompt, agent, repoPath, branch, commit string) (*Session, error) {
	slug := slugify(prompt)
	date := time.Now().UTC().Format("2006-01-02")
	id := date + "-" + slug
	// avoid collisions
	if _, err := os.Stat(sessionPath(id)); err == nil {
		id = id + "-" + fmt.Sprintf("%d", time.Now().Unix()%10000)
	}
	s := &Session{
		ID:             id,
		RepoPath:       repoPath,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		OriginalPrompt: prompt,
		ActiveAgent:    agent,
		Branch:         branch,
		LatestCommit:   commit,
		Runs:           []Run{},
	}
	return s, Save(s)
}

// AddRun appends a run result to the session and saves.
func AddRun(s *Session, r *providers.RunResult) error {
	s.Runs = append(s.Runs, Run{
		Agent:         r.Agent,
		Prompt:        r.Prompt,
		Status:        r.Status,
		ExitCode:      r.ExitCode,
		StdoutSummary: r.StdoutSummary,
		StderrSummary: r.StderrSummary,
		DetectedFail:  r.DetectedFail,
		CreatedAt:     r.StartedAt,
	})
	return Save(s)
}

// LatestForRepo returns the most recent session for a given repo path.
func LatestForRepo(repoPath string) (*Session, error) {
	all, err := listAll()
	if err != nil {
		return nil, err
	}
	var best *Session
	for _, s := range all {
		if s.RepoPath == repoPath {
			if best == nil || s.UpdatedAt.After(best.UpdatedAt) {
				best = s
			}
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no session found for repo %q", repoPath)
	}
	return best, nil
}

// List returns all sessions sorted by UpdatedAt descending.
func List() ([]*Session, error) {
	all, err := listAll()
	if err != nil {
		return nil, err
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].UpdatedAt.After(all[j].UpdatedAt)
	})
	return all, nil
}

func listAll() ([]*Session, error) {
	entries, err := os.ReadDir(utils.SessionsDir())
	if err != nil {
		return nil, err
	}
	var out []*Session
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		s, err := Load(id)
		if err == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('-')
		}
	}
	slug := b.String()
	// trim dashes, cap length
	slug = strings.Trim(slug, "-")
	if len(slug) > 40 {
		slug = slug[:40]
	}
	if slug == "" {
		slug = "task"
	}
	return slug
}
