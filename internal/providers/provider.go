package providers

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/tylerai/ai-router/internal/config"
)

// FailureClass classifies a run's failure.
type FailureClass string

const (
	FailureNone          FailureClass = ""
	FailureRateLimit     FailureClass = "rate_limit"
	FailureUsageLimit    FailureClass = "usage_limit"
	FailureQuotaExceeded FailureClass = "quota_exceeded"
	FailureTooMany       FailureClass = "too_many_requests"
	FailureAuthExpired   FailureClass = "auth_expired"
	FailureCmdNotFound   FailureClass = "command_not_found"
	FailureTimeout       FailureClass = "timeout"
	FailureNonzeroExit   FailureClass = "nonzero_exit"
	FailureUnknown       FailureClass = "unknown_failure"
)

// RunResult is the normalized output from running a provider.
type RunResult struct {
	Agent         string
	Prompt        string
	ExitCode      int
	Stdout        string
	Stderr        string
	StdoutSummary string
	StderrSummary string
	DetectedFail  FailureClass
	Status        string // "success" | "failure" | "limit_hit"
	StartedAt     time.Time
	FinishedAt    time.Time
}

// Provider is the adapter interface every agent must satisfy.
type Provider interface {
	ID() string
	Name() string
	BuildCmd(prompt string) *exec.Cmd
	BuildCmdContext(ctx context.Context, prompt string) *exec.Cmd
	IsAvailable() bool
}

// Adapter is the standard provider built from config.
type Adapter struct {
	id  string
	cfg config.AgentConfig
}

// NewAdapter creates an Adapter from config.
func NewAdapter(id string, cfg config.AgentConfig) *Adapter {
	return &Adapter{id: id, cfg: cfg}
}

func (a *Adapter) ID() string   { return a.id }
func (a *Adapter) Name() string { return strings.Title(a.id) } //nolint:staticcheck

// BuildCmd constructs the exec.Cmd for the provider using the prompt template.
func (a *Adapter) BuildCmd(prompt string) *exec.Cmd {
	return a.BuildCmdContext(context.Background(), prompt)
}

// BuildCmdContext constructs the exec.Cmd for the provider using the prompt template and context.
func (a *Adapter) BuildCmdContext(ctx context.Context, prompt string) *exec.Cmd {
	expanded := strings.ReplaceAll(a.cfg.PromptTemplate, "{prompt}", prompt)
	args := append(append([]string{}, a.cfg.Args...), expanded)
	cmd := exec.CommandContext(ctx, a.cfg.Command, args...)
	return cmd
}

// IsAvailable checks whether the provider executable exists on PATH.
func (a *Adapter) IsAvailable() bool {
	_, err := exec.LookPath(a.cfg.Command)
	return err == nil
}

// Config returns the underlying AgentConfig.
func (a *Adapter) Config() config.AgentConfig { return a.cfg }

// BuildAdapters constructs all enabled adapters from cfg.
func BuildAdapters(cfg *config.Config) map[string]*Adapter {
	m := make(map[string]*Adapter, len(cfg.Agents))
	for id, ac := range cfg.Agents {
		if ac.Enabled {
			m[id] = NewAdapter(id, ac)
		}
	}
	return m
}

// Get returns a named adapter or error.
func Get(adapters map[string]*Adapter, name string) (*Adapter, error) {
	a, ok := adapters[name]
	if !ok {
		return nil, fmt.Errorf("agent %q not found in config", name)
	}
	return a, nil
}
