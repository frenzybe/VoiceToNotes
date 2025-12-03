// Package middleware provides gRPC interceptors for the media-service.
package middleware

import (
	"context"
	"log/slog"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// contextKey is a custom type for context keys to avoid collisions.
type contextKey string

// UserIDContextKey is the key used to store the user ID in the context.
const UserIDContextKey contextKey = "userID"

// wrappedStream wraps a grpc.ServerStream to override its context.
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the overridden context.
func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

func newWrappedStream(s grpc.ServerStream, ctx context.Context) grpc.ServerStream {
	return &wrappedStream{s, ctx}
}

// authenticate extracts the JWT from the context, validates it, and returns the user ID.
func authenticate(ctx context.Context, log *slog.Logger, jwtSecret string) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Warn("missing metadata from context")
		return "", status.Errorf(codes.Unauthenticated, "missing metadata")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		log.Warn("missing authorization header")
		return "", status.Errorf(codes.Unauthenticated, "missing authorization token")
	}

	tokenString := authHeaders[0]
	if !strings.HasPrefix(tokenString, "Bearer ") {
		log.Warn("invalid authorization header format")
		return "", status.Errorf(codes.Unauthenticated, "invalid authorization token format")
	}
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, status.Errorf(codes.Unauthenticated, "unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		log.Warn("invalid token", slog.String("error", err.Error()))
		return "", status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		log.Warn("invalid token claims or token is not valid")
		return "", status.Errorf(codes.Unauthenticated, "invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		log.Warn("user_id claim not found or not a string")
		return "", status.Errorf(codes.Unauthenticated, "invalid user ID claim")
	}

	return userID, nil
}

// AuthInterceptor is a gRPC unary interceptor that authenticates requests and injects the user ID into the context.
func AuthInterceptor(log *slog.Logger, jwtSecret string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		const op = "middleware.AuthInterceptor"
		log := log.With(slog.String("op", op), slog.String("method", info.FullMethod))

		// Skip authentication for health checks
		if info.FullMethod == "/grpc.health.v1.Health/Check" {
			return handler(ctx, req)
		}

		userID, err := authenticate(ctx, log, jwtSecret)
		if err != nil {
			return nil, err
		}

		newCtx := context.WithValue(ctx, UserIDContextKey, userID)
		log.Info("authenticated unary request", slog.String("user_id", userID))
		return handler(newCtx, req)
	}
}

// StreamAuthInterceptor is a gRPC stream interceptor that authenticates requests and injects the user ID into the context.
func StreamAuthInterceptor(log *slog.Logger, jwtSecret string) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		const op = "middleware.StreamAuthInterceptor"
		log := log.With(slog.String("op", op), slog.String("method", info.FullMethod))

		// Skip authentication for health checks (if any stream methods were for health)
		if info.FullMethod == "/grpc.health.v1.Health/Watch" {
			return handler(srv, ss)
		}

		userID, err := authenticate(ss.Context(), log, jwtSecret)
		if err != nil {
			return err
		}

		newCtx := context.WithValue(ss.Context(), UserIDContextKey, userID)
		wrapped := newWrappedStream(ss, newCtx)

		log.Info("authenticated stream request", slog.String("user_id", userID))
		return handler(srv, wrapped)
	}
}

// GetUserIDFromContext extracts the user ID from the given context.
func GetUserIDFromContext(ctx context.Context) (string, error) {
	userID, ok := ctx.Value(UserIDContextKey).(string)
	if !ok {
		return "", status.Errorf(codes.Unauthenticated, "user ID not found in context")
	}
	return userID, nil
}
