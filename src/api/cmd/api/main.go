package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"os"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
	"github.com/ncruces/go-sqlite3/gormlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

//go:embed openapi.yml
var openAPISpec []byte
var initChecklist = models.CheckList{Name: "TODO", Notes: []models.Note{
	{
		Content:    "Write Code",
		Is_checked: false,
	},
	{
		Content:    "Buy xmasgift",
		Is_checked: true,
	},
	{
		Content:    "Hier",
		Is_checked: false,
	},
}}

func main() {
	environment := flag.String("env", "prod", "Runtime environment")
	logFile := flag.String("log-file", "logs/simnotes.log", "Path to the append-only JSON log file")
	logLevel := flag.String("log-level", "info", "Minimum log level (trace, debug, info, warn, error)")
	flag.Parse()

	os.Exit(run(*environment, *logFile, *logLevel, os.Getenv("SIMNOTES_API_KEY")))
}

func run(environment, logPath, logLevel, apiKey string) int {
	// Logging
	logger, logFile, err := openLogger(os.Stderr, logPath, logLevel)
	if err != nil {
		logger.WithError(err).Error("configure logging")
		return 1
	}
	defer logFile.Close()

	// Sqlite
	dbLogger := gormlogger.New(logger.WithField("component", "gorm"), gormlogger.Config{LogLevel: gormlogger.Warn})
	gormConfig := gorm.Config{Logger: dbLogger}
	dbDSN := "file:../db/sim_notes.db?_pragma=foreign_keys(1)"
	db, err := gorm.Open(gormlite.Open(dbDSN), &gormConfig)
	if err != nil {
		logger.WithError(err).Error("failed to connect database")
		return 1
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.WithError(err).Error("get database connection pool")
		return 1
	}
	defer sqlDB.Close()

	ctx := context.Background()
	err = db.AutoMigrate(&models.Note{}, &models.CheckList{})
	if err != nil {
		logger.WithError(err).Error("failed to migrate database")
		return 1
	}

	err = gorm.G[models.CheckList](db).Create(ctx, &initChecklist)

	if err != nil {
		logger.WithError(err).Error("failed to create checklist")
		return 1
	}

	notes, err := gorm.G[models.Note](db).Find(ctx)

	if err != nil {
		logger.WithError(err).Error("failed to find notes")
		return 1
	}

	fmt.Println(notes)

	rows, err := gorm.G[models.CheckList](db).
		Where("id = ?", initChecklist.ID).
		Delete(ctx)

	if err != nil {
		logger.WithError(err).Error("failed to delete test checklist")
		return 1
	}

	remainingNotes, err := gorm.G[models.Note](db).
		Where("checklist_id = ?", initChecklist.ID).
		Count(ctx, "*")
	if err != nil {
		logger.WithError(err).Error("failed to count notes after delete")
		return 1
	}
	if rows != 1 || remainingNotes != 0 {
		logger.Errorf("expected one checklist deleted and zero notes remaining, got %d deleted and %d notes remaining", rows, remainingNotes)
		return 1
	}
	fmt.Printf("Deleted checklist %d, notes remaining: %d\n", initChecklist.ID, remainingNotes)

	// Routes & Middleware
	/*
		r := chi.NewRouter()
		r.Use(middleware.LogRequests(logger))
		registerRoutes(r, environment, apiKey)

		// Execution
		const address = "localhost:8000"
		serverLog := logger.WithField("address", address)
		serverLog.WithField("protected", apiKey != "").WithField("environment", environment).Info("starting API server")
		if err := http.ListenAndServe(address, r); err != nil {
			serverLog.WithError(err).Error("API server stopped")
			return 1
		}
	*/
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
