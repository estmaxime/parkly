package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

var allowedImageMIME = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/gif":  "gif",
	"image/webp": "webp",
}

type FileHandler struct {
	dir     string
	maxSize int64
	l       *zap.Logger
}

func NewFileHandler(dir string, maxSizeMB int64, l *zap.Logger) (*FileHandler, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("file handler: create upload dir %q: %w", dir, err)
	}
	return &FileHandler{
		dir:     dir,
		maxSize: maxSizeMB * 1024 * 1024,
		l:       l,
	}, nil
}

// Upload accepts a multipart form file under the field "file",
// saves it to the local filesystem, and returns the assigned file_id.
//
// POST /api/files
func (h *FileHandler) Upload(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "FileUpload")

	// Enforce the size limit before Echo parses the multipart body.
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
	ext, ok := allowedImageMIME[contentType]
	if !ok {
		return badRequest(c, logging,
			fmt.Errorf("unsupported content type: %s", contentType),
			"only image/jpeg, image/png, image/gif and image/webp are accepted",
		)
	}

	src, err := file.Open()
	if err != nil {
		return badRequest(c, logging, err, "failed to open uploaded file")
	}
	defer src.Close()

	fileID := uuid.New()
	dest := filepath.Join(h.dir, fileID.String()+"."+ext)

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		logging.Error("failed to create file on disk", zap.String("path", dest), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to save file",
		))
	}

	if _, err = io.Copy(out, src); err != nil {
		out.Close()
		_ = os.Remove(dest)
		logging.Error("failed to write file to disk", zap.String("path", dest), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to save file",
		))
	}
	out.Close()

	logging.Info("file uploaded",
		zap.String("file_id", fileID.String()),
		zap.String("content_type", contentType),
		zap.Int64("size_bytes", file.Size),
	)
	return c.JSON(http.StatusCreated, response.NewOkResponse("file uploaded", map[string]string{
		"file_id": fileID.String(),
	}))
}

// Download streams the file identified by :file_id.
// Content-Type is detected from the first 512 bytes of the file.
//
// GET /api/files/:file_id
func (h *FileHandler) Download(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "FileDownload")

	fileID, err := parseUUIDParam(c, "file_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid file_id")
	}

	path, err := h.findFile(fileID)
	if err != nil {
		logging.Warn("file not found", zap.String("file_id", fileID.String()))
		return c.JSON(http.StatusNotFound, response.NewErrorResponse(
			fmt.Errorf("file not found"), "file not found",
		))
	}

	f, err := os.Open(path)
	if err != nil {
		logging.Error("failed to open file", zap.String("path", path), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to read file",
		))
	}
	defer f.Close()

	contentType, err := detectContentType(f)
	if err != nil {
		logging.Error("failed to detect content type", zap.String("path", path), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(
			fmt.Errorf("internal server error"), "failed to read file",
		))
	}

	logging.Info("file downloaded",
		zap.String("file_id", fileID.String()),
		zap.String("content_type", contentType),
	)
	return c.Stream(http.StatusOK, contentType, f)
}

// findFile locates the file on disk by UUID, independent of extension.
func (h *FileHandler) findFile(id uuid.UUID) (string, error) {
	matches, err := filepath.Glob(filepath.Join(h.dir, id.String()+".*"))
	if err != nil {
		return "", fmt.Errorf("glob: %w", err)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("not found")
	}
	return matches[0], nil
}

// detectContentType reads the first 512 bytes to detect the MIME type,
// then seeks back to the beginning so the full file can be streamed.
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
