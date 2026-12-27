package main

import (
	_ "embed"
	"flag"
	"net/http"
	"os"

	tools "github.com/Dumdart/SimNotes/src/api/internal/data"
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
	dbPath := flag.String("db-path", "", "Path to the SQLite database file (default ../db/sim_notes.db)")
	listenAddress := flag.String("listen", ":8167", "HTTP listen address (default listens on all network interfaces)")
	flag.Parse()

	os.Exit(run(*environment, *logFile, *logLevel, *dbPath, *listenAddress, os.Getenv("SIMNOTES_API_KEY")))
}

func run(environment, logPath, logLevel, dbPath, listenAddress, apiKey string) int {
	// Logging
	logger, logFile, err := openLogger(os.Stderr, logPath, logLevel)
	if err != nil {
		logger.WithError(err).Error("configure logging")
		return 1
	}
	defer logFile.Close()

	closeDB, err := tools.InitSqliteDB(logger, dbPath)
	if err != nil {
		logger.WithError(err).Error("initialize SQLite storage")
		return 1
	}
	defer closeDB()

	// Routes & Middleware
	r := chi.NewRouter()
	r.Use(middleware.LogRequests(logger))
	registerRoutes(r, environment, apiKey)

	// Execution
	serverLog := logger.WithField("address", listenAddress)
	serverLog.WithField("protected", apiKey != "").WithField("environment", environment).Info("starting API server")
	if err := http.ListenAndServe(listenAddress, r); err != nil {
		serverLog.WithError(err).Error("API server stopped")
		return 1
	}

	return 0
}

func registerRoutes(r *chi.Mux, environment, apiKey string) {
	handlers.Handler(r)
	api := chi.Router(r)
	if apiKey != "" {
		api = r.With(middleware.Authorization(apiKey))
	}
	routes.Routes(api)
	if environment == "dev" {
		handlers.RegisterApiDocs(r, openAPISpec)
	}
}
