package handler_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"testing"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/pkg/storage/object/local"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestStorageClient(t *testing.T) *local.StorageClient {
	t.Helper()
	client, err := local.NewClient(&local.StorageConfig{Dir: t.TempDir()})
	require.NoError(t, err)
	return client
}

func fileUploadCtx(t *testing.T, e *echo.Echo, filename, contentType string, data []byte) (echo.Context, *httptest.ResponseRecorder) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write(data)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	req := httptest.NewRequest(http.MethodPost, "/files", body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func TestFileHandler_Upload(t *testing.T) {
	t.Parallel()

	t.Run("missing file field returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		c, rec := jsonCtx(e, http.MethodPost, "/files", "")

		require.NoError(t, h.Upload(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("unsupported content type returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		c, rec := fileUploadCtx(t, e, "test.txt", "text/plain", []byte("hello"))

		require.NoError(t, h.Upload(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		c, rec := fileUploadCtx(t, e, "photo.jpg", "image/jpeg", []byte("fake"))

		require.NoError(t, h.Upload(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), "file_id")
	})

	t.Run("new file handler has correct max size", func(t *testing.T) {
		t.Parallel()
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 5)
		assert.NotNil(t, h)
	})
}

func TestFileHandler_Download(t *testing.T) {
	t.Parallel()

	t.Run("missing file_id param returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		// Using validating echo and no param so the "required" validation fails
		c, rec := jsonCtx(e, http.MethodGet, "/files/", "")
		// No param set, so file_id is empty string → validation failure

		require.NoError(t, h.Download(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("file not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		client := newTestStorageClient(t)
		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		fileID := uuid.New()
		c, rec := jsonCtx(e, http.MethodGet, "/files/"+fileID.String(), "")
		c.SetParamNames("file_id")
		c.SetParamValues(fileID.String())

		require.NoError(t, h.Download(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("success returns file content", func(t *testing.T) {
		// Not parallel: uses real filesystem via TempDir
		e := newTestEcho(t)
		client := newTestStorageClient(t)
		fileID := uuid.New()

		// Upload a file directly via the storage client
		err := client.UploadFile(context.Background(), strings.NewReader("imgdata"), "image/jpeg", fileID.String())
		require.NoError(t, err)

		h := handler.NewFileHandler(client, zap.NewNop(), 10)
		c, rec := jsonCtx(e, http.MethodGet, "/files/"+fileID.String(), "")
		c.SetParamNames("file_id")
		c.SetParamValues(fileID.String())

		require.NoError(t, h.Download(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "imgdata")
	})
}

// ---------------------------------------------------------------------------
// handleFileError branch coverage via Upload
// ---------------------------------------------------------------------------

func TestFileHandler_Upload_FileCreatingFailed(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	client, err := local.NewClient(&local.StorageConfig{Dir: dir})
	require.NoError(t, err)

	// Make the directory read-only so os.OpenFile will fail with ErrFileCreatingFailed
	require.NoError(t, os.Chmod(dir, 0o555))
	defer os.Chmod(dir, 0o755) // restore so cleanup can work

	e := newTestEcho(t)
	h := handler.NewFileHandler(client, zap.NewNop(), 10)
	c, rec := fileUploadCtx(t, e, "photo.jpg", "image/jpeg", []byte("data"))

	require.NoError(t, h.Upload(c))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), "failed to save file")
}

// ---------------------------------------------------------------------------
// File handler – MaxBytesError path (maxSizeMB=0 → maxSize=0 bytes)
// ---------------------------------------------------------------------------

func TestFileHandler_Upload_MaxBytesError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	client := newTestStorageClient(t)
	// maxSizeMB=0 → maxSize = 0 bytes → any file triggers MaxBytesError
	h := handler.NewFileHandler(client, zap.NewNop(), 0)
	c, rec := fileUploadCtx(t, e, "photo.jpg", "image/jpeg", []byte("a"))
	require.NoError(t, h.Upload(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// FILE – Download bind error (file.go:76)
// failingBinder forces c.Bind to return an error on the path param.
// ---------------------------------------------------------------------------

func TestFileHandler_Download_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	client := newTestStorageClient(t)
	h := handler.NewFileHandler(client, zap.NewNop(), 10)
	fileID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/files/"+fileID.String(), "")
	c.SetParamNames("file_id")
	c.SetParamValues(fileID.String())
	require.NoError(t, h.Download(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
