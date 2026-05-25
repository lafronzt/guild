package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/tylerai/ai-router/internal/utils"
)

var redactPatterns []*regexp.Regexp

// Init sets up the logger with redact patterns.
func Init(patterns []string) {
	redactPatterns = make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		if r, err := regexp.Compile(p); err == nil {
			redactPatterns = append(redactPatterns, r)
		}
	}
}

func redact(s string) string {
	for _, r := range redactPatterns {
		s = r.ReplaceAllString(s, "[REDACTED]")
	}
	return s
}

func logLine(level, msg string) string {
	return fmt.Sprintf("%s [%s] %s\n", time.Now().UTC().Format(time.RFC3339), level, redact(msg))
}

var logFile *os.File

func openLog() *os.File {
	if logFile != nil {
		return logFile
	}
	_ = utils.EnsureDirs()
	name := filepath.Join(utils.LogsDir(), time.Now().UTC().Format("2006-01-02")+".log")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	logFile = f
	return f
}

func write(level, msg string) {
	line := logLine(level, msg)
	if f := openLog(); f != nil {
		_, _ = f.WriteString(line)
	}
}

func Info(msg string)  { write("INFO", msg) }
func Error(msg string) { write("ERROR", msg) }
func Debug(msg string) { write("DEBUG", msg) }

func Infof(format string, args ...any)  { Info(fmt.Sprintf(format, args...)) }
func Errorf(format string, args ...any) { Error(fmt.Sprintf(format, args...)) }
