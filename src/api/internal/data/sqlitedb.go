package tools

import (
	"sync"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/ncruces/go-sqlite3/gormlite"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type sqliteDB struct {
	mu     sync.RWMutex
	logger *logrus.Logger
	config *gorm.Config
	data   *gorm.DB
}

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

var sharedSqliteDB *sqliteDB

func InitSqliteDB(logger *logrus.Logger) {
	sharedSqliteDB = newSqliteDB(logger)
}

func newSqliteDB(logger *logrus.Logger) *sqliteDB {
	dbLogger := gormlogger.New(logger.WithField("component", "gorm"), gormlogger.Config{LogLevel: gormlogger.Warn})

	return &sqliteDB{
		logger: logger,
		config: &gorm.Config{Logger: dbLogger},
	}
}

func connectDB(db *sqliteDB) error {
	dbPath := "../db/sim_notes.db"
	data, err := gorm.Open(gormlite.Open(dbPath), db.config)
	if err != nil {
		db.logger.WithError(err).Error("failed to connect database")
		return err
	}

	err = data.AutoMigrate(&models.Note{}, &models.CheckList{})

	if err != nil {
		db.logger.WithError(err).Error("failed to migrate database")
		return err
	}

	// No errors -> save
	db.data = data

	return nil
}

func disconnectDB(db *sqliteDB) error {
	sqlDB, err := db.data.DB()

	if err != nil {
		db.logger.WithError(err).Error("get database connection pool")
		return err
	}

	err = sqlDB.Close()

	if err != nil {
		db.logger.WithError(err).Error("error on db closure")
		return err
	}

	return nil
}

func (d *sqliteDB) SetupDatabase() error {
	return connectDB(d)
}

func (d *sqliteDB) GetAllNotes() (*[]models.Note, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := []models.Note{}

	return &result, nil
}

func (d *sqliteDB) GetChecklists() ([]models.CheckList, error) {
	return []models.CheckList{}, nil
}

func (d *sqliteDB) CreateChecklist(data models.CreateChecklistRequest) (models.CheckList, error) {
	return models.CheckList{}, nil
}

func (d *sqliteDB) GetChecklist(checklistID int64) (models.CheckList, error) {
	return models.CheckList{}, nil
}

func (d *sqliteDB) UpdateChecklist(checklistID int64, name string) (models.CheckList, error) {
	return models.CheckList{}, nil
}

func (d *sqliteDB) DeleteChecklist(checklistID int64) error {
	return nil
}

func (d *sqliteDB) GetChecklistNotes(checklistID int64) ([]models.Note, error) {
	return []models.Note{}, nil
}

func (d *sqliteDB) CreateNote(checklistID int64, data models.CreateNoteRequest) (models.Note, error) {
	return models.Note{}, nil
}

func (d *sqliteDB) GetNote(checklistID, noteID int64) (models.Note, error) {
	return models.Note{}, nil
}

func (d *sqliteDB) UpdateNote(checklistID, noteID int64, content string, isChecked bool) (models.Note, error) {
	return models.Note{}, nil
}

func (d *sqliteDB) DeleteNote(checklistID, noteID int64) error {
	return nil
}
