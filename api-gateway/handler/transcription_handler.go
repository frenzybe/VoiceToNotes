package handler

import (
	"log/slog"
	"net/http"

	"api-gateway/pkg/transcription_service"
	"github.com/gin-gonic/gin"
)

// TranscriptionHandler is the HTTP handler for transcription-related requests.
type TranscriptionHandler struct {
	client transcription_service.TranscriptionServiceClient
	log    *slog.Logger
}

// NewTranscriptionHandler creates a new TranscriptionHandler.
func NewTranscriptionHandler(client transcription_service.TranscriptionServiceClient, log *slog.Logger) *TranscriptionHandler {
	return &TranscriptionHandler{client: client, log: log}
}

// StartTranscription handles the HTTP request to start a new transcription job.
func (h *TranscriptionHandler) StartTranscription(c *gin.Context) {
	const op = "handler.StartTranscription"
	log := h.log.With(slog.String("op", op))

	fileID := c.Param("id")
	if fileID == "" {
		log.Warn("file_id parameter is missing")
		c.JSON(http.StatusBadRequest, gin.H{"error": "file_id is required"})
		return
	}
	log = log.With(slog.String("file_id", fileID))

	res, err := h.client.StartTranscription(c.Request.Context(), &transcription_service.StartTranscriptionRequest{FileId: fileID})
	if err != nil {
		log.Error("failed to start transcription", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transcription"})
		return
	}

	log.Info("transcription started successfully")
	c.JSON(http.StatusAccepted, gin.H{"transcription_id": res.GetTranscriptionId()})
}

// GetTranscriptionResult handles the HTTP request to get the result of a transcription job.
func (h *TranscriptionHandler) GetTranscriptionResult(c *gin.Context) {
	const op = "handler.GetTranscriptionResult"
	log := h.log.With(slog.String("op", op))

	transcriptionID := c.Param("id")
	if transcriptionID == "" {
		log.Warn("transcription_id parameter is missing")
		c.JSON(http.StatusBadRequest, gin.H{"error": "transcription_id is required"})
		return
	}
	log = log.With(slog.String("transcription_id", transcriptionID))

	res, err := h.client.GetTranscriptionResult(c.Request.Context(), &transcription_service.GetTranscriptionResultRequest{TranscriptionId: transcriptionID})
	if err != nil {
		log.Error("failed to get transcription result", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get transcription result"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetTranscriptionStatus handles the HTTP request to get the status of a transcription job.
func (h *TranscriptionHandler) GetTranscriptionStatus(c *gin.Context) {
	const op = "handler.GetTranscriptionStatus"
	log := h.log.With(slog.String("op", op))

	transcriptionID := c.Param("id")
	if transcriptionID == "" {
		log.Warn("transcription_id parameter is missing")
		c.JSON(http.StatusBadRequest, gin.H{"error": "transcription_id is required"})
		return
	}
	log = log.With(slog.String("transcription_id", transcriptionID))

	res, err := h.client.GetTranscriptionStatus(c.Request.Context(), &transcription_service.GetTranscriptionStatusRequest{TranscriptionId: transcriptionID})
	if err != nil {
		log.Error("failed to get transcription status", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get transcription status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": res.Status.String()})
}
