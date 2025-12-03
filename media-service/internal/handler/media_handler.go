// Package handler provides gRPC handlers for the media-service.
package handler

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"media-service/internal/handler/middleware"
	"media-service/internal/service"
	pb "media-service/pkg/media_service"
	// "media-service/internal/handler/middleware" // Will be needed for auth
)

// MediaHandler is the gRPC handler for the MediaService.
type MediaHandler struct {
	pb.UnimplementedMediaServiceServer
	service service.MediaService
	log     *slog.Logger
}

// NewMediaHandler creates a new instance of MediaHandler.
func NewMediaHandler(s service.MediaService, log *slog.Logger) *MediaHandler {
	return &MediaHandler{service: s, log: log}
}

// UploadMedia handles the gRPC streaming upload.
func (h *MediaHandler) UploadMedia(stream pb.MediaService_UploadMediaServer) error {
	const op = "handler.UploadMedia"
	log := h.log.With(slog.String("op", op))

	userID, err := middleware.GetUserIDFromContext(stream.Context())
	if err != nil {
		log.Warn("user ID not found in context", slog.String("error", err.Error()))
		return status.Errorf(codes.Unauthenticated, "unauthenticated")
	}
	log = log.With(slog.String("user_id", userID))

	log.Info("processing upload media stream")
	return h.service.UploadMedia(stream, userID)
}

// GetMediaList handles the gRPC request for a user's media list.
func (h *MediaHandler) GetMediaList(ctx context.Context, req *pb.GetMediaListRequest) (*pb.GetMediaListResponse, error) {
	const op = "handler.GetMediaList"
	log := h.log.With(slog.String("op", op))

	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		log.Warn("user ID not found in context", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Unauthenticated, "unauthenticated")
	}
	log = log.With(slog.String("user_id", userID))

	log.Info("processing get media list request")
	return h.service.GetMediaList(ctx, userID, int(req.GetPageNumber()), int(req.GetPageSize()))
}

// GetMediaRecord handles the gRPC request for a single media record.
func (h *MediaHandler) GetMediaRecord(ctx context.Context, req *pb.GetMediaRecordRequest) (*pb.MediaRecord, error) {
	const op = "handler.GetMediaRecord"
	log := h.log.With(slog.String("op", op), slog.String("file_id", req.GetFileId()))

	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		log.Warn("user ID not found in context", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Unauthenticated, "unauthenticated")
	}
	log = log.With(slog.String("user_id", userID))

	log.Info("processing get media record request")

	recording, err := h.service.GetMediaRecord(ctx, req.GetFileId(), userID)
	if err != nil {
		return nil, err // Errors are already gRPC status errors from the service layer
	}

	return &pb.MediaRecord{
		Id:          fmt.Sprintf("%d", recording.ID),
		UserId:      recording.UserID,
		FileName:    recording.FileName,
		FileId:      recording.FileID,
		ContentType: recording.ContentType,
		CreatedAt:   timestamppb.New(recording.CreatedAt),
	}, nil
}

// DeleteMediaRecord handles the gRPC request to delete a media record.
func (h *MediaHandler) DeleteMediaRecord(ctx context.Context, req *pb.DeleteMediaRecordRequest) (*pb.DeleteMediaRecordResponse, error) {
	const op = "handler.DeleteMediaRecord"
	log := h.log.With(slog.String("op", op), slog.String("file_id", req.GetFileId()))

	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		log.Warn("user ID not found in context", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Unauthenticated, "unauthenticated")
	}
	log = log.With(slog.String("user_id", userID))

	log.Info("processing delete media record request")

	err = h.service.DeleteMediaRecord(ctx, req.GetFileId(), userID)
	if err != nil {
		return nil, err // Errors are already gRPC status errors from the service layer
	}

	return &pb.DeleteMediaRecordResponse{Message: "Media record deleted successfully"}, nil
}

// DownloadMedia handles the gRPC streaming download.
func (h *MediaHandler) DownloadMedia(req *pb.DownloadMediaRequest, stream pb.MediaService_DownloadMediaServer) error {
	const op = "handler.DownloadMedia"
	log := h.log.With(slog.String("op", op), slog.String("file_id", req.GetFileId()))

	userID, err := middleware.GetUserIDFromContext(stream.Context())
	if err != nil {
		log.Warn("user ID not found in context", slog.String("error", err.Error()))
		return status.Errorf(codes.Unauthenticated, "unauthenticated")
	}
	log = log.With(slog.String("user_id", userID))

	log.Info("processing download media request")

	object, _, err := h.service.DownloadMedia(stream.Context(), req.GetFileId(), userID)
	if err != nil {
		return err // Errors are already gRPC status errors from the service layer
	}
	defer h.closePipe(object, "minio object")

	buf := make([]byte, 1024)
	for {
		n, err := object.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			return status.Errorf(codes.Internal, "failed to read from storage object: %v", err)
		}
		if err := stream.Send(&pb.DownloadMediaResponse{Chunk: buf[:n]}); err != nil {
			return status.Errorf(codes.Internal, "failed to send chunk: %v", err)
		}
	}

	return nil
}

func (h *MediaHandler) closePipe(pipe io.Closer, pipeName string) {
	if err := pipe.Close(); err != nil {
		h.log.Error("failed to close pipe", slog.String("pipe_name", pipeName), slog.String("error", err.Error()))
	}
}
