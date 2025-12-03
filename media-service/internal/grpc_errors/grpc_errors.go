// Package grpc_errors provides helper functions for creating gRPC status errors.
package grpc_errors

import (
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NewInternalError creates a new gRPC internal error with logging.
func NewInternalError(log *slog.Logger, op string, err error, msg string) error {
	log.Error(msg, slog.String("op", op), slog.String("error", err.Error()))
	return status.Errorf(codes.Internal, "internal server error")
}

// NewInvalidArgumentError creates a new gRPC invalid argument error with logging.
func NewInvalidArgumentError(log *slog.Logger, op string, err error, msg string) error {
	log.Warn(msg, slog.String("op", op), slog.String("error", err.Error()))
	return status.Errorf(codes.InvalidArgument, "invalid argument")
}

// NewNotFoundError creates a new gRPC not found error with logging.
func NewNotFoundError(log *slog.Logger, op string, err error, msg string) error {
	log.Warn(msg, slog.String("op", op), slog.String("error", err.Error()))
	return status.Errorf(codes.NotFound, "not found")
}

// NewPermissionDeniedError creates a new gRPC permission denied error with logging.
func NewPermissionDeniedError(log *slog.Logger, op string, err error, msg string) error {
	log.Warn(msg, slog.String("op", op), slog.String("error", err.Error()))
	return status.Errorf(codes.PermissionDenied, "permission denied")
}

// NewUnauthenticatedError creates a new gRPC unauthenticated error with logging.
func NewUnauthenticatedError(log *slog.Logger, op string, err error, msg string) error {
	log.Warn(msg, slog.String("op", op), slog.String("error", err.Error()))
	return status.Errorf(codes.Unauthenticated, "unauthenticated")
}
