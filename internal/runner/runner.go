package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
)

// RunOpts controls how a provider is run.
type RunOpts struct {
	DryRun  bool
	Verbose bool
}

// Run executes a provider with the given prompt and returns a RunResult.
func Run(adapter *providers.Adapter, prompt string, cfg *config.Config, opts RunOpts) (*providers.RunResult, error) {
	result := &providers.RunResult{
		Agent:     adapter.ID(),
		Prompt:    prompt,
		StartedAt: time.Now(),
	}

	if opts.DryRun {
		cmd := adapter.BuildCmd(prompt)
		fmt.Printf("[dry-run] would execute: %s %v\n", cmd.Path, cmd.Args[1:])
		result.Status = "success"
		result.FinishedAt = time.Now()
		return result, nil
	}

	agentCfg := adapter.Config()
	timeout := time.Duration(agentCfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := adapter.BuildCmdContext(ctx, prompt)
	cmd.Stdin = os.Stdin

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	runErr := cmd.Run()
	result.FinishedAt = time.Now()
	result.Stdout = stdoutBuf.String()
	result.Stderr = stderrBuf.String()

	if ctx.Err() != nil {
		result.ExitCode = -1
		result.DetectedFail = providers.FailureTimeout
		result.Status = "failure"
		result.StderrSummary = "execution timed out"
		return result, nil
	}

	if runErr != nil {
		if cmd.ProcessState != nil {
			result.ExitCode = cmd.ProcessState.ExitCode()
		} else {
			result.ExitCode = 127
		}
		if result.Stderr == "" {
			result.Stderr = runErr.Error()
		}
	}

	result.DetectedFail = Classify(result.Stdout, result.Stderr, result.ExitCode, cfg.Limits.ClassifyNonzeroAsFailure)

	if isLimit(result.DetectedFail) {
		result.Status = "limit_hit"
	} else if result.DetectedFail != providers.FailureNone || result.ExitCode != 0 {
		result.Status = "failure"
	} else {
		result.Status = "success"
	}

	// Summarize (first 500 chars)
	result.StdoutSummary = summarize(result.Stdout, 500)
	result.StderrSummary = summarize(result.Stderr, 500)

	return result, nil
}

func isLimit(class providers.FailureClass) bool {
	switch class {
	case providers.FailureRateLimit, providers.FailureUsageLimit, providers.FailureQuotaExceeded, providers.FailureTooMany:
		return true
	default:
		return false
	}
}

func summarize(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
