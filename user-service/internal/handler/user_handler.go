package handler

import (
	"context"
	"errors"
	"log/slog"

	"user-service/internal/auth"
	"user-service/internal/handler/middleware"
	"user-service/internal/service"
	pb "user-service/pkg/user_service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UserServer is the gRPC server for the UserService.
type UserServer struct {
	pb.UnimplementedUserServiceServer
	service           service.UserService
	auth              auth.TokenManager
	log               *slog.Logger
	accessibleMethods map[string]bool // For accessible methods
}

// NewUserServer creates a new instance of UserServer.
func NewUserServer(s service.UserService, tm auth.TokenManager, log *slog.Logger) *UserServer {
	return &UserServer{
		service: s,
		auth:    tm,
		log:     log,
		accessibleMethods: map[string]bool{ // Public methods for AuthInterceptor
			"/user_service.UserService/Register":             true,
			"/user_service.UserService/Login":                true,
			"/user_service.UserService/ConfirmRegistration":  true,
			"/user_service.UserService/RequestPasswordReset": true,
			"/user_service.UserService/ConfirmPasswordReset": true,
			"/user_service.UserService/RefreshToken":         true,
		},
	}
}

// AccessibleMethods returns a map of accessible methods for the AuthInterceptor.
func (s *UserServer) AccessibleMethods() map[string]bool {
	return s.accessibleMethods
}

// loggerFromCtx extracts the logger from the gRPC context.
func (s *UserServer) loggerFromCtx(ctx context.Context) *slog.Logger {
	if log, ok := ctx.Value("logger").(*slog.Logger); ok {
		return log
	}
	return s.log // Fallback to default server logger
}

// handleServiceError translates service-layer errors into gRPC status errors.
func (s *UserServer) handleServiceError(log *slog.Logger, op string, err error) error {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return status.Errorf(codes.NotFound, "%v", err)
	case errors.Is(err, service.ErrUserAlreadyExists):
		return status.Errorf(codes.AlreadyExists, "%v", err)
	case errors.Is(err, service.ErrInvalidCredentials):
		return status.Errorf(codes.Unauthenticated, "%v", err)
	case errors.Is(err, service.ErrInvalidToken):
		return status.Errorf(codes.InvalidArgument, "%v", err)
	case errors.Is(err, service.ErrTokenExpired):
		return status.Errorf(codes.Unauthenticated, "%v", err)
	default:
		log.Error("internal service error", slog.String("op", op), slog.String("error", err.Error()))
		return status.Errorf(codes.Internal, "internal server error")
	}
}

// Register handles user registration.
func (s *UserServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	const op = "handler.Register"
	log := s.loggerFromCtx(ctx)
	log.Info("processing register request")

	user, err := s.service.RegisterUser(ctx, req.GetUsername(), req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	log.Info("user registered successfully", slog.String("user_id", user.ID))
	return &pb.RegisterResponse{
		UserId:  user.ID,
		Message: "User registered successfully. Confirmation email sent.",
	}, nil
}

// ConfirmRegistration handles user email confirmation.
func (s *UserServer) ConfirmRegistration(ctx context.Context, req *pb.ConfirmRegistrationRequest) (*pb.ConfirmRegistrationResponse, error) {
	const op = "handler.ConfirmRegistration"
	log := s.loggerFromCtx(ctx)
	log.Info("processing confirm registration request")

	err := s.service.ConfirmUserRegistration(ctx, req.GetConfirmationToken())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	log.Info("user registration confirmed successfully")
	return &pb.ConfirmRegistrationResponse{Message: "Email confirmed successfully."}, nil
}

// Login handles user login and token generation.
func (s *UserServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	const op = "handler.Login"
	log := s.loggerFromCtx(ctx)
	log.Info("processing login request")

	tokens, err := s.service.LoginUser(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	log.Info("user logged in successfully")
	return &pb.LoginResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

// RefreshToken handles token refreshing.
func (s *UserServer) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	const op = "handler.RefreshToken"
	log := s.loggerFromCtx(ctx)
	log.Info("processing refresh token request")

	tokens, err := s.service.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	log.Info("token refreshed successfully")
	return &pb.RefreshTokenResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

// RequestPasswordReset handles password reset request.
func (s *UserServer) RequestPasswordReset(ctx context.Context, req *pb.RequestPasswordResetRequest) (*pb.RequestPasswordResetResponse, error) {
	const op = "handler.RequestPasswordReset"
	log := s.loggerFromCtx(ctx)
	log.Info("processing request password reset")

	err := s.service.RequestPasswordReset(ctx, req.GetEmail())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.RequestPasswordResetResponse{Message: "Password reset instructions sent to your email."}, nil
}

// ConfirmPasswordReset handles password reset confirmation.
func (s *UserServer) ConfirmPasswordReset(ctx context.Context, req *pb.ConfirmPasswordResetRequest) (*pb.ConfirmPasswordResetResponse, error) {
	const op = "handler.ConfirmPasswordReset"
	log := s.loggerFromCtx(ctx)
	log.Info("processing confirm password reset")

	err := s.service.ConfirmPasswordReset(ctx, req.GetResetToken(), req.GetNewPassword())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.ConfirmPasswordResetResponse{Message: "Password reset successfully."}, nil
}

// UpdateEmail handles user email update.
func (s *UserServer) UpdateEmail(ctx context.Context, req *pb.UpdateEmailRequest) (*pb.UpdateEmailResponse, error) {
	const op = "handler.UpdateEmail"
	log := s.loggerFromCtx(ctx)

	userID, ok := ctx.Value(middleware.UserIDKey).(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user ID not found in context")
	}

	log = log.With(slog.String("user_id", userID))
	log.Info("processing update email request")

	err := s.service.UpdateUserEmail(ctx, userID, req.GetNewEmail())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.UpdateEmailResponse{Message: "Email updated successfully. Confirmation email sent."}, nil
}

// UpdateUsername handles user username update.
func (s *UserServer) UpdateUsername(ctx context.Context, req *pb.UpdateUsernameRequest) (*pb.UpdateUsernameResponse, error) {
	const op = "handler.UpdateUsername"
	log := s.loggerFromCtx(ctx)

	userID, ok := ctx.Value(middleware.UserIDKey).(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user ID not found in context")
	}

	log = log.With(slog.String("user_id", userID))
	log.Info("processing update username request")

	err := s.service.UpdateUserUsername(ctx, userID, req.GetNewUsername())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.UpdateUsernameResponse{Message: "Username updated successfully."}, nil
}

// GetUser handles fetching user details.
func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	const op = "handler.GetUser"
	log := s.loggerFromCtx(ctx)
	log.Info("processing get user request", slog.String("user_id", req.GetUserId()))

	user, err := s.service.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.GetUserResponse{
		UserId:   user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}

// ChangePassword handles user password change.
func (s *UserServer) ChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error) {
	const op = "handler.ChangePassword"
	log := s.loggerFromCtx(ctx)

	userID, ok := ctx.Value(middleware.UserIDKey).(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user ID not found in context")
	}

	log = log.With(slog.String("user_id", userID))
	log.Info("processing change password request")

	err := s.service.ChangePassword(ctx, userID, req.GetOldPassword(), req.GetNewPassword())
	if err != nil {
		return nil, s.handleServiceError(log, op, err)
	}

	return &pb.ChangePasswordResponse{Message: "Password changed successfully."}, nil
}
