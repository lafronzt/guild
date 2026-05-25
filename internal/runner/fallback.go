package runner

import (
	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
)

// NextFallback returns the next provider to try from the fallback order,
// excluding any already tried.
func NextFallback(cfg *config.Config, adapters map[string]*providers.Adapter, tried []string) string {
	triedSet := make(map[string]bool, len(tried))
	for _, t := range tried {
		triedSet[t] = true
	}
	for _, name := range cfg.Limits.FallbackOrder {
		if triedSet[name] {
			continue
		}
		a, ok := adapters[name]
		if !ok {
			continue
		}
		if !a.IsAvailable() {
			continue
		}
		return name
	}
	return ""
}
