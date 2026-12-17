package auth

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

const problemContentType = "application/problem+json"

// problem is the RFC 9457 body described by the Problem schema in shared/openapi/common.yaml.
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func writeProblem(c echo.Context, status int, detail string) error {
	body, err := json.Marshal(problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
	if err != nil {
		return fmt.Errorf("auth: encode problem: %w", err)
	}

	return c.Blob(status, problemContentType, body)
}
