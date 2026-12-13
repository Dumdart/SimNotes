package main

import (
	_ "embed"
	"flag"
	"net/http"
	"os"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
)

//go:embed openapi.yml
var openAPISpec []byte

func main() {
	environment := flag.String("env", "prod", "Runtime environment")
	logFile := flag.String("log-file", "logs/simnotes.log", "Path to the append-only JSON log file")
	logLevel := flag.String("log-level", "info", "Minimum log level (trace, debug, info, warn, error)")
	flag.Parse()
	os.Exit(run(*environment, *logFile, *logLevel))
}

func run(environment, logPath, logLevel string) int {
	logger, logFile, err := openLogger(os.Stderr, logPath, logLevel)
	if err != nil {
		logger.WithError(err).Error("configure logging")
		return 1
	}
	defer logFile.Close()

	r := chi.NewRouter()
	r.Use(middleware.LogRequests(logger))

	handlers.Handler(r)
	routes.Routes(r)

	if environment == "dev" {
		handlers.RegisterApiDocs(r, openAPISpec)
	}

	const address = "localhost:8000"
	serverLog := logger.WithField("address", address)
	serverLog.WithField("environment", environment).Info("starting API server")
	if err := http.ListenAndServe(address, r); err != nil {
		serverLog.WithError(err).Error("API server stopped")
		return 1
	}
	return 0
}
