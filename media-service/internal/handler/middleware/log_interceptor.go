// Package middleware provides gRPC interceptors for the media-service.
package middleware

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
)

// LogInterceptor returns a new unary server interceptor that logs the gRPC calls.
func LogInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		start := time.Now()

		// Do not log the request body for streaming uploads to avoid huge logs
		if info.FullMethod != "/media_service.MediaService/UploadMedia" {
			log.Debug("gRPC call started",
				slog.String("method", info.FullMethod),
				slog.Any("request", req),
			)
		} else {
			log.Debug("gRPC stream call started", slog.String("method", info.FullMethod))
		}

		resp, err = handler(ctx, req)

		duration := time.Since(start)
		if err != nil {
			log.Error("gRPC call failed",
				slog.String("method", info.FullMethod),
				slog.Duration("duration", duration),
				slog.String("error", err.Error()),
			)
		} else {
			log.Debug("gRPC call finished",
				slog.String("method", info.FullMethod),
				slog.Duration("duration", duration),
			)
		}
		return resp, err
	}
}
