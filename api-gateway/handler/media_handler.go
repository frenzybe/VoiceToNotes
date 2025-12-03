package handler

import (
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"api-gateway/internal/utils" // Import the new utils package

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/metadata"

	"api-gateway/pkg/media_service"
)

// MediaHandler handles HTTP requests for media.
type MediaHandler struct {
	Client media_service.MediaServiceClient
	log    *slog.Logger
}

// NewMediaHandler creates a new instance of MediaHandler.
func NewMediaHandler(client media_service.MediaServiceClient, log *slog.Logger) *MediaHandler {
	return &MediaHandler{Client: client, log: log}
}

// UploadMedia handles file uploads from a multipart form.
func (h *MediaHandler) UploadMedia(c *gin.Context) {
	const op = "handler.UploadMedia"
	log := h.log.With(slog.String("op", op))

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Error("missing authorization header")
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := metadata.NewOutgoingContext(c.Request.Context(), metadata.Pairs("authorization", authHeader))

	file, header, err := c.Request.FormFile("media")
	if err != nil {
		log.Error("failed to get file from form", slog.String("error", err.Error()))
		c.String(http.StatusBadRequest, "failed to get file from form")
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Error("failed to close uploaded file", slog.String("error", cerr.Error()))
		}
	}()

	stream, err := h.Client.UploadMedia(ctx)
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	// Send metadata first
	err = stream.Send(&media_service.UploadMediaRequest{
		Data: &media_service.UploadMediaRequest_Metadata{
			Metadata: &media_service.UploadMediaMetadata{
				FileName:    header.Filename,
				ContentType: header.Header.Get("Content-Type"),
			},
		},
	})
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	// Stream file content
	if err := h.streamFileUpload(c, log, stream, file); err != nil {
		// Error handling is done inside streamFileUpload
		return
	}

	res, err := stream.CloseAndRecv()
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *MediaHandler) streamFileUpload(c *gin.Context, log *slog.Logger, stream media_service.MediaService_UploadMediaClient, file io.Reader) error {
	buf := make([]byte, 1024)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Error("failed to read chunk from file", slog.String("error", err.Error()))
			c.String(http.StatusInternalServerError, "failed to read chunk from file")
			return err
		}
		if err := stream.Send(&media_service.UploadMediaRequest{
			Data: &media_service.UploadMediaRequest_Chunk{
				Chunk: buf[:n],
			},
		}); err != nil {
			utils.HandleGRPCError(c, log, "handler.streamFileUpload", err)
			return err
		}
	}
	return nil
}

// GetMediaList handles the request to list a user's media.
func (h *MediaHandler) GetMediaList(c *gin.Context) {
	const op = "handler.GetMediaList"
	log := h.log.With(slog.String("op", op))

	pageNumber, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		h.log.Warn("invalid page number", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page number"})
		return
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("size", "10"))
	if err != nil {
		h.log.Warn("invalid page size", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page size"})
		return
	}

	// Validate pageNumber and pageSize to prevent overflow and ensure positive values
	if pageNumber <= 0 || pageSize <= 0 || pageSize > 100 { // Example limit
		h.log.Warn("invalid pagination parameters", slog.Int("page", pageNumber), slog.Int("size", pageSize))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pagination parameters"})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Error("missing authorization header")
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := metadata.NewOutgoingContext(c.Request.Context(), metadata.Pairs("authorization", authHeader))

	res, err := h.Client.GetMediaList(ctx, &media_service.GetMediaListRequest{
		PageNumber: int32(pageNumber),
		PageSize:   int32(pageSize),
	})
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetMediaRecord handles the request for a single media record.
func (h *MediaHandler) GetMediaRecord(c *gin.Context) {
	const op = "handler.GetMediaRecord"
	log := h.log.With(slog.String("op", op))

	fileID := c.Param("id")

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Error("missing authorization header")
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := metadata.NewOutgoingContext(c.Request.Context(), metadata.Pairs("authorization", authHeader))

	res, err := h.Client.GetMediaRecord(ctx, &media_service.GetMediaRecordRequest{FileId: fileID})
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteMediaRecord handles the request to delete a media record.
func (h *MediaHandler) DeleteMediaRecord(c *gin.Context) {
	const op = "handler.DeleteMediaRecord"
	log := h.log.With(slog.String("op", op))

	fileID := c.Param("id")

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Error("missing authorization header")
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := metadata.NewOutgoingContext(c.Request.Context(), metadata.Pairs("authorization", authHeader))

	_, err := h.Client.DeleteMediaRecord(ctx, &media_service.DeleteMediaRecordRequest{FileId: fileID})
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Media record deleted successfully"})
}

// DownloadMedia handles the request to download a media file.
func (h *MediaHandler) DownloadMedia(c *gin.Context) {
	const op = "handler.DownloadMedia"
	log := h.log.With(slog.String("op", op))

	fileID := c.Param("id")

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Error("missing authorization header")
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := metadata.NewOutgoingContext(c.Request.Context(), metadata.Pairs("authorization", authHeader))

	stream, err := h.Client.DownloadMedia(ctx, &media_service.DownloadMediaRequest{FileId: fileID})
	if err != nil {
		utils.HandleGRPCError(c, log, op, err) // Use the helper
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileID) // Ideally, get filename from metadata
	c.Header("Content-Type", "application/octet-stream")

	for {
		res, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Error("failed to receive chunk from stream", slog.String("error", err.Error()))
			return
		}
		if _, err := c.Writer.Write(res.GetChunk()); err != nil {
			log.Error("failed to write chunk to response", slog.String("error", err.Error()))
			return
		}
		c.Writer.Flush()
	}
}
