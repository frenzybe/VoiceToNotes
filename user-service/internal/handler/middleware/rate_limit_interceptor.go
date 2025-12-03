// Package middleware provides gRPC interceptors for the user-service.
package middleware

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RateLimitInterceptor returns a new unary server interceptor that performs rate limiting.
// It uses a per-client (IP-based) rate limiter.
func RateLimitInterceptor(log *slog.Logger, rps int, burst time.Duration) grpc.UnaryServerInterceptor {
	// A map to store rate limiters for each client.
	// In a real-world scenario, this should be backed by a persistent store (e.g., Redis)
	// and handle cleanup of old limiters.
	// For simplicity, we'll use an in-memory map.
	clients := make(map[string]*rate.Limiter)
	mu := &sync.Mutex{}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		const op = "middleware.RateLimitInterceptor"

		// Extract client IP address (or other identifier) from context/metadata
		// This is a placeholder; real-world IP extraction can be complex
		// For now, we'll use a dummy client ID.
		clientID := "anonymous_client" // TODO: Extract actual client IP or user ID from context

		limiter, exists := func() (*rate.Limiter, bool) {
			mu.Lock()
			defer mu.Unlock()
			l, ok := clients[clientID]
			return l, ok
		}()

		if !exists {
			mu.Lock()
			defer mu.Unlock()
			limiter = rate.NewLimiter(rate.Limit(rps), int(rps/2)) // rps and half burst size
			clients[clientID] = limiter
			log.Debug("new rate limiter created", slog.String("client_id", clientID), slog.Float64("rps", float64(rps)))
		}

		if !limiter.Allow() {
			log.Warn("rate limit exceeded", slog.String("client_id", clientID), slog.String("method", info.FullMethod))
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded for client %s", clientID)
		}

		log.Debug("rate limit allowed", slog.String("client_id", clientID), slog.String("method", info.FullMethod))
		return handler(ctx, req)
	}
}
