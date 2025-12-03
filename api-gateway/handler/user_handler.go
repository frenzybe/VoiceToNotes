package handler

import (
	"log/slog"
	"net/http"

	"api-gateway/internal/utils" // Import the new utils package
	"api-gateway/pkg/user_service"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/metadata"
)

// UserHandler обрабатывает HTTP-запросы, связанные с пользователями.
type UserHandler struct {
	Client user_service.UserServiceClient
	log    *slog.Logger
}

// NewUserHandler создает новый экземпляр UserHandler.
func NewUserHandler(client user_service.UserServiceClient, log *slog.Logger) *UserHandler {
	return &UserHandler{Client: client, log: log}
}

// RegisterRequest определяет структуру для запроса на регистрацию.
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register вызывает gRPC-метод Register у user-service.
func (h *UserHandler) Register(c *gin.Context) {
	const op = "handler.Register"
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for register request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &user_service.RegisterRequest{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}

	res, err := h.Client.Register(c.Request.Context(), grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("user registered successfully", slog.String("op", op), slog.String("user_id", res.GetUserId()))
	c.JSON(http.StatusCreated, res)
}

// LoginRequest определяет структуру для запроса на вход.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login вызывает gRPC-метод Login у user-service.
func (h *UserHandler) Login(c *gin.Context) {
	const op = "handler.Login"
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for login request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &user_service.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	res, err := h.Client.Login(c.Request.Context(), grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("user logged in successfully", slog.String("op", op))
	c.JSON(http.StatusOK, res)
}

// GetUser обрабатывает запрос на получение данных текущего пользователя.
func (h *UserHandler) GetUser(c *gin.Context) {
	const op = "handler.GetUser"
	userID, exists := c.Get("userID")
	if !exists {
		h.log.Error("userID not found in context", slog.String("op", op))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		h.log.Error("userID in context is not a string", slog.String("op", op))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID format in context"})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		h.log.Warn("get user request missing Authorization header", slog.String("op", op))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
		return
	}

	md := metadata.Pairs("authorization", authHeader)
	ctx := metadata.NewOutgoingContext(c.Request.Context(), md)

	grpcRequest := &user_service.GetUserRequest{
		UserId: userIDStr,
	}

	res, err := h.Client.GetUser(ctx, grpcRequest) // Используем модифицированный контекст
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("user retrieved successfully", slog.String("op", op), slog.String("user_id", userIDStr))
	c.JSON(http.StatusOK, res)
}

// ConfirmRegistrationRequest определяет структуру для запроса на подтверждение регистрации.
type ConfirmRegistrationRequest struct {
	ConfirmationToken string `json:"confirmation_token" binding:"required"`
}

// ConfirmRegistration вызывает gRPC-метод ConfirmRegistration у user-service.
func (h *UserHandler) ConfirmRegistration(c *gin.Context) {
	const op = "handler.ConfirmRegistration"
	var req ConfirmRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for confirm registration request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &user_service.ConfirmRegistrationRequest{
		ConfirmationToken: req.ConfirmationToken,
	}

	res, err := h.Client.ConfirmRegistration(c.Request.Context(), grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("registration confirmed successfully", slog.String("op", op))
	c.JSON(http.StatusOK, res)
}

// ChangePasswordRequest определяет структуру для запроса на смену пароля.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ChangePassword вызывает gRPC-метод ChangePassword у user-service.
func (h *UserHandler) ChangePassword(c *gin.Context) {
	const op = "handler.ChangePassword"
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for change password request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		h.log.Warn("change password request missing Authorization header", slog.String("op", op))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
		return
	}

	md := metadata.Pairs("authorization", authHeader)
	ctx := metadata.NewOutgoingContext(c.Request.Context(), md)

	grpcRequest := &user_service.ChangePasswordRequest{
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	}

	res, err := h.Client.ChangePassword(ctx, grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("password changed successfully", slog.String("op", op))
	c.JSON(http.StatusOK, res)
}

// RequestPasswordResetRequest определяет структуру для запроса на сброс пароля.
type RequestPasswordResetRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// RequestPasswordReset вызывает gRPC-метод RequestPasswordReset у user-service.
func (h *UserHandler) RequestPasswordReset(c *gin.Context) {
	const op = "handler.RequestPasswordReset"
	var req RequestPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for request password reset", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &user_service.RequestPasswordResetRequest{
		Email: req.Email,
	}

	res, err := h.Client.RequestPasswordReset(c.Request.Context(), grpcRequest)
	if err != nil {
		// user-service всегда возвращает успешный ответ, чтобы не раскрывать существование email.
		// Поэтому мы просто логируем ошибку, если она есть, но всегда возвращаем HTTP 200.
		h.log.Error("gRPC error during password reset request, but returning success to client", slog.String("op", op), slog.String("error", err.Error()))
	}

	// Всегда возвращаем HTTP 200, чтобы не раскрывать существование email.
	c.JSON(http.StatusOK, res)
}

// ConfirmPasswordResetRequest определяет структуру для запроса на подтверждение сброса пароля.
type ConfirmPasswordResetRequest struct {
	ResetToken  string `json:"reset_token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ConfirmPasswordReset вызывает gRPC-метод ConfirmPasswordReset у user-service.
func (h *UserHandler) ConfirmPasswordReset(c *gin.Context) {
	const op = "handler.ConfirmPasswordReset"
	var req ConfirmPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for confirm password reset request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	grpcRequest := &user_service.ConfirmPasswordResetRequest{
		ResetToken:  req.ResetToken,
		NewPassword: req.NewPassword,
	}

	res, err := h.Client.ConfirmPasswordReset(c.Request.Context(), grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("password reset confirmed successfully", slog.String("op", op))
	c.JSON(http.StatusOK, res)
}

// UpdateEmailRequest определяет структуру для запроса на смену email.
type UpdateEmailRequest struct {
	NewEmail string `json:"new_email" binding:"required,email"`
}

// UpdateEmail вызывает gRPC-метод UpdateEmail у user-service.
func (h *UserHandler) UpdateEmail(c *gin.Context) {
	const op = "handler.UpdateEmail"
	var req UpdateEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error("failed to bind json for update email request", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		h.log.Warn("update email request missing Authorization header", slog.String("op", op))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
		return
	}

	md := metadata.Pairs("authorization", authHeader)
	ctx := metadata.NewOutgoingContext(c.Request.Context(), md)

	grpcRequest := &user_service.UpdateEmailRequest{
		// user_id будет извлечен из JWT токена в user-service AuthInterceptor
		NewEmail: req.NewEmail,
	}

	res, err := h.Client.UpdateEmail(ctx, grpcRequest)
	if err != nil {
		utils.HandleGRPCError(c, h.log, op, err) // Use the helper
		return
	}

	h.log.Info("email updated successfully", slog.String("op", op))
	c.JSON(http.StatusOK, res)
}
