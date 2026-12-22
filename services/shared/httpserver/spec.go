package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
)

// SpecPath is where a service serves its own API contract, for developers and their tools.
// Like the health endpoints it is outside /v1, so the gateway, which routes by prefix, never
// lets a client reach it, and it is not in the contract itself.
const SpecPath = "/openapi.json"

// RegisterSpec serves spec as JSON at SpecPath. It takes no token.
//
// Pass the whole contract. The spec oapi-codegen embeds lacks the operations left out with
// exclude-operation-ids, so a service that has some embeds api/openapi.bundled.yaml itself.
func RegisterSpec(e *echo.Echo, spec *openapi3.T) error {
	body, err := json.Marshal(spec)
	if err != nil {
		return fmt.Errorf("encode spec: %w", err)
	}

	e.GET(SpecPath, func(c echo.Context) error {
		return c.JSONBlob(http.StatusOK, body) //nolint:wrapcheck // echo's own response writer
	})

	return nil
}
