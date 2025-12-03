// Package domain provides the domain models for the media-service.
package domain

import (
	"time"
)

// Recording represents the metadata for a media file.
type Recording struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      string    `gorm:"not null"`
	FileName    string    `gorm:"not null"`
	FileID      string    `gorm:"unique;not null"` // This will be set in service layer
	ContentType string    `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

// BeforeCreate will set a UUID rather than numeric ID.
// Removed the BeforeCreate hook as FileID is set in the service layer.
// func (r *Recording) BeforeCreate(tx *gorm.DB) (err error) {
// 	r.FileID = uuid.New().String()
// 	return
// }
