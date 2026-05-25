package sessions_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/sessions"
)

func setupSessionsDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	_ = os.MkdirAll(filepath.Join(dir, ".ai-router", "sessions"), 0o755)
}

func TestNewAndLoad(t *testing.T) {
	setupSessionsDir(t)

	s, err := sessions.New("add auth middleware", "claude", "/tmp/myrepo", "main", "abc123")
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if s.ID == "" {
		t.Error("ID should not be empty")
	}
	if s.ActiveAgent != "claude" {
		t.Errorf("ActiveAgent = %q, want %q", s.ActiveAgent, "claude")
	}

	loaded, err := sessions.Load(s.ID)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if loaded.OriginalPrompt != s.OriginalPrompt {
		t.Errorf("OriginalPrompt mismatch: got %q want %q", loaded.OriginalPrompt, s.OriginalPrompt)
	}
}

func TestAddRun(t *testing.T) {
	setupSessionsDir(t)

	s, _ := sessions.New("test task", "claude", "/tmp/repo", "main", "")

	result := &providers.RunResult{
		Agent:         "claude",
		Prompt:        "test task",
		ExitCode:      1,
		Status:        "limit_hit",
		DetectedFail:  providers.FailureUsageLimit,
		StdoutSummary: "partial output",
		StderrSummary: "usage limit reached",
		StartedAt:     time.Now(),
	}

	if err := sessions.AddRun(s, result); err != nil {
		t.Fatalf("AddRun() error: %v", err)
	}

	loaded, _ := sessions.Load(s.ID)
	if len(loaded.Runs) != 1 {
		t.Errorf("expected 1 run, got %d", len(loaded.Runs))
	}
	if loaded.Runs[0].DetectedFail != providers.FailureUsageLimit {
		t.Errorf("DetectedFail = %q, want %q", loaded.Runs[0].DetectedFail, providers.FailureUsageLimit)
	}
}

func TestLatestForRepo(t *testing.T) {
	setupSessionsDir(t)

	s1, _ := sessions.New("task one", "claude", "/tmp/myrepo", "main", "")
	time.Sleep(10 * time.Millisecond)
	s2, _ := sessions.New("task two", "codex", "/tmp/myrepo", "main", "")

	latest, err := sessions.LatestForRepo("/tmp/myrepo")
	if err != nil {
		t.Fatalf("LatestForRepo() error: %v", err)
	}
	if latest.ID != s2.ID {
		t.Errorf("latest = %q, want %q (s1=%q s2=%q)", latest.ID, s2.ID, s1.ID, s2.ID)
	}
}

func TestList(t *testing.T) {
	setupSessionsDir(t)

	sessions.New("first", "claude", "/tmp/r1", "main", "")
	sessions.New("second", "codex", "/tmp/r2", "main", "")

	all, err := sessions.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(all) < 2 {
		t.Errorf("expected >= 2 sessions, got %d", len(all))
	}
}
