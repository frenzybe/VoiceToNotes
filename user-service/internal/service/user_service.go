// Package service provides the business logic for the user-service.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"user-service/internal/auth"
	"user-service/internal/config"
	"user-service/internal/domain"
	"user-service/internal/repository"
	"user-service/internal/transport/kafka"
)

// Определения ошибок, возвращаемых сервисным слоем.
var (
	ErrUserNotFound             = errors.New("user not found")
	ErrInvalidCredentials       = errors.New("invalid credentials")
	ErrUserAlreadyExists        = errors.New("user with this email or username already exists")
	ErrPasswordComplexity       = errors.New("password must be at least 8-50 characters long and contain at least one uppercase letter, one lowercase letter, one digit, and one special character")
	ErrConfirmationTokenInvalid = errors.New("invalid or expired confirmation token")
	ErrResetTokenInvalid        = errors.New("invalid or expired reset password token")
	ErrRefreshTokenInvalid      = errors.New("invalid or expired refresh token")
	ErrUserNotConfirmed         = errors.New("user email not confirmed")
	ErrInvalidToken             = errors.New("invalid token")
	ErrTokenExpired             = errors.New("token expired")
)

// Регулярные выражения для валидации сложности пароля.
var (
	digitRegex       = regexp.MustCompile(`[0-9]`)
	lowerRegex       = regexp.MustCompile(`[a-z]`)
	upperRegex       = regexp.MustCompile(`[A-Z]`)
	specialCharRegex = regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{}|;':",./<>?]`)
)

// Типы уведомлений для Kafka.
const (
	NotificationTypeRegistrationConfirmation = "registration_confirmation"
	NotificationTypePasswordReset            = "password_reset"
	NotificationTypeEmailUpdateConfirmation  = "email_update_confirmation"
	NotificationTypePasswordChanged          = "password_changed"
)

// Tokens представляет пару access и refresh токенов.
type Tokens struct {
	AccessToken  string
	RefreshToken string
}

// UserService определяет интерфейс для управления бизнес-логикой пользователей.
type UserService interface {
	RegisterUser(ctx context.Context, username, email, password string) (*domain.User, error)
	ConfirmUserRegistration(ctx context.Context, token string) error
	LoginUser(ctx context.Context, email, password string) (*Tokens, error)
	RefreshToken(ctx context.Context, token string) (*Tokens, error)
	RequestPasswordReset(ctx context.Context, email string) error
	ConfirmPasswordReset(ctx context.Context, token, newPassword string) error
	UpdateUserEmail(ctx context.Context, userID, newEmail string) error
	UpdateUserUsername(ctx context.Context, userID, newUsername string) error
	GetUser(ctx context.Context, userID string) (*domain.User, error)
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

type userService struct {
	cfg          *config.Config
	db           *gorm.DB
	kProducer    *kafka.KafkaProducer
	log          *slog.Logger
	tokenManager auth.TokenManager
}

// NewUserService создает новый экземпляр UserService.
func NewUserService(cfg *config.Config, db *gorm.DB, kProducer *kafka.KafkaProducer, log *slog.Logger, tm auth.TokenManager) UserService {
	return &userService{
		cfg:          cfg,
		db:           db,
		kProducer:    kProducer,
		log:          log,
		tokenManager: tm,
	}
}

// validatePasswordComplexity проверяет пароль на соответствие требованиям сложности.
func validatePasswordComplexity(password string) error {
	if len(password) < 8 || len(password) > 50 {
		return ErrPasswordComplexity
	}
	if !digitRegex.MatchString(password) {
		return ErrPasswordComplexity
	}
	if !lowerRegex.MatchString(password) {
		return ErrPasswordComplexity
	}
	if !upperRegex.MatchString(password) {
		return ErrPasswordComplexity
	}
	if !specialCharRegex.MatchString(password) {
		return ErrPasswordComplexity
	}
	return nil
}

func (s *userService) hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashedPassword), nil
}

func (s *userService) generateConfirmationToken(log *slog.Logger) (string, error) {
	token, err := s.tokenManager.GenerateSecureRandomToken(int64(s.cfg.Token.ConfirmationLength))
	if err != nil {
		log.Error("failed to generate confirmation token", slog.String("error", err.Error()))
		return "", fmt.Errorf("failed to generate confirmation token: %w", err)
	}
	return token, nil
}

