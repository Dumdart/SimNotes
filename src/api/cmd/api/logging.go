package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

func openLogger(console io.Writer, path, levelName string) (*logrus.Logger, *os.File, error) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{TimestampFormat: time.RFC3339Nano})
	logger.SetOutput(console)

	level, err := logrus.ParseLevel(levelName)
	if err != nil || level < logrus.ErrorLevel {
		return logger, nil, fmt.Errorf("invalid log level %q (use trace, debug, info, warn, or error)", levelName)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return logger, nil, fmt.Errorf("create log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return logger, nil, fmt.Errorf("open log file: %w", err)
	}

	logger.SetLevel(level)
	logger.SetOutput(io.MultiWriter(console, file))
	return logger, file, nil
}
