package runner_test

import (
	"testing"

	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/runner"
)

func TestClassify_RateLimit(t *testing.T) {
	class := runner.Classify("", "rate limit exceeded", 1, true)
	if class != providers.FailureRateLimit {
		t.Errorf("got %q, want %q", class, providers.FailureRateLimit)
	}
}

func TestClassify_UsageLimit(t *testing.T) {
	class := runner.Classify("usage limit reached", "", 1, true)
	if class != providers.FailureUsageLimit {
		t.Errorf("got %q, want %q", class, providers.FailureUsageLimit)
	}
}

func TestClassify_TooManyRequests(t *testing.T) {
	class := runner.Classify("", "429 too many requests", 1, true)
	if class != providers.FailureTooMany {
		t.Errorf("got %q, want %q", class, providers.FailureTooMany)
	}
}

func TestClassify_AuthExpired(t *testing.T) {
	class := runner.Classify("", "authentication expired", 1, true)
	if class != providers.FailureAuthExpired {
		t.Errorf("got %q, want %q", class, providers.FailureAuthExpired)
	}
}

func TestClassify_CmdNotFound(t *testing.T) {
	class := runner.Classify("", "executable file not found in $PATH", 127, true)
	if class != providers.FailureCmdNotFound {
		t.Errorf("got %q, want %q", class, providers.FailureCmdNotFound)
	}
}

func TestClassify_NonzeroExit(t *testing.T) {
	class := runner.Classify("some output", "", 1, true)
	if class != providers.FailureNonzeroExit {
		t.Errorf("got %q, want %q", class, providers.FailureNonzeroExit)
	}
}

func TestClassify_NonzeroExitNotClassified(t *testing.T) {
	class := runner.Classify("some output", "", 1, false)
	if class != providers.FailureNone {
		t.Errorf("got %q, want %q (classify_nonzero disabled)", class, providers.FailureNone)
	}
}

func TestClassify_NoFailure(t *testing.T) {
	class := runner.Classify("everything worked fine", "", 0, true)
	if class != providers.FailureNone {
		t.Errorf("got %q, want %q", class, providers.FailureNone)
	}
}
