package runner

import (
	"regexp"
	"strings"

	"github.com/tylerai/ai-router/internal/providers"
)

type failurePattern struct {
	class   providers.FailureClass
	pattern *regexp.Regexp
}

var patterns = []failurePattern{
	{providers.FailureRateLimit, regexp.MustCompile(`(?i)rate.?limit`)},
	{providers.FailureUsageLimit, regexp.MustCompile(`(?i)usage.?limit|context.?window.?exceeded|max.?tokens`)},
	{providers.FailureQuotaExceeded, regexp.MustCompile(`(?i)quota.?exceeded|quota`)},
	{providers.FailureTooMany, regexp.MustCompile(`(?i)too.?many.?requests|429`)},
	{providers.FailureAuthExpired, regexp.MustCompile(`(?i)auth(entication)?.?(expired|failed|required)|unauthorized|401|403`)},
	{providers.FailureCmdNotFound, regexp.MustCompile(`(?i)command.?not.?found|no such file|executable file not found`)},
	{providers.FailureTimeout, regexp.MustCompile(`(?i)timed? out|timeout|deadline`)},
}

// Classify inspects stdout/stderr and exit code to determine failure class.
func Classify(stdout, stderr string, exitCode int, classifyNonzero bool) providers.FailureClass {
	combined := strings.ToLower(stdout + " " + stderr)
	for _, p := range patterns {
		if p.pattern.MatchString(combined) {
			return p.class
		}
	}
	if exitCode != 0 {
		if classifyNonzero {
			return providers.FailureNonzeroExit
		}
	}
	return providers.FailureNone
}
