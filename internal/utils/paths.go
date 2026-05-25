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

func GuildDir() string {
	return filepath.Join(HomeDir(), ".guild")
}

func ConfigPath() string {
	return filepath.Join(GuildDir(), "config.yaml")
}

func SessionsDir() string {
	return filepath.Join(GuildDir(), "sessions")
}

func LogsDir() string {
	return filepath.Join(GuildDir(), "logs")
}

func EnsureDirs() error {
	for _, d := range []string{GuildDir(), SessionsDir(), LogsDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
