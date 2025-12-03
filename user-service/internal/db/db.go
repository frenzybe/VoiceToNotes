// Package db provides database connectivity and migration functionality for the user-service.
package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"user-service/internal/domain"
)

// New creates a new database connection and runs migrations.
func New(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Running database migrations for user-service...")
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		return nil, err
	}
	log.Println("Database migrations for user-service completed successfully.")

	return db, nil
}
