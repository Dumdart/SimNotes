package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenLoggerAppendsToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "api.log")
	var console bytes.Buffer

	for _, message := range []string{"first startup", "next startup"} {
		logger, file, err := openLogger(&console, path, "warn")
		if err != nil {
			t.Fatal(err)
		}
		logger.Info("below minimum level")
		logger.Warn(message)
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}

	logged, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(logged, console.Bytes()) {
		t.Fatalf("file log %q does not match console log %q", logged, console.Bytes())
	}
	lines := strings.Split(strings.TrimSpace(string(logged)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"msg":"first startup"`) || !strings.Contains(lines[1], `"msg":"next startup"`) {
		t.Fatalf("expected two appended warning records, got %q", logged)
	}
}

func TestOpenLoggerRejectsInvalidSettings(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		name  string
		path  string
		level string
	}{
		{"invalid level", filepath.Join(dir, "api.log"), "unknown"},
		{"directory as target", dir, "info"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, file, err := openLogger(io.Discard, tt.path, tt.level)
			if file != nil {
				file.Close()
			}
			if err == nil {
				t.Fatal("expected logging configuration error")
			}
		})
	}
}
