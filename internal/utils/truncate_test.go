package utils_test

import (
	"strings"
	"testing"

	"github.com/tylerai/ai-router/internal/utils"
)

func TestTruncate_NoTruncation(t *testing.T) {
	s := "hello world"
	got := utils.Truncate(s, 100, "test")
	if got != s {
		t.Errorf("expected no truncation, got %q", got)
	}
}

func TestTruncate_Truncates(t *testing.T) {
	s := strings.Repeat("a", 200)
	got := utils.Truncate(s, 50, "git diff")
	if len(got) <= 50 {
		// the marker is appended; ensure the prefix is 50 chars
		if !strings.HasPrefix(got, strings.Repeat("a", 50)) {
			t.Error("truncated string should start with 50 'a' chars")
		}
	}
	if !strings.Contains(got, "truncated") {
		t.Error("truncated string should contain truncation marker")
	}
	if !strings.Contains(got, "git diff") {
		t.Error("truncated string should contain label")
	}
}

func TestTruncate_ExactLength(t *testing.T) {
	s := strings.Repeat("b", 30)
	got := utils.Truncate(s, 30, "label")
	if got != s {
		t.Errorf("exact length should not truncate")
	}
}
