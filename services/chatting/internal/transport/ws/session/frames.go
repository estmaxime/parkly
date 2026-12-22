package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
)

// uuidLength is the length of a UUID in its canonical, hyphenated form.
const uuidLength = 36

var (
	// ErrInvalidFrame is a client frame that doesn't match its schema in the spec.
	ErrInvalidFrame = errors.New("invalid frame")
	// errNoDiscriminator is a frame union without a discriminator mapping.
	errNoDiscriminator = errors.New("frame union has no discriminator mapping")
	errNotUUID         = errors.New("not a UUID")
)

// FrameValidator checks client frames against their schemas in the spec, as
// the request validator checks REST requests: required fields, lengths,
// enums and formats.
type FrameValidator struct {
	schemas map[string]*openapi3.Schema
	options []openapi3.SchemaValidationOption
}

// NewFrameValidator returns a FrameValidator for the frames of union, a oneOf
// schema of the spec told apart by its discriminator.
func NewFrameValidator(spec *openapi3.T, union string) (*FrameValidator, error) {
	ref, ok := spec.Components.Schemas[union]
	if !ok || ref.Value == nil || ref.Value.Discriminator == nil {
		return nil, fmt.Errorf("%w: %s", errNoDiscriminator, union)
	}

	schemas := make(map[string]*openapi3.Schema, len(ref.Value.Discriminator.Mapping))

	for frameType, mapping := range ref.Value.Discriminator.Mapping {
		name := strings.TrimPrefix(mapping.Ref, "#/components/schemas/")

		schema, found := spec.Components.Schemas[name]
		if !found || schema.Value == nil {
			return nil, fmt.Errorf("%w: %s maps %q to missing schema %s", errNoDiscriminator, union, frameType, name)
		}

		schemas[frameType] = schema.Value
	}

	return &FrameValidator{
		schemas: schemas,
		options: []openapi3.SchemaValidationOption{
			openapi3.WithStringFormatValidators(map[string]openapi3.StringFormatValidator{
				"uuid": openapi3.NewCallbackValidator(validateUUID),
			}),
			openapi3.SetSchemaErrorMessageCustomizer(schemaErrorMessage),
		},
	}, nil
}

// Validate checks a frame and returns its type. Errors wrap ErrInvalidFrame
// and their text is safe to send back to the client.
func (v *FrameValidator) Validate(data []byte) (string, error) {
	var head struct {
		Type string `json:"type"`
	}

	if err := json.Unmarshal(data, &head); err != nil {
		return "", fmt.Errorf("%w: a frame must be a JSON object with a type", ErrInvalidFrame)
	}

	schema, ok := v.schemas[head.Type]
	if !ok {
		return "", fmt.Errorf("%w: unsupported frame type %q", ErrInvalidFrame, head.Type)
	}

	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return "", fmt.Errorf("%w: a frame must be a JSON object with a type", ErrInvalidFrame)
	}

	if err := schema.VisitJSON(value, v.options...); err != nil {
		return head.Type, fmt.Errorf("%w: %s", ErrInvalidFrame, frameErrorMessage(err))
	}

	return head.Type, nil
}

// frameErrorMessage returns the first schema error's message.
func frameErrorMessage(err error) string {
	var schemaErr *openapi3.SchemaError
	if errors.As(err, &schemaErr) {
		return schemaErrorMessage(schemaErr)
	}

	return err.Error()
}

// schemaErrorMessage keeps schema errors short: the field and the reason,
// without the schema dump and the sent value kin-openapi includes by default.
func schemaErrorMessage(err *openapi3.SchemaError) string {
	if pointer := err.JSONPointer(); len(pointer) > 0 {
		return "/" + strings.Join(pointer, "/") + ": " + err.Reason
	}

	return err.Reason
}

// validateUUID accepts what the generated types (google/uuid) accept.
func validateUUID(value string) error {
	if _, err := uuid.Parse(value); err != nil || len(value) != uuidLength {
		return errNotUUID
	}

	return nil
}