// RegisterUser регистрирует нового пользователя.
func (s *userService) RegisterUser(ctx context.Context, username, email, password string) (*domain.User, error) {
	const op = "service.RegisterUser"
	log := s.log.With(slog.String("op", op), slog.String("email", email), slog.String("username", username))

	if err := validatePasswordComplexity(password); err != nil {
		log.Warn("invalid password complexity")
		return nil, err
	}

	hashedPassword, err := s.hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	confirmationToken, err := s.generateConfirmationToken(log)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user := &domain.User{
		Username:          username,
		Email:             email,
		PasswordHash:      hashedPassword,
		IsConfirmed:       false,
		ConfirmationToken: confirmationToken,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)

		if err := txRepo.CreateUser(ctx, user); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrUserAlreadyExists
			}
			return err
		}

		notificationMsg := kafka.NotificationMessage{
			UserID: user.ID,
			Email:  user.Email,
			Type:   NotificationTypeRegistrationConfirmation,
			Token:  user.ConfirmationToken,
		}
		if err := s.kProducer.SendMessage(ctx, notificationMsg); err != nil {
			log.Error("failed to send kafka message for registration confirmation", slog.String("error", err.Error()))
			return err
		}

		return nil
	})

	if err != nil {
		log.Error("failed to execute register transaction", slog.String("error", err.Error()))
		if errors.Is(err, ErrUserAlreadyExists) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user created successfully", slog.String("user_id", user.ID), slog.String("event", "user_registered"))
	return user, nil
}

// ChangePassword позволяет авторизованному пользователю сменить свой пароль.
func (s *userService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	const op = "service.ChangePassword"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID))

	// Проверка сложности нового пароля
	if err := validatePasswordComplexity(newPassword); err != nil {
		log.Warn("invalid new password complexity", slog.String("event", "change_password_failed"))
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)
		user, err := txRepo.GetUserByID(ctx, userID)
		if err != nil {
			log.Warn("user not found for password change", slog.String("event", "change_password_failed"))
			return ErrUserNotFound // Или более общий ErrInvalidCredentials
		}

		// Проверка старого пароля
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
			log.Warn("invalid old password provided", slog.String("event", "change_password_failed"))
			return ErrInvalidCredentials
		}

		// Хеширование нового пароля
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		// Обновление хеша пароля пользователя и аннулирование токена обновления
		user.PasswordHash = string(hashedPassword)
		user.RefreshToken = ""
		user.RefreshTokenExpires = time.Time{}
		if err := txRepo.UpdateUser(ctx, user); err != nil { // Используем общий UpdateUser
			return err
		}

		// Отправляем уведомление о смене пароля
		notificationMsg := kafka.NotificationMessage{
			UserID: user.ID,
			Email:  user.Email,
			Type:   NotificationTypePasswordChanged,
		}
		if err := s.kProducer.SendMessage(ctx, notificationMsg); err != nil {
			log.Error("failed to send kafka message for password changed notification", slog.String("error", err.Error()), slog.String("user_id", user.ID))
			return err // Return error to rollback transaction
		}

		log.Info("password changed successfully", slog.String("user_id", userID), slog.String("event", "password_changed"))
		return nil
	})
}

// ConfirmUserRegistration подтверждает регистрацию пользователя.
func (s *userService) ConfirmUserRegistration(ctx context.Context, token string) error {
	const op = "service.ConfirmRegistration"
	log := s.log.With(slog.String("op", op))

	return s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)
		user, err := txRepo.GetUserByConfirmationToken(ctx, token)
		if err != nil {
			log.Warn("invalid confirmation token", slog.String("token", token), slog.String("event", "registration_confirmation_failed"))
			return ErrConfirmationTokenInvalid
		}

		user.IsConfirmed = true
		user.ConfirmationToken = ""
		if err := txRepo.UpdateUser(ctx, user); err != nil {
			log.Error("failed to confirm user registration", slog.String("error", err.Error()), slog.String("user_id", user.ID), slog.String("event", "registration_confirmation_error"))
			return err
		}

		log.Info("user confirmed successfully", slog.String("user_id", user.ID), slog.String("event", "registration_confirmed"))
		return nil
	})
}

