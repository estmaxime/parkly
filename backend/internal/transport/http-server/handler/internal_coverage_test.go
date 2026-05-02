package handler

// internal_coverage_test.go covers unexported functions that cannot be reached
// from the external (handler_test) package.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/PureTeamLead/parkly/pkg/storage/object"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/api/idtoken"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func makeCtx(method, path string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

// ---------------------------------------------------------------------------
// requireJWTOwner
// ---------------------------------------------------------------------------

func TestRequireJWTOwner_MissingAuth(t *testing.T) {
	c, _ := makeCtx(http.MethodGet, "/")
	// No JWT in context → should return ErrUnauthenticated
	err := requireJWTOwner(c, uuid.New())
	require.Error(t, err)
	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, err, apperrs.ErrorUnauthenticated)
}

func TestRequireJWTOwner_IDMismatch(t *testing.T) {
	c, _ := makeCtx(http.MethodGet, "/")
	jwtUserID := uuid.New()
	otherID := uuid.New()
	ctx := utils.WithUserID(c.Request().Context(), jwtUserID)
	c.SetRequest(c.Request().WithContext(ctx))

	err := requireJWTOwner(c, otherID)
	require.Error(t, err)
	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, err, apperrs.ErrorNotOwner)
}

func TestRequireJWTOwner_Success(t *testing.T) {
	c, _ := makeCtx(http.MethodGet, "/")
	jwtUserID := uuid.New()
	ctx := utils.WithUserID(c.Request().Context(), jwtUserID)
	c.SetRequest(c.Request().WithContext(ctx))

	err := requireJWTOwner(c, jwtUserID)
	require.NoError(t, err)
}

// ---------------------------------------------------------------------------
// mapError
// ---------------------------------------------------------------------------

func TestMapError_NonAppError(t *testing.T) {
	// A plain error (not *AppError) → should map to 500 + genericInternalMessage
	status, message, _, _ := mapError(errors.New("plain error"))
	assert.Equal(t, http.StatusInternalServerError, status)
	assert.Equal(t, genericInternalMessage, message)
}

func TestMapError_AppErrorEmptyMessage(t *testing.T) {
	// AppError with empty Message → should fall back to "request failed"
	err := &apperrs.AppError{Message: "", Err: apperrs.ErrorUserNotFound}
	status, message, _, _ := mapError(err)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Equal(t, "request failed", message)
}

// ---------------------------------------------------------------------------
// googleIDTokenValidatorFunc.Validate
// ---------------------------------------------------------------------------

func TestGoogleIDTokenValidatorFunc_Validate(t *testing.T) {
	expected := &idtoken.Payload{
		Subject: "google-user-1",
		Claims: map[string]interface{}{
			"email": "test@example.com",
		},
	}

	fn := googleIDTokenValidatorFunc(func(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error) {
		assert.Equal(t, "my-token", idToken)
		assert.Equal(t, "my-audience", audience)
		return expected, nil
	})

	result, err := fn.Validate(context.Background(), "my-token", "my-audience")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGoogleIDTokenValidatorFunc_Validate_Error(t *testing.T) {
	fn := googleIDTokenValidatorFunc(func(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error) {
		return nil, errors.New("token invalid")
	})

	result, err := fn.Validate(context.Background(), "bad-token", "aud")
	assert.Nil(t, result)
	require.Error(t, err)
}

// ---------------------------------------------------------------------------
// validationError non-ValidationError fallback (line 39 in utils.go)
// ---------------------------------------------------------------------------

func TestValidationError_NonValidationError(t *testing.T) {
	c, rec := makeCtx(http.MethodPost, "/test")
	// Pass a plain error (not *validation.ValidationError) → should hit badRequest path
	err := validationError(c, zap.NewNop(), errors.New("plain validation error"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// handleFileError cases
// ---------------------------------------------------------------------------

func TestHandleFileError_NilError(t *testing.T) {
	c, rec := makeCtx(http.MethodGet, "/")
	// nil error → should return nil (no-op)
	err := handleFileError(c, nil, zap.NewNop())
	require.NoError(t, err)
	// No response written (default 200 for unwritten recorder)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleFileError_ErrNotImplemented(t *testing.T) {
	c, rec := makeCtx(http.MethodGet, "/")
	err := handleFileError(c, object.ErrNotImplemented, zap.NewNop())
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandleFileError_UnknownError(t *testing.T) {
	c, rec := makeCtx(http.MethodGet, "/")
	err := handleFileError(c, errors.New("unexpected storage error"), zap.NewNop())
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// ---------------------------------------------------------------------------
// normalizeUploadedImageContentType with semicolon (utils.go:57-59)
// ---------------------------------------------------------------------------

func TestNormalizeUploadedImageContentType_WithSemicolon(t *testing.T) {
	// Content-Type contains a parameter (e.g. "image/jpeg; charset=utf-8")
	// The function should strip the parameter and return "image/jpeg"
	result := normalizeUploadedImageContentType("image/jpeg; charset=utf-8", ".jpg")
	assert.Equal(t, "image/jpeg", result)
}

func TestNormalizeUploadedImageContentType_EmptyContentType(t *testing.T) {
	// Empty content type → should map from extension
	result := normalizeUploadedImageContentType("", ".png")
	assert.Equal(t, "image/png", result)
}

func TestNormalizeUploadedImageContentType_OctetStream(t *testing.T) {
	// octet-stream → should map from extension
	result := normalizeUploadedImageContentType("application/octet-stream", ".webp")
	assert.Equal(t, "image/webp", result)
}

// ---------------------------------------------------------------------------
// detectContentType error paths
// ---------------------------------------------------------------------------

// file.go:126-128: f.Read returns a non-EOF error (closed file).
func TestDetectContentType_ReadError(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "test")
	require.NoError(t, err)
	require.NoError(t, f.Close()) // close so Read fails with ErrClosed (not io.EOF)

	_, err = detectContentType(f)
	assert.Error(t, err)
}

// file.go:130-132: f.Read succeeds but f.Seek fails (ESPIPE on a pipe).
func TestDetectContentType_SeekError(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer r.Close()

	// Write a few bytes and close the write end so Read returns data without blocking.
	_, err = w.Write([]byte("test data"))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	// Read succeeds (returns "test data", nil); Seek on a pipe always fails.
	_, err = detectContentType(r)
	assert.Error(t, err)
}
