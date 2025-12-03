// Package service provides the business logic for the media-service.
package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"media-service/internal/config"
	"media-service/internal/domain"
	"media-service/internal/grpc_errors"
	"media-service/internal/repository"
	"media-service/internal/storage"
	pb "media-service/pkg/media_service"
)

// MediaService defines the interface for the media service business logic.
type MediaService interface {
	UploadMedia(stream pb.MediaService_UploadMediaServer, userID string) error
	GetMediaList(ctx context.Context, userID string, page, pageSize int) (*pb.GetMediaListResponse, error)
	GetMediaRecord(ctx context.Context, fileID, userID string) (*domain.Recording, error)
	DeleteMediaRecord(ctx context.Context, fileID, userID string) error
	DownloadMedia(ctx context.Context, fileID, userID string) (*minio.Object, *domain.Recording, error)
}

type mediaService struct {
	cfg           *config.Config
	log           *slog.Logger
	repo          repository.RecordingRepository
	storageClient storage.Client
}

// NewMediaService creates a new instance of MediaService.
func NewMediaService(cfg *config.Config, log *slog.Logger, repo repository.RecordingRepository, storageClient storage.Client) MediaService {
	return &mediaService{
		cfg:           cfg,
		log:           log,
		repo:          repo,
		storageClient: storageClient,
	}
}

// UploadMedia handles streaming a media file to storage and saving its metadata.
func (s *mediaService) UploadMedia(stream pb.MediaService_UploadMediaServer, userID string) error {
	const op = "service.UploadMedia"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID))

	metadata, err := s.receiveMetadata(stream, log)
	if err != nil {
		return err
	}

	fileName := metadata.FileName
	contentType := metadata.ContentType
	log = log.With(slog.String("file_name", fileName), slog.String("content_type", contentType))

	fileID := uuid.New().String()
	bucketName := s.cfg.MinIO.Bucket

	pr, pw := io.Pipe()
	defer s.closePipe(pr, "pipe reader")
	defer s.closePipe(pw, "pipe writer")

	go s.streamMediaToPipe(stream, pw, log)

	_, err = s.storageClient.PutObject(stream.Context(), bucketName, fileID, contentType, pr, -1)
	if err != nil {
		return grpc_errors.NewInternalError(log, op, err, "failed to upload to minio")
	}

	if err := s.createRecordingRecord(userID, fileName, fileID, contentType, log); err != nil {
		return err
	}

	res := &pb.UploadMediaResponse{
		FileId:  fileID,
		Message: "File uploaded successfully",
	}

	if err := stream.SendAndClose(res); err != nil {
		return grpc_errors.NewInternalError(log, op, err, "failed to send and close stream")
	}

	log.Info("file uploaded successfully", slog.String("file_id", fileID))
	return nil
}
func (s *mediaService) receiveMetadata(stream pb.MediaService_UploadMediaServer, log *slog.Logger) (*pb.UploadMediaMetadata, error) {
	const op = "service.receiveMetadata"
	req, err := stream.Recv()
	if err != nil {
		return nil, grpc_errors.NewInvalidArgumentError(log, op, err, "failed to receive initial upload request")
	}

	metadata := req.GetMetadata()
	if metadata == nil {
		return nil, status.Errorf(codes.InvalidArgument, "first message must be metadata") // This is a client-side error, no need to log
	}
	return metadata, nil
}

func (s *mediaService) createRecordingRecord(userID, fileName, fileID, contentType string, log *slog.Logger) error {
	const op = "service.createRecordingRecord"
	recording := &domain.Recording{
		UserID:      userID,
		FileName:    fileName,
		FileID:      fileID,
		ContentType: contentType,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreateRecording(recording); err != nil {
		return grpc_errors.NewInternalError(log, op, err, "failed to create recording record")
	}
	return nil
}

func (s *mediaService) streamMediaToPipe(stream pb.MediaService_UploadMediaServer, pw *io.PipeWriter, log *slog.Logger) {
	defer s.closePipe(pw, "pipe writer in goroutine")

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Error("failed to receive chunk", slog.String("error", err.Error()))
			if err := pw.CloseWithError(err); err != nil {
				log.Error("failed to close pipe writer with error", slog.String("error", err.Error()))
			}
			return
		}
		chunk := req.GetChunk()
		if _, err := pw.Write(chunk); err != nil {
			log.Error("failed to write chunk to pipe", slog.String("error", err.Error()))
			if err := pw.CloseWithError(err); err != nil {
				log.Error("failed to close pipe writer with error", slog.String("error", err.Error()))
			}
			return
		}
	}
}

// GetMediaList retrieves a list of recordings for a user.
func (s *mediaService) GetMediaList(ctx context.Context, userID string, page, pageSize int) (*pb.GetMediaListResponse, error) {
	const op = "service.GetMediaList"
	log := s.log.With(slog.String("op", op), slog.String("user_id", userID))

	recordings, err := s.repo.ListRecordingsByUserID(userID, page, pageSize)
	if err != nil {
		return nil, grpc_errors.NewInternalError(log, op, err, "failed to list recordings")
	}

	var pbRecords []*pb.MediaRecord
	for _, rec := range recordings {
		pbRecords = append(pbRecords, &pb.MediaRecord{
			Id:          fmt.Sprintf("%d", rec.ID),
			UserId:      rec.UserID,
			FileName:    rec.FileName,
			FileId:      rec.FileID,
			ContentType: rec.ContentType,
			CreatedAt:   timestamppb.New(rec.CreatedAt),
		})
	}

	return &pb.GetMediaListResponse{Records: pbRecords}, nil
}

// GetMediaRecord retrieves a single recording's metadata by its file ID.
func (s *mediaService) GetMediaRecord(ctx context.Context, fileID, userID string) (*domain.Recording, error) {
	const op = "service.GetMediaRecord"
	log := s.log.With(slog.String("op", op), slog.String("file_id", fileID), slog.String("user_id", userID))

	recording, err := s.repo.GetRecordingByFileID(fileID, userID)
	if err != nil {
		return nil, grpc_errors.NewNotFoundError(log, op, err, "failed to get recording by file id")
	}

	return recording, nil
}

// DeleteMediaRecord deletes a recording's metadata and its file from storage.
func (s *mediaService) DeleteMediaRecord(ctx context.Context, fileID, userID string) error {
	const op = "service.DeleteMediaRecord"
	log := s.log.With(slog.String("op", op), slog.String("file_id", fileID), slog.String("user_id", userID))

	_, err := s.repo.GetRecordingByFileID(fileID, userID)
	if err != nil {
		return grpc_errors.NewNotFoundError(log, op, err, "failed to get recording for deletion")
	}

	err = s.storageClient.RemoveObject(ctx, s.cfg.MinIO.Bucket, fileID)
	if err != nil {
		return grpc_errors.NewInternalError(log, op, err, "failed to delete object from minio")
	}

	if err := s.repo.DeleteRecordingByFileID(fileID); err != nil {
		return grpc_errors.NewInternalError(log, op, err, "failed to delete recording record")
	}

	log.Info("media record deleted successfully")
	return nil
}

// DownloadMedia retrieves an object from storage for streaming.
func (s *mediaService) DownloadMedia(ctx context.Context, fileID, userID string) (*minio.Object, *domain.Recording, error) {
	const op = "service.DownloadMedia"
	log := s.log.With(slog.String("op", op), slog.String("file_id", fileID), slog.String("user_id", userID))

	recording, err := s.repo.GetRecordingByFileID(fileID, userID)
	if err != nil {
		return nil, nil, grpc_errors.NewNotFoundError(log, op, err, "failed to get recording for download")
	}

	object, err := s.storageClient.GetObject(ctx, s.cfg.MinIO.Bucket, fileID)
	if err != nil {
		return nil, nil, grpc_errors.NewInternalError(log, op, err, "failed to get object from minio")
	}

	return object, recording, nil
}

func (s *mediaService) closePipe(pipe io.Closer, pipeName string) {
	if err := pipe.Close(); err != nil {
		s.log.Error("failed to close pipe", slog.String("pipe_name", pipeName), slog.String("error", err.Error()))
	}
}