// LoginUser аутентифицирует пользователя и возвращает пару токенов.
func (s *userService) LoginUser(ctx context.Context, email, password string) (*Tokens, error) {
	const op = "service.LoginUser"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	repo := repository.NewUserRepository(s.db)
	user, err := repo.GetUserByEmail(ctx, email)
	if err != nil {
		log.Warn("user not found", slog.String("event", "login_failed"))
		return nil, ErrInvalidCredentials
	}

	if !user.IsConfirmed {
		log.Warn("user not confirmed", slog.String("user_id", user.ID), slog.String("event", "login_failed"))
		return nil, ErrUserNotConfirmed
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		log.Warn("invalid password", slog.String("user_id", user.ID), slog.String("event", "login_failed"))
		return nil, ErrInvalidCredentials
	}

	var accessToken, refreshToken string

	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)

		accessToken, err = s.tokenManager.GenerateAccessToken(user.ID)
		if err != nil {
			return err
		}

		refreshToken, err = s.tokenManager.GenerateSecureRandomToken(int64(s.cfg.Token.RefreshLength))
		if err != nil {
			return err
		}

		user.RefreshToken = refreshToken
		user.RefreshTokenExpires = time.Now().Add(s.cfg.JWT.RefreshTokenTTL)
		if err := txRepo.UpdateUser(ctx, user); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Error("failed to execute login transaction", slog.String("error", err.Error()), slog.String("user_id", user.ID), slog.String("event", "login_error"))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user logged in successfully", slog.String("user_id", user.ID), slog.String("event", "login_successful"))
	return &Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

// RefreshToken обновляет пару токенов.
func (s *userService) RefreshToken(ctx context.Context, token string) (*Tokens, error) {
	const op = "service.RefreshToken"
	log := s.log.With(slog.String("op", op))

	var user *domain.User // Объявляем user здесь, чтобы он был доступен после транзакции
	var accessToken, newRefreshToken string
	var err error

	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)
		user, err = txRepo.GetUserByRefreshToken(ctx, token)
		if err != nil {
			log.Warn("invalid refresh token", slog.String("event", "refresh_token_failed"))
			return ErrRefreshTokenInvalid
		}

		if user.RefreshTokenExpires.Before(time.Now()) {
			log.Warn("refresh token expired", slog.String("user_id", user.ID), slog.String("event", "refresh_token_failed"))
			return ErrRefreshTokenInvalid
		}

		accessToken, err = s.tokenManager.GenerateAccessToken(user.ID)
		if err != nil {
			return err
		}

		newRefreshToken, err = s.tokenManager.GenerateSecureRandomToken(int64(s.cfg.Token.RefreshLength))
		if err != nil {
			return err
		}

		user.RefreshToken = newRefreshToken
		user.RefreshTokenExpires = time.Now().Add(s.cfg.JWT.RefreshTokenTTL)
		if err := txRepo.UpdateUser(ctx, user); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Error("failed to execute refresh token transaction", slog.String("error", err.Error()), slog.String("event", "refresh_token_error"))
		return nil, err
	}

	log.Info("tokens refreshed successfully", slog.String("user_id", user.ID), slog.String("event", "refresh_token_successful"))
	return &Tokens{AccessToken: accessToken, RefreshToken: newRefreshToken}, nil
}

// RequestPasswordReset инициирует сброс пароля.
func (s *userService) RequestPasswordReset(ctx context.Context, email string) error {
	const op = "service.RequestPasswordReset"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	return s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)
		user, err := txRepo.GetUserByEmail(ctx, email)
		if err != nil {
			// ВАЖНО: Не возвращаем ошибку, чтобы не раскрывать существование email в системе.
			log.Warn("user not found for password reset, but not returning error to prevent email enumeration", slog.String("event", "password_reset_requested_for_non_existent_user"))
			return nil
		}

		resetToken, err := s.tokenManager.GenerateSecureRandomToken(int64(s.cfg.Token.ResetLength))
		if err != nil {
			return err
		}

		user.ResetPasswordToken = resetToken
		user.ResetPasswordExpires = time.Now().Add(time.Hour)

		if err := txRepo.UpdateUser(ctx, user); err != nil {
			return err
		}

		notificationMsg := kafka.NotificationMessage{
			UserID: user.ID,
			Email:  user.Email,
			Type:   NotificationTypePasswordReset,
			Token:  user.ResetPasswordToken,
		}
		if err := s.kProducer.SendMessage(ctx, notificationMsg); err != nil {
			log.Error("failed to send kafka message for password reset notification", slog.String("error", err.Error()), slog.String("user_id", user.ID))
			return err // Return error to rollback transaction
		}

		log.Info("password reset requested successfully", slog.String("user_id", user.ID), slog.String("event", "password_reset_requested"))
		return nil
	})
}

