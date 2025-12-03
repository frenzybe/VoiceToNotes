// Package domain provides the domain models for the notification-service.
package domain

// Notification defines the structure of a notification.
type Notification struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"` // e.g., "registration_confirmation", "password_reset"
	Token  string `json:"token,omitempty"`
}
