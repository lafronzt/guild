package utils

import (
	"os"
	"path/filepath"
)

func HomeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

func AIRouterDir() string {
	return filepath.Join(HomeDir(), ".ai-router")
}

func ConfigPath() string {
	return filepath.Join(AIRouterDir(), "config.yaml")
}

func SessionsDir() string {
	return filepath.Join(AIRouterDir(), "sessions")
}

func LogsDir() string {
	return filepath.Join(AIRouterDir(), "logs")
}

func EnsureDirs() error {
	for _, d := range []string{AIRouterDir(), SessionsDir(), LogsDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