// ConfirmPasswordReset подтверждает сброс пароля и аннулирует все сессии.
func (s *userService) ConfirmPasswordReset(ctx context.Context, token, newPassword string) error {
	const op = "service.ConfirmPasswordReset"
	log := s.log.With(slog.String("op", op))

	// Проверка сложности нового пароля
	if err := validatePasswordComplexity(newPassword); err != nil {
		log.Warn("invalid new password complexity", slog.String("event", "password_reset_failed"))
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)
		user, err := txRepo.GetUserByResetToken(ctx, token)
		if err != nil {
			log.Warn("invalid reset token", slog.String("event", "password_reset_failed"))
			return ErrResetTokenInvalid
		}

		if user.ResetPasswordExpires.Before(time.Now()) {
			log.Warn("reset token expired", slog.String("user_id", user.ID), slog.String("event", "password_reset_failed"))
			return ErrResetTokenInvalid
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		user.PasswordHash = string(hashedPassword)
		user.ResetPasswordToken = ""
		user.ResetPasswordExpires = time.Time{}
		// ВАЖНО: Аннулируем все сессии, очищая refresh token.
		user.RefreshToken = ""
		user.RefreshTokenExpires = time.Time{}

		if err := txRepo.UpdateUser(ctx, user); err != nil {
			return err
		}

		notificationMsg := kafka.NotificationMessage{
			UserID: user.ID,
			Email:  user.Email, // Email пользователя для уведомления
			Type:   NotificationTypePasswordChanged,
		}
		if err := s.kProducer.SendMessage(ctx, notificationMsg); err != nil {
			log.Error("failed to send kafka message for password changed notification", slog.String("error", err.Error()), slog.String("user_id", user.ID))
			return err // Return error to rollback transaction
		}

		log.Info("password reset confirmed, all sessions invalidated", slog.String("user_id", user.ID), slog.String("event", "password_reset_successful"))
		return nil
	})
}

// UpdateUserEmail обновляет email пользователя и сбрасывает подтверждение.
func (s *userService) UpdateUserEmail(ctx context.Context, userID, newEmail string) error {
	const op = "service.UpdateUserEmail"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID), slog.String("new_email", newEmail))

	newConfirmationToken, err := s.tokenManager.GenerateSecureRandomToken(int64(s.cfg.Token.ConfirmationLength))
	if err != nil {
		log.Error("failed to generate confirmation token", slog.String("error", err.Error()))
		return fmt.Errorf("%s: %w", op, err)
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)

		err := txRepo.UpdateUserEmailAndResetConfirmation(ctx, userID, newEmail, newConfirmationToken)
		if err == nil {
			return nil // Успех
		}

		// Анализ ошибки
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found for email update", slog.String("event", "email_update_failed"))
			return ErrUserNotFound
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			log.Warn("email already taken", slog.String("event", "email_update_failed"))
			return ErrUserAlreadyExists
		}

		log.Error("failed to update user email", slog.String("error", err.Error()))
		return err // Возвращаем исходную ошибку, если она другого типа
	})

	if err != nil {
		// Ошибки уже залогированы внутри транзакции, просто возвращаем их как бизнес-ошибки
		return err
	}

	// Отправляем уведомление только в случае полного успеха транзакции
	notificationMsg := kafka.NotificationMessage{
		UserID: userID,
		Email:  newEmail,
		Type:   NotificationTypeEmailUpdateConfirmation,
		Token:  newConfirmationToken,
	}
	if err := s.kProducer.SendMessage(ctx, notificationMsg); err != nil {
		log.Error("failed to send kafka message for email update confirmation", slog.String("error", err.Error()), slog.String("user_id", userID))
		return err // Return error to rollback transaction
	}
	return nil
}

// UpdateUserUsername обновляет имя пользователя.
func (s *userService) UpdateUserUsername(ctx context.Context, userID, newUsername string) error {
	const op = "service.UpdateUserUsername"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID), slog.String("new_username", newUsername))

	return s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewUserRepository(tx)

		// Пытаемся обновить пользователя
		err := txRepo.UpdateUsername(ctx, userID, newUsername)
		if err == nil {
			return nil // Успешно обновлено
		}

		// Если произошла ошибка, анализируем ее
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found for username update", slog.String("event", "username_update_failed"))
			return ErrUserNotFound
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			log.Warn("username already taken", slog.String("event", "username_update_failed"))
			return ErrUserAlreadyExists
		}

		log.Error("failed to update username", slog.String("error", err.Error()))
		return err
	})
}

// GetUser получает информацию о пользователе по его ID.
func (s *userService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	const op = "service.GetUser"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID))
	repo := repository.NewUserRepository(s.db)
	user, err := repo.GetUserByID(ctx, userID)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found", slog.String("event", "get_user_failed"))
			return nil, ErrUserNotFound
		}

		log.Error("failed to get user", slog.String("error", err.Error()))
		return nil, err
	}

	log.Info("user retrieved successfully", slog.String("event", "get_user_successful"))
	return user, nil
}
