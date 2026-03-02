// package database

// import (
// 	"email-service/internal/config"
// 	"fmt"
// 	"time"

// 	"gorm.io/driver/postgres"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/logger"
// )

// // ConnectDatabase connects to PostgreSQL and returns *gorm.DB
// func ConnectDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
// 	dsn := fmt.Sprintf(
// 		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
// 		cfg.Host,
// 		cfg.User,
// 		cfg.Password,
// 		cfg.DBName,
// 		cfg.Port,
// 		cfg.SSLMode,
// 	)

// 	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
// 		Logger: logger.Default.LogMode(logger.Info),
// 	})
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to connect to database: %w", err)
// 	}

// 	sqlDB, err := db.DB()
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get sqlDB: %w", err)
// 	}

// 	sqlDB.SetMaxIdleConns(5)
// 	sqlDB.SetMaxOpenConns(25)
// 	sqlDB.SetConnMaxLifetime(time.Hour)

// 	if err := sqlDB.Ping(); err != nil {
// 		return nil, fmt.Errorf("database ping failed: %w", err)
// 	}

// 	return db, nil
// }

package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"email-service/internal/config"
)

// ConnectDatabase connects to PostgreSQL and runs migrations
func ConnectDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
	// Build GORM DSN
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)

	// Connect to database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✅ Connected to PostgreSQL")

	// Run migrations
	if err := runMigrations(cfg); err != nil {
		log.Printf("⚠️  Migration error: %v", err)
		// Don't fail completely - tables might already exist
	}

	return db, nil
}

// runMigrations runs pending database migrations
func runMigrations(cfg config.DatabaseConfig) error {
	// Find migrations directory
	// Try multiple paths since working directory can vary
	migrationPaths := []string{
		"migrations",
		"./migrations",
		"../migrations",
		"../../migrations",
	}

	var migrationPath string
	for _, path := range migrationPaths {
		if _, err := os.Stat(path); err == nil {
			migrationPath = path
			break
		}
	}

	if migrationPath == "" {
		return fmt.Errorf("migrations directory not found")
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(migrationPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Convert Windows backslashes to forward slashes for migrate
	absPath = strings.ReplaceAll(absPath, "\\", "/")

	// Build migration URL
	migrationURL := fmt.Sprintf("file://%s", absPath)

	// Build PostgreSQL connection string for migrate
	// Format: postgres://username:password@host:port/database?sslmode=disable
	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)

	log.Printf("Running migrations from: %s", migrationURL)

	m, err := migrate.New(migrationURL, databaseURL)
	if err != nil {
		return fmt.Errorf("migration creation failed: %w", err)
	}
	defer m.Close()

	// Run up migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration up failed: %w", err)
	}

	log.Println("✅ Database migrations applied successfully")
	return nil
}
