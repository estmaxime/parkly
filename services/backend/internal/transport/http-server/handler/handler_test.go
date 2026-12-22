package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrs "github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/estmaxime/parkly/pkg/validation"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type echoValidator struct {
	v *validation.Validation
}

func (v echoValidator) Validate(i any) error {
	return v.v.Validate(i)
}

func newTestEcho(t *testing.T) *echo.Echo {
	t.Helper()
	v, err := validation.NewValidator()
	if err != nil {
		t.Fatalf("create validator: %v", err)
	}
	e := echo.New()
	e.Validator = echoValidator{v: v}
	return e
}

func newJSONContext(t *testing.T, method, target, body string) (*echo.Echo, echo.Context, *httptest.ResponseRecorder) {
	t.Helper()
	e := newTestEcho(t)
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e, e.NewContext(req, rec), rec
}

func setPathParam(c echo.Context, name, value string) {
	c.SetParamNames(name)
	c.SetParamValues(value)
}

func withUser(c echo.Context, userID uuid.UUID, role string) {
	ctx := utils.WithUserID(c.Request().Context(), userID)
	ctx = utils.WithUserRole(ctx, role)
	c.SetRequest(c.Request().WithContext(ctx))
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var got response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, rec.Body.String())
	}
	return got
}

func TestMapError(t *testing.T) {
	t.Parallel()
	serviceErr := errors.New("repository failed")
	testCases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "plain error maps to generic internal error",
			err:        serviceErr,
			wantStatus: http.StatusInternalServerError,
			wantMsg:    genericInternalMessage,
		},
		{
			name:       "unauthenticated maps to unauthorized",
			err:        apperrs.ErrUnauthenticated("missing token"),
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing token",
		},
		{
			name:       "not found maps to not found",
			err:        apperrs.ErrParkingNotFound("parking missing"),
			wantStatus: http.StatusNotFound,
			wantMsg:    "parking missing",
		},
		{
			name:       "concurrent update maps to conflict",
			err:        apperrs.ErrConcurrentUpdate("reload and retry", serviceErr),
			wantStatus: http.StatusConflict,
			wantMsg:    "reload and retry",
		},
		{
			name:       "conflict maps to conflict",
			err:        apperrs.ErrReviewAlreadyExists("already reviewed", serviceErr),
			wantStatus: http.StatusConflict,
			wantMsg:    "already reviewed",
		},
		{
			name:       "forbidden maps to forbidden",
			err:        apperrs.ErrNotOwner("not owner"),
			wantStatus: http.StatusForbidden,
			wantMsg:    "not owner",
		},
		{
			name:       "bad request maps to bad request",
			err:        apperrs.ErrInvalidInput("bad input", serviceErr),
			wantStatus: http.StatusBadRequest,
			wantMsg:    "bad input",
		},
		{
			name:       "unknown app error stays generic",
			err:        apperrs.NewAppError("hidden", errors.New("unknown app error"), serviceErr),
			wantStatus: http.StatusInternalServerError,
			wantMsg:    genericInternalMessage,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gotStatus, gotMsg, _, _ := mapError(testCase.err)
			if gotStatus != testCase.wantStatus || gotMsg != testCase.wantMsg {
				t.Fatalf("expected status=%d msg=%q, got status=%d msg=%q", testCase.wantStatus, testCase.wantMsg, gotStatus, gotMsg)
			}
		})
	}
}

func TestRequireJWTOwner(t *testing.T) {
	t.Parallel()
	ownerID := uuid.New()
	otherID := uuid.New()
	testCases := []struct {
		name    string
		ctx     context.Context
		wantErr error
	}{
		{name: "owner", ctx: utils.WithUserID(context.Background(), ownerID)},
		{name: "missing user", ctx: context.Background(), wantErr: apperrs.ErrorUnauthenticated},
		{name: "different user", ctx: utils.WithUserID(context.Background(), otherID), wantErr: apperrs.ErrorNotOwner},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := newTestEcho(t)
			req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(testCase.ctx)
			c := e.NewContext(req, httptest.NewRecorder())
			err := requireJWTOwner(c, ownerID)
			if testCase.wantErr == nil {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected %v, got %v", testCase.wantErr, err)
			}
		})
	}
}

func TestHandleError(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{name: "client error", err: apperrs.ErrInvalidInput("bad payload", nil), wantStatus: http.StatusBadRequest, wantMsg: "bad payload"},
		{name: "server error", err: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: genericInternalMessage},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e, c, rec := newJSONContext(t, http.MethodGet, "/", "")
			_ = e
			if err := handleError(c, testCase.err, zap.NewNop()); err != nil {
				t.Fatalf("handle error: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d", testCase.wantStatus, rec.Code)
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestBadRequest(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		wantStatus int
		wantMsg    string
	}{
		{name: "with logger", wantStatus: http.StatusBadRequest, wantMsg: "bad request"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, c, rec := newJSONContext(t, http.MethodPost, "/", "")
			if err := badRequest(c, zap.NewNop(), errors.New("bad"), testCase.wantMsg); err != nil {
				t.Fatalf("badRequest: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d", testCase.wantStatus, rec.Code)
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestLoggerAndValidationHelpers(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		run        func(echo.Context) error
		wantStatus int
		wantMsg    string
	}{
		{
			name: "nil logger keeps nil",
			run: func(c echo.Context) error {
				if got := loggerWithUsecase(nil, "Test"); got != nil {
					t.Fatalf("expected nil logger, got %#v", got)
				}
				return c.JSON(http.StatusOK, response.NewOkResponse("ok", nil))
			},
			wantStatus: http.StatusOK,
			wantMsg:    "ok",
		},
		{
			name: "plain validation error falls back to bad request",
			run: func(c echo.Context) error {
				return validationError(c, nil, errors.New("plain validation failure"))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, c, rec := newJSONContext(t, http.MethodPost, "/", "")
			if err := testCase.run(c); err != nil {
				t.Fatalf("helper run: %v", err)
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
