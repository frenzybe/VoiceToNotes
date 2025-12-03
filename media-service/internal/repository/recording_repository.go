// Package repository provides data access logic for the media-service.
package repository

import (
	"log/slog"

	"media-service/internal/domain"

	"gorm.io/gorm"
)

// RecordingRepository defines the interface for interacting with recording storage.
type RecordingRepository interface {
	CreateRecording(recording *domain.Recording) error
	GetRecordingByFileID(fileID, userID string) (*domain.Recording, error)
	ListRecordingsByUserID(userID string, page, pageSize int) ([]domain.Recording, error)
	DeleteRecordingByFileID(fileID string) error
}

type recordingRepository struct {
	db  *gorm.DB
	log *slog.Logger
}

// NewRecordingRepository creates a new instance of RecordingRepository.
func NewRecordingRepository(db *gorm.DB, log *slog.Logger) RecordingRepository {
	return &recordingRepository{db: db, log: log}
}

// CreateRecording saves a new recording record to the database.
func (r *recordingRepository) CreateRecording(recording *domain.Recording) error {
	const op = "repository.CreateRecording"
	log := r.log.With(slog.String("op", op))

	if err := r.db.Create(recording).Error; err != nil {
		log.Error("failed to create recording", slog.String("error", err.Error()))
		return err
	}
	return nil
}

// GetRecordingByFileID retrieves a recording by its file ID and user ID.
func (r *recordingRepository) GetRecordingByFileID(fileID, userID string) (*domain.Recording, error) {
	const op = "repository.GetRecordingByFileID"
	log := r.log.With(slog.String("op", op), slog.String("file_id", fileID), slog.String("user_id", userID))

	var recording domain.Recording
	if err := r.db.Where("file_id = ? AND user_id = ?", fileID, userID).First(&recording).Error; err != nil {
		log.Warn("failed to get recording by file id and user id", slog.String("error", err.Error()))
		return nil, err
	}
	return &recording, nil
}

// ListRecordingsByUserID retrieves a paginated list of recordings for a user.
func (r *recordingRepository) ListRecordingsByUserID(userID string, page, pageSize int) ([]domain.Recording, error) {
	const op = "repository.ListRecordingsByUserID"
	log := r.log.With(slog.String("op", op), slog.String("user_id", userID))

	var recordings []domain.Recording
	offset := (page - 1) * pageSize
	if err := r.db.Where("user_id = ?", userID).Limit(pageSize).Offset(offset).Find(&recordings).Error; err != nil {
		log.Error("failed to list recordings", slog.String("error", err.Error()))
		return nil, err
	}
	return recordings, nil
}

// DeleteRecordingByFileID deletes a recording by its file ID.
func (r *recordingRepository) DeleteRecordingByFileID(fileID string) error {
	const op = "repository.DeleteRecordingByFileID"
	log := r.log.With(slog.String("op", op), slog.String("file_id", fileID))

	if err := r.db.Where("file_id = ?", fileID).Delete(&domain.Recording{}).Error; err != nil {
		log.Error("failed to delete recording", slog.String("error", err.Error()))
		return err
	}
	return nil
}
