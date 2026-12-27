package tools

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/ncruces/go-sqlite3/gormlite"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type sqliteDB struct {
	data *gorm.DB
}

// Keep both preload queries and multi-row inserts below SQLite's variable limit.
const sqliteBatchSize = 200

// InitSqliteDB installs SQLite as the shared store. Close it after serving stops.
func InitSqliteDB(logger *logrus.Logger, path string) (func() error, error) {
	path, err := prepareSQLitePath(path)
	if err != nil {
		return nil, err
	}
	uriPath := url.URL{Path: filepath.ToSlash(path)}
	db, err := openSqliteDB(logger, "file:"+uriPath.EscapedPath())
	if err != nil {
		return nil, err
	}
	pool, err := db.data.DB()
	if err != nil {
		return nil, err
	}
	previous := sharedDatabase
	sharedDatabase = db
	return func() error {
		sharedDatabase = previous
		return pool.Close()
	}, nil
}

func prepareSQLitePath(path string) (string, error) {
	useDefault := path == ""
	if useDefault {
		path = filepath.Join("..", "db", "sim_notes.db")
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(absolutePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create SQLite directory: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("SQLite directory %q must be a real directory", dir)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		if !useDefault {
			return "", fmt.Errorf("SQLite directory %q must be accessible only to its owner (mode 0700)", dir)
		}
		// The default is a dedicated directory that Git checks out with broader permissions.
		if err := os.Chmod(dir, 0o700); err != nil {
			return "", fmt.Errorf("restrict the default SQLite directory: %w", err)
		}
	}
	if info, err := os.Lstat(absolutePath); err == nil {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("SQLite path %q must be a regular file", absolutePath)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return absolutePath, nil
}

func openSqliteDB(logger *logrus.Logger, uri string) (*sqliteDB, error) {
	dbLogger := gormlogger.New(logger.WithField("component", "gorm"), gormlogger.Config{
		LogLevel:             gormlogger.Warn,
		ParameterizedQueries: true,
	})
	// Enable cascades on every connection and acquire the write lock before
	// reading in transactions that validate a resource and then change it.
	dsn := uri + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate"
	db, err := gorm.Open(gormlite.Open(dsn), &gorm.Config{Logger: dbLogger})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&models.Note{}, &models.CheckList{}); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	if err := db.Transaction(initSync); err != nil {
		pool.Close()
		return nil, fmt.Errorf("initialize sync: %w", err)
	}
	return &sqliteDB{data: db}, nil
}

func (d *sqliteDB) GetAllNotes(ctx context.Context) (*[]models.Note, error) {
	notes, err := gorm.G[models.Note](d.data).Order("checklist_id, id").Find(ctx)
	if err != nil {
		return nil, err
	}
	return &notes, nil
}

func checklistsWithNotes(db *gorm.DB) gorm.ChainInterface[models.CheckList] {
	return gorm.G[models.CheckList](db).Preload("Notes", func(notes gorm.PreloadBuilder) error {
		notes.Order("id")
		return nil
	})
}

func (d *sqliteDB) GetChecklists(ctx context.Context) ([]models.CheckList, error) {
	checklists := make([]models.CheckList, 0)
	err := d.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var batch []models.CheckList
		query := tx.Preload("Notes", func(notes *gorm.DB) *gorm.DB {
			return notes.Order("id")
		})
		return query.FindInBatches(&batch, sqliteBatchSize, func(_ *gorm.DB, _ int) error {
			checklists = append(checklists, batch...)
			return nil
		}).Error
	}, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	return checklists, nil
}

func (d *sqliteDB) CreateChecklist(ctx context.Context, data models.CreateChecklistRequest) (models.CheckList, error) {
	if err := validateChecklistName(data.Name); err != nil {
		return models.CheckList{}, err
	}

	now := time.Now().UTC()
	checklist := models.CheckList{
		Name:       data.Name,
		Notes:      make([]models.Note, 0, len(data.Notes)),
		Created_at: now,
	}
	if data.Created_at != nil {
		checklist.Created_at = *data.Created_at
	}
	for _, note := range data.Notes {
		if err := validateNoteContent(note.Content); err != nil {
			return models.CheckList{}, err
		}
		checklist.Notes = append(checklist.Notes, newNote(0, note, now))
	}

	// GORM saves the checklist and its batched note associations in one transaction.
	db := d.data.Session(&gorm.Session{CreateBatchSize: sqliteBatchSize})
	if err := gorm.G[models.CheckList](db).Create(ctx, &checklist); err != nil {
		return models.CheckList{}, err
	}
	return checklist, nil
}

