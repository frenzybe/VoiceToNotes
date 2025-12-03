// Package domain provides the domain models for the user-service.
package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user in the system.
type User struct {
	ID                   string `gorm:"primaryKey;type:uuid"`
	Username             string `gorm:"unique;not null"`
	Email                string `gorm:"unique;not null"`
	PasswordHash         string `gorm:"not null"`
	IsConfirmed          bool   `gorm:"default:false"`
	ConfirmationToken    string `gorm:"unique"`
	ResetPasswordToken   string
	ResetPasswordExpires time.Time
	RefreshToken         string
	RefreshTokenExpires  time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            gorm.DeletedAt `gorm:"index"`
}

// BeforeCreate hook to set UUID for new user.
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New().String()
	return
}
