package auth

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

const errorContentType = "application/problem+json"

// errorResponse is the RFC 9457 body described by the Problem schema in shared/openapi/common.yaml.
type errorResponse struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func writeError(c echo.Context, status int, detail string) error {
	body, err := json.Marshal(errorResponse{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
	if err != nil {
		return fmt.Errorf("auth: encode error response: %w", err)
	}

	return c.Blob(status, errorContentType, body)
}
