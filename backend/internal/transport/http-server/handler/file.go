package handler

import (
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/pkg/storage/object"
	"github.com/PureTeamLead/parkly/pkg/storage/object/local"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type FileHandler struct {
	client  *local.StorageClient
	l       *zap.Logger
	maxSize int64
}

func NewFileHandler(storageClient *local.StorageClient, l *zap.Logger, maxSizeMB int64) *FileHandler {
	return &FileHandler{
		client:  storageClient,
		l:       l,
		maxSize: maxSizeMB * 1024 * 1024,
	}
}

func (h *FileHandler) Upload(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "FileUpload")
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, h.maxSize)

	file, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return badRequest(c, logging,
				fmt.Errorf("file exceeds %d MB", h.maxSize/(1024*1024)),
				fmt.Sprintf("file exceeds maximum allowed size of %d MB", h.maxSize/(1024*1024)),
			)
		}
		return badRequest(c, logging, err, "field 'file' is required")
	}

	contentType := file.Header.Get("Content-Type")
	src, err := file.Open()
	if err != nil {
		return badRequest(c, logging, err, "failed to open uploaded file")
	}
	defer src.Close()

	fileID := uuid.New()
	err = h.client.UploadFile(c.Request().Context(), src, contentType, fileID.String())
	if err != nil {
		return handleFileError(c, err, logging)
	}

	logging.Info("file uploaded",
		zap.String("file_id", fileID.String()),
		zap.String("content_type", contentType),
		zap.Int64("size_bytes", file.Size),
	)
	return c.JSON(http.StatusCreated, response.NewOkResponse("file uploaded", &response.FileUploadResponse{FileID: fileID.String()}))
}

func (h *FileHandler) Download(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "FileDownload")

	var req request.DownloadFile
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid file_id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	fileKey := strings.TrimSpace(req.FileID)

	tempFileKey := filepath.Join(os.TempDir(), "temp_"+fileKey)
	err := h.client.DownloadFile(c.Request().Context(), fileKey, tempFileKey)
	if err != nil {
		return handleFileError(c, err, logging)
	}

	f, err := os.Open(tempFileKey)
	if err != nil {
		logging.Error("failed to open file", zap.String("file key", tempFileKey), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to read file",
		))
	}

	defer func() {
		errRemove := os.Remove(tempFileKey)
		if errRemove != nil {
			logging.Warn("failed to remove temp file", zap.String("file key", tempFileKey), zap.Error(errRemove))
		}
	}()
	defer f.Close()

	contentType, err := detectContentType(f)
	if err != nil {
		logging.Error("failed to detect content type", zap.String("file key", tempFileKey), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to read file",
		))
	}

	logging.Info("file downloaded",
		zap.String("file_key", fileKey),
		zap.String("content_type", contentType),
	)
	return c.Stream(http.StatusOK, contentType, f)
}

// detectContentType reads the first 512 bytes to detect the MIME type,
// then seeks back to the beginning, so the full file can be streamed.
func detectContentType(f *os.File) (string, error) {
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	ct := http.DetectContentType(buf[:n])
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return ct, nil
}

func handleFileError(c echo.Context, err error, l *zap.Logger) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, object.ErrIncompatibleContentType):
		l.Info("unsupported file type", zap.Error(err))
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(
			fmt.Errorf("unsupported file type"), "unsupported file type",
		))
	case errors.Is(err, object.ErrFileCreatingFailed), errors.Is(err, object.ErrFileWritingFailed):
		l.Error("failed to save file", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to save file",
		))
	case errors.Is(err, object.ErrFileWritingFailed):
		l.Error("failed to write file to disk", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to save file",
		))
	case errors.Is(err, object.ErrFileNotFound):
		l.Info("file not found", zap.Error(err))
		return c.JSON(http.StatusNotFound, response.NewErrorResponse(
			fmt.Errorf("file not found"), "the requested file does not exist",
		))
	case errors.Is(err, object.ErrNotImplemented):
		l.Error("operation prohibited", zap.Error(err))
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "the requested operation is not supported",
		))
	default:
		l.Error("unexpected error", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "an unexpected error occurred",
		))
	}
}
