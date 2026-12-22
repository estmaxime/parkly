// Package api embeds the bundled API spec that task generate writes.
//
// The spec oapi.GetSpec returns is not the whole contract: exclude-operation-ids
// in oapi-codegen.yaml drops handleStripeWebhook from the embedded spec too.
package api

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"

	_ "embed"
)

//go:embed openapi.bundled.yaml
var bundled []byte

// Spec returns the whole API spec, the Stripe webhook included.
func Spec() (*openapi3.T, error) {
	spec, err := openapi3.NewLoader().LoadFromData(bundled)
	if err != nil {
		return nil, fmt.Errorf("load api/openapi.bundled.yaml: %w", err)
	}

	return spec, nil
}
