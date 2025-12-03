// Package db provides database connectivity and migration functionality.
package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"media-service/internal/domain"
)

// New creates a new database connection and runs migrations.
func New(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Running database migrations...")
	if err := db.AutoMigrate(&domain.Recording{}); err != nil {
		return nil, err
	}
	log.Println("Database migrations completed successfully.")

	return db, nil
}
