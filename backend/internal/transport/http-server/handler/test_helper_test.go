
package handler_test

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"

	"github.com/labstack/echo/v4"
)

// ---------------------------------------------------------------------------
// failingBinder – makes c.Bind always return an error.
// ---------------------------------------------------------------------------

type failingBinder struct{}

func (fb *failingBinder) Bind(i interface{}, c echo.Context) error {
	return errors.New("bind error")
}

// echoWithFailingBinder creates an echo instance whose binder always errors.
func echoWithFailingBinder() *echo.Echo {
	e := echo.New()
	e.Binder = &failingBinder{}
	return e
}

// ---------------------------------------------------------------------------
// noopValidator – makes c.Validate always return nil (passes everything).
// ---------------------------------------------------------------------------

type noopValidator struct{}

func (v *noopValidator) Validate(i interface{}) error { return nil }

// echoWithNoopValidator creates an echo instance with a noop validator.
func echoWithNoopValidator() *echo.Echo {
	e := echo.New()
	e.Validator = &noopValidator{}
	return e
}

// echoNoValidator creates an echo instance without a validator set (nil).
// Calling c.Validate on it returns echo.ErrValidatorNotRegistered which is
// not a *validation.ValidationError → triggers the validationError fallback.
func echoNoValidator() *echo.Echo {
	return echo.New()
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func jsonCtxWithEcho(e *echo.Echo, method, path, body string) (echo.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

// errorReader always returns an error from Read.
type errorReader struct{}

func (r *errorReader) Read(p []byte) (int, error) {
	return 0, errors.New("read error")
}

var _ io.Reader = (*errorReader)(nil)