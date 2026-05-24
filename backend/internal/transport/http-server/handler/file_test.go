package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/pkg/storage/object"
	"github.com/PureTeamLead/parkly/pkg/storage/object/local"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func newFileHandlerForTest(t *testing.T) *FileHandler {
	t.Helper()
	client, err := local.NewClient(&local.StorageConfig{Dir: t.TempDir(), MaxFileSizeMB: 1})
	if err != nil {
		t.Fatalf("create local storage client: %v", err)
	}
	return NewFileHandler(client, zap.NewNop(), 1)
}

func TestFileHandlerUpload(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		content    []byte
		contentTyp string
		wantStatus int
		wantMsg    string
	}{
		{name: "success", content: []byte("image-bytes"), contentTyp: "image/jpeg", wantStatus: http.StatusCreated, wantMsg: "file uploaded"},
		{name: "unsupported type", content: []byte("text"), contentTyp: "text/plain", wantStatus: http.StatusBadRequest, wantMsg: "unsupported file type"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			c, rec := newMultipartContext(t, "/files", "file", "upload.jpg", testCase.contentTyp, testCase.content)
			h := newFileHandlerForTest(t)
			if err := h.Upload(c); err != nil {
				t.Fatalf("Upload: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestFileHandlerUploadValidationErrors(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		fieldName  string
		maxSize    int64
		wantStatus int
		wantMsg    string
	}{
		{name: "missing file field", fieldName: "wrong", maxSize: 1 << 20, wantStatus: http.StatusBadRequest, wantMsg: "field 'file' is required"},
		{name: "file too large", fieldName: "file", maxSize: 0, wantStatus: http.StatusBadRequest, wantMsg: "file exceeds maximum allowed size of 0 MB"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			c, rec := newMultipartContext(t, "/files", testCase.fieldName, "upload.jpg", "image/jpeg", []byte("image-bytes"))
			h := newFileHandlerForTest(t)
			h.maxSize = testCase.maxSize
			if err := h.Upload(c); err != nil {
				t.Fatalf("Upload: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestFileHandlerDownload(t *testing.T) {
	t.Parallel()
	fileID := uuid.New().String()
	testCases := []struct {
		name       string
		prepare    func(t *testing.T, h *FileHandler)
		wantStatus int
		wantMsg    string
	}{
		{
			name: "success",
			prepare: func(t *testing.T, h *FileHandler) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(h.client.GetBucketName(), fileID+".jpg"), []byte("image-bytes"), 0o600); err != nil {
					t.Fatalf("write fixture file: %v", err)
				}
			},
			wantStatus: http.StatusOK,
		},
		{name: "not found", wantStatus: http.StatusNotFound, wantMsg: "the requested file does not exist"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			h := newFileHandlerForTest(t)
			if testCase.prepare != nil {
				testCase.prepare(t, h)
			}
			_, c, rec := newJSONContext(t, http.MethodGet, "/files/"+fileID, "")
			setPathParam(c, "file_id", fileID)
			if err := h.Download(c); err != nil {
				t.Fatalf("Download: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				got := decodeResponse(t, rec)
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}

func TestFileHandlerDownloadValidationError(t *testing.T) {
	t.Parallel()
	h := newFileHandlerForTest(t)
	_, c, rec := newJSONContext(t, http.MethodGet, "/files/", "")
	setPathParam(c, "file_id", "")
	if err := h.Download(c); err != nil {
		t.Fatalf("Download: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
	got := decodeResponse(t, rec)
	if got.Message != "validation failed" {
		t.Fatalf("expected validation failed, got %q", got.Message)
	}
}

func TestDetectContentTypeEmptyFile(t *testing.T) {
	t.Parallel()
	file, err := os.CreateTemp(t.TempDir(), "empty-*")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer file.Close()

	contentType, err := detectContentType(file)
	if err != nil {
		t.Fatalf("detectContentType: %v", err)
	}
	if contentType != "text/plain; charset=utf-8" {
		t.Fatalf("unexpected content type %q", contentType)
	}
}

func TestHandleFileError(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{name: "nil", err: nil, wantStatus: http.StatusOK},
		{name: "create failed", err: object.ErrFileCreatingFailed, wantStatus: http.StatusInternalServerError, wantMsg: "failed to save file"},
		{name: "write failed", err: object.ErrFileWritingFailed, wantStatus: http.StatusInternalServerError, wantMsg: "failed to save file"},
		{name: "not implemented", err: object.ErrNotImplemented, wantStatus: http.StatusBadRequest, wantMsg: "the requested operation is not supported"},
		{name: "unexpected", err: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "an unexpected error occurred"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, c, rec := newJSONContext(t, http.MethodGet, "/files", "")
			if err := handleFileError(c, testCase.err, zap.NewNop()); err != nil {
				t.Fatalf("handleFileError: %v", err)
			}
			if testCase.err == nil {
				return
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			var got response.Response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}
