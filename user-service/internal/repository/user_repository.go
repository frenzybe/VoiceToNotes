// Package repository provides data access logic for the user-service.
package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"user-service/internal/domain"
)

// UserRepository defines the interface for interacting with user storage.
type UserRepository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	GetUserByConfirmationToken(ctx context.Context, token string) (*domain.User, error)
	GetUserByResetToken(ctx context.Context, token string) (*domain.User, error)
	GetUserByRefreshToken(ctx context.Context, token string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	UpdateUserEmailAndResetConfirmation(ctx context.Context, userID, newEmail, newConfirmationToken string) error
	UpdateUsername(ctx context.Context, userID, newUsername string) error
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepository.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// CreateUser saves a new user record to the database.
func (r *userRepository) CreateUser(ctx context.Context, user *domain.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return err
	}
	return nil
}

// GetUserByEmail retrieves a user by their email address.
func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by their ID.
func (r *userRepository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByConfirmationToken retrieves a user by their confirmation token.
func (r *userRepository) GetUserByConfirmationToken(ctx context.Context, token string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).Where("confirmation_token = ?", token).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByResetToken retrieves a user by their password reset token.
func (r *userRepository) GetUserByResetToken(ctx context.Context, token string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).Where("reset_password_token = ? AND reset_password_expires > ?", token, time.Now()).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByRefreshToken retrieves a user by their refresh token.
func (r *userRepository) GetUserByRefreshToken(ctx context.Context, token string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).Where("refresh_token = ? AND refresh_token_expires > ?", token, time.Now()).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates a user record in the database.
func (r *userRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		return err
	}
	return nil
}

// UpdateUserEmailAndResetConfirmation updates the user's email, sets is_confirmed to false,
// and updates the confirmation token.
func (r *userRepository) UpdateUserEmailAndResetConfirmation(ctx context.Context, userID, newEmail, newConfirmationToken string) error {
	result := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"email":              newEmail,
		"is_confirmed":       false,
		"confirmation_token": newConfirmationToken,
		"updated_at":         time.Now(),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateUsername updates the user's username.
func (r *userRepository) UpdateUsername(ctx context.Context, userID, newUsername string) error {
	result := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"username":   newUsername,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
