// Package utils provides utility functions for the API Gateway.
package utils

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HandleGRPCError translates gRPC errors to appropriate HTTP responses.
func HandleGRPCError(c *gin.Context, log *slog.Logger, op string, err error) {
	st, ok := status.FromError(err)
	if !ok {
		log.Error("unknown gRPC error", slog.String("op", op), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	switch st.Code() {
	case codes.InvalidArgument:
		log.Warn("invalid argument", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
	case codes.NotFound:
		log.Warn("not found", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
	case codes.PermissionDenied:
		log.Warn("permission denied", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
	case codes.Unauthenticated:
		log.Warn("unauthenticated", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
	case codes.AlreadyExists:
		log.Warn("already exists", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
	default:
		log.Error("internal gRPC error", slog.String("op", op), slog.String("error", st.Message()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	}
}
