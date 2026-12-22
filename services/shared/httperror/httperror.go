// Package httperror writes RFC 9457 Problem Details, the error body of every
// service's API (the Problem schema in shared/openapi/common.yaml).
package httperror

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

// ContentType is the media type of a Problem Details body.
const ContentType = "application/problem+json"

// Problem is the RFC 9457 body. Detail is shown to the client, so it must never
// carry internal error text.
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// New returns a Problem of type about:blank for status, titled with the status text.
func New(status int, detail string) Problem {
	return Problem{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: "",
	}
}

// Write sends a Problem for status with the given detail, and the failing
// request path as its instance. A HEAD request gets the status alone.
func Write(c echo.Context, status int, detail string) error {
	if c.Request().Method == http.MethodHead {
		return c.NoContent(status) //nolint:wrapcheck // echo's own response writer
	}

	p := New(status, detail)
	p.Instance = c.Request().URL.Path

	body, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("httperror: encode body: %w", err)
	}

	return c.Blob(status, ContentType, body) //nolint:wrapcheck // echo's own response writer
}
