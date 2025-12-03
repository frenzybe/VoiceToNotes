// Package storage provides a client for interacting with a file storage service.
package storage

import (
	"context"
	"io"
	"log/slog"

	"media-service/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client defines the interface for a file storage client.
type Client interface {
	PutObject(ctx context.Context, bucketName, objectName, contentType string, reader io.Reader, objectSize int64) (minio.UploadInfo, error)
	GetObject(ctx context.Context, bucketName, objectName string) (*minio.Object, error)
	RemoveObject(ctx context.Context, bucketName, objectName string) error
}

type minioClient struct {
	client *minio.Client
	log    *slog.Logger
}

// NewMinIOClient creates and initializes a new MinIO client.
func NewMinIOClient(cfg *config.MinIOConfig, log *slog.Logger) (Client, error) {
	const op = "storage.NewMinIOClient"
	log = log.With(slog.String("op", op))

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		log.Error("failed to initialize minio client", slog.String("error", err.Error()))
		return nil, err
	}

	log.Info("minio client initialized successfully")

	// Check if bucket exists and create it if it doesn't
	found, err := client.BucketExists(context.Background(), cfg.Bucket)
	if err != nil {
		log.Error("failed to check if minio bucket exists", slog.String("error", err.Error()))
		return nil, err
	}
	if !found {
		log.Info("minio bucket not found, creating it", slog.String("bucket", cfg.Bucket))
		err = client.MakeBucket(context.Background(), cfg.Bucket, minio.MakeBucketOptions{})
		if err != nil {
			log.Error("failed to create minio bucket", slog.String("error", err.Error()))
			return nil, err
		}
	} else {
		log.Info("minio bucket already exists", slog.String("bucket", cfg.Bucket))
	}

	return &minioClient{client: client, log: log}, nil
}

// PutObject uploads a file to MinIO.
func (c *minioClient) PutObject(ctx context.Context, bucketName, objectName, contentType string, reader io.Reader, objectSize int64) (minio.UploadInfo, error) {
	const op = "storage.minioClient.PutObject"
	log := c.log.With(slog.String("op", op))

	uploadInfo, err := c.client.PutObject(ctx, bucketName, objectName, reader, objectSize, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		log.Error("failed to put object to minio", slog.String("error", err.Error()), slog.String("bucket", bucketName), slog.String("object", objectName))
		return minio.UploadInfo{}, err
	}

	log.Info("successfully uploaded object to minio", slog.String("object", objectName), slog.String("bucket", bucketName))
	return uploadInfo, nil
}

// GetObject retrieves a file from MinIO.
func (c *minioClient) GetObject(ctx context.Context, bucketName, objectName string) (*minio.Object, error) {
	const op = "storage.minioClient.GetObject"
	log := c.log.With(slog.String("op", op))

	object, err := c.client.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		log.Error("failed to get object from minio", slog.String("error", err.Error()), slog.String("bucket", bucketName), slog.String("object", objectName))
		return nil, err
	}

	return object, nil
}

// RemoveObject removes a file from MinIO.
func (c *minioClient) RemoveObject(ctx context.Context, bucketName, objectName string) error {
	const op = "storage.minioClient.RemoveObject"
	log := c.log.With(slog.String("op", op))

	err := c.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		log.Error("failed to remove object from minio", slog.String("error", err.Error()), slog.String("bucket", bucketName), slog.String("object", objectName))
		return err
	}

	log.Info("successfully removed object from minio", slog.String("object", objectName), slog.String("bucket", bucketName))
	return nil
}