func getChecklist(ctx context.Context, db *gorm.DB, checklistID int64) (models.CheckList, error) {
	checklist, err := checklistsWithNotes(db).Where("id = ?", checklistID).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrChecklistNotFound
	}
	return checklist, err
}

func (d *sqliteDB) GetChecklist(ctx context.Context, checklistID int64) (models.CheckList, error) {
	var checklist models.CheckList
	err := d.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		checklist, err = getChecklist(ctx, tx, checklistID)
		return err
	}, &sql.TxOptions{ReadOnly: true})
	return checklist, err
}

func (d *sqliteDB) UpdateChecklist(ctx context.Context, checklistID int64, name string) (models.CheckList, error) {
	var checklist models.CheckList
	err := d.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		checklist, err = getChecklist(ctx, tx, checklistID)
		if err != nil {
			return err
		}
		if err := validateChecklistName(name); err != nil {
			return err
		}
		checklist.Name = name
		_, err = gorm.G[models.CheckList](tx).Where("id = ?", checklistID).Update(ctx, "name", name)
		return err
	})
	if err != nil {
		return models.CheckList{}, err
	}
	return checklist, nil
}

func (d *sqliteDB) DeleteChecklist(ctx context.Context, checklistID int64) error {
	deleted, err := gorm.G[models.CheckList](d.data).Where("id = ?", checklistID).Delete(ctx)
	if err == nil && deleted == 0 {
		return ErrChecklistNotFound
	}
	return err
}

func (d *sqliteDB) GetChecklistNotes(ctx context.Context, checklistID int64) ([]models.Note, error) {
	checklist, err := d.GetChecklist(ctx, checklistID)
	return checklist.Notes, err
}

func requireChecklist(ctx context.Context, db *gorm.DB, checklistID int64) error {
	_, err := gorm.G[models.CheckList](db).Select("id").Where("id = ?", checklistID).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrChecklistNotFound
	}
	return err
}

func (d *sqliteDB) CreateNote(ctx context.Context, checklistID int64, data models.CreateNoteRequest) (models.Note, error) {
	var note models.Note
	err := d.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := requireChecklist(ctx, tx, checklistID); err != nil {
			return err
		}
		if err := validateNoteContent(data.Content); err != nil {
			return err
		}
		note = newNote(0, data, time.Now().UTC())
		note.ChecklistID = checklistID
		return gorm.G[models.Note](tx).Create(ctx, &note)
	})
	if err != nil {
		return models.Note{}, err
	}
	return note, nil
}

func checklistNote(db *gorm.DB, checklistID, noteID int64) gorm.ChainInterface[models.Note] {
	return gorm.G[models.Note](db).Where("checklist_id = ? AND id = ?", checklistID, noteID)
}

func missingNote(ctx context.Context, db *gorm.DB, checklistID int64) error {
	if err := requireChecklist(ctx, db, checklistID); err != nil {
		return err
	}
	return ErrNoteNotFound
}

func getNote(ctx context.Context, db *gorm.DB, checklistID, noteID int64) (models.Note, error) {
	note, err := checklistNote(db, checklistID, noteID).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = missingNote(ctx, db, checklistID)
	}
	return note, err
}

func (d *sqliteDB) GetNote(ctx context.Context, checklistID, noteID int64) (models.Note, error) {
	return getNote(ctx, d.data, checklistID, noteID)
}

func (d *sqliteDB) UpdateNote(ctx context.Context, checklistID, noteID int64, content string, isChecked bool) (models.Note, error) {
	var note models.Note
	err := d.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		note, err = getNote(ctx, tx, checklistID, noteID)
		if err != nil {
			return err
		}
		if err := validateNoteContent(content); err != nil {
			return err
		}
		note.Content = content
		note.Is_checked = isChecked
		_, err = checklistNote(tx, checklistID, noteID).Select("content", "is_checked").Updates(ctx, note)
		return err
	})
	if err != nil {
		return models.Note{}, err
	}
	return note, nil
}

func (d *sqliteDB) DeleteNote(ctx context.Context, checklistID, noteID int64) error {
	deleted, err := checklistNote(d.data, checklistID, noteID).Delete(ctx)
	if err == nil && deleted == 0 {
		return missingNote(ctx, d.data, checklistID)
	}
	return err
}
