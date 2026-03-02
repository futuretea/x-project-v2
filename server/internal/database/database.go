package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/futuretea/x-project-v2/server/internal/config"
	"github.com/futuretea/x-project-v2/server/internal/model"
)

// Database holds the database connections
type Database struct {
	DB     *gorm.DB // write database
	ReadDB *gorm.DB // read database (for SQLite WAL mode)
}

// New creates a new database connection
func New(cfg *config.Config) (*Database, error) {
	if cfg.DatabaseDriver == "postgres" {
		return newPostgres(cfg)
	}
	return newSQLite(cfg)
}

func newSQLite(cfg *config.Config) (*Database, error) {
	// Ensure data directory exists
	dir := filepath.Dir(cfg.DatabaseURL)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Write database: single connection with WAL mode
	writeDB, err := gorm.Open(sqlite.Open(cfg.DatabaseURL+"?_journal_mode=WAL&_txlock=immediate"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to write database: %w", err)
	}

	// Read database: multiple connections for concurrent reads
	readDB, err := gorm.Open(sqlite.Open(cfg.DatabaseURL+"?_journal_mode=WAL&mode=ro"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to read database: %w", err)
	}

	return &Database{DB: writeDB, ReadDB: readDB}, nil
}

func newPostgres(cfg *config.Config) (*Database, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// For PostgreSQL, use the same connection for read and write
	return &Database{DB: db, ReadDB: db}, nil
}

// Migrate runs database migrations
func (d *Database) Migrate() error {
	log.Println("Running database migrations...")

	for _, model := range model.AllModels() {
		if err := d.DB.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate model: %w", err)
		}
	}

	log.Println("Database migrations completed")
	return nil
}

// Close closes database connections
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}

	// Only close readDB if it's different from writeDB (SQLite case)
	if d.ReadDB != d.DB {
		readSQLDB, err := d.ReadDB.DB()
		if err != nil {
			return err
		}
		if err := readSQLDB.Close(); err != nil {
			return err
		}
	}

	return sqlDB.Close()
}

// IsSQLite returns true if the database is SQLite
func IsSQLite(dsn string) bool {
	return !strings.HasPrefix(dsn, "host=")
}
