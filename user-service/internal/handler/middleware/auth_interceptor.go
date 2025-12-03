// Package middleware provides gRPC interceptors for the user-service.
package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// userCtxKey - ключ для хранения user_id в контексте
type userCtxKey string

const UserIDKey userCtxKey = "user_id"

// validateToken parses and validates the JWT token string.
func validateToken(tokenString string, jwtSecret []byte, log *slog.Logger) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		log.Warn("invalid token", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		log.Warn("invalid token claims or token is not valid")
		return nil, status.Errorf(codes.Unauthenticated, "invalid token claims")
	}

	return claims, nil
}

// AuthInterceptor is a gRPC unary interceptor that authenticates requests and injects the user ID into the context.
func AuthInterceptor(log *slog.Logger, jwtSecret []byte, accessibleMethods map[string]bool) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		log = log.With(slog.String("method", info.FullMethod))

		// Проверяем, является ли метод публичным (не требующим аутентификации)
		if accessibleMethods[info.FullMethod] {
			log.Debug("Public method, skipping auth")
			return handler(ctx, req)
		}

		log.Debug("Protected method, checking auth")

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			log.Warn("missing metadata")
			return nil, status.Errorf(codes.Unauthenticated, "missing metadata")
		}

		authHeader, ok := md["authorization"]
		if !ok || len(authHeader) == 0 {
			log.Warn("missing authorization header")
			return nil, status.Errorf(codes.Unauthenticated, "missing authorization header")
		}

		if !strings.HasPrefix(authHeader[0], "Bearer ") {
			log.Warn("invalid authorization header format")
			return nil, status.Errorf(codes.Unauthenticated, "invalid authorization header format")
		}

		tokenString := strings.TrimPrefix(authHeader[0], "Bearer ")

		claims, err := validateToken(tokenString, jwtSecret, log)
		if err != nil {
			return nil, err
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			log.Warn("invalid user_id in token claims")
			return nil, status.Errorf(codes.Unauthenticated, "invalid token claims")
		}

		log.Debug("user authenticated", slog.String("user_id", userID))
		// Добавляем user_id в контекст
		newCtx := context.WithValue(ctx, UserIDKey, userID)
		return handler(newCtx, req)
	}
}
