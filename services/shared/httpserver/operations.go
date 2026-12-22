package httpserver

import (
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/estmaxime/parkly/services/shared/auth"
)

// AdminTag marks an operation that only admins may call.
const AdminTag = "admin"

// uuidLength is the length of a UUID in its canonical, hyphenated form.
const uuidLength = 36

// ErrUnsupportedSecurity is returned for a security requirement the services
// don't implement, such as two schemes required together.
var ErrUnsupportedSecurity = errors.New("unsupported security requirement")

var (
	errNotUUID  = errors.New("not a UUID")
	errNotEmail = errors.New("not an email address")
)

// Access says whether an operation takes an access token.
type Access int

const (
	// AccessPublic operations take no token.
	AccessPublic Access = iota + 1
	// AccessOptional operations serve anonymous callers and, with a token, signed-in ones.
	AccessOptional
	// AccessRequired operations answer 401 without a valid token.
	AccessRequired
)

// Operation is one operation of a spec and what it takes to call it.
type Operation struct {
	ID     string
	Method string
	// Path is the spec's path template, such as /v1/users/{user_id}.
	Path   string
	Access Access
	// TokenQueryParam names the query parameter that carries the token, for
	// WebSocket handshakes. It is empty when the token is in the Authorization header.
	TokenQueryParam string
	// AdminOnly is set by the admin tag.
	AdminOnly bool

	pathItem  *openapi3.PathItem
	operation *openapi3.Operation
}

// Operations lists every operation of spec, sorted by ID, with the access its
// security requirements (its own, or else the document's) and tags give it.
func Operations(spec *openapi3.T) ([]Operation, error) {
	var ops []Operation

	for path, pathItem := range spec.Paths.Map() {
		for method, op := range pathItem.Operations() {
			access, param, err := accessOf(spec, op)
			if err != nil {
				return nil, fmt.Errorf("operation %s: %w", op.OperationID, err)
			}

			adminOnly := slices.Contains(op.Tags, AdminTag)
			if adminOnly && access != AccessRequired {
				return nil, fmt.Errorf("operation %s: %w: tagged %s but a token is not required",
					op.OperationID, ErrUnsupportedSecurity, AdminTag)
			}

			ops = append(ops, Operation{
				ID:              op.OperationID,
				Method:          method,
				Path:            path,
				Access:          access,
				TokenQueryParam: param,
				AdminOnly:       adminOnly,
				pathItem:        pathItem,
				operation:       op,
			})
		}
	}

	sort.Slice(ops, func(i, j int) bool { return ops[i].ID < ops[j].ID })

	return ops, nil
}

// OperationMiddlewares returns, for every operation of spec by operationId, the
// middleware to pass in the generated RegisterHandlersOptions.OperationMiddlewares:
// the token check its security asks for, RequireRole(admin) when it is tagged
// admin, then validation of the request against the spec. Hand-written routes
// (WebSockets, webhooks) take their entry from the same map.
func OperationMiddlewares(spec *openapi3.T, verifier *auth.Verifier) (map[string][]echo.MiddlewareFunc, error) {
	ops, err := Operations(spec)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]echo.MiddlewareFunc, len(ops))

	for _, op := range ops {
		var mws []echo.MiddlewareFunc

		switch {
		case op.Access == AccessOptional:
			mws = append(mws, auth.OptionalJWTAuth(verifier))
		case op.Access == AccessRequired && op.TokenQueryParam != "":
			mws = append(mws, auth.JWTAuthFromQuery(verifier, op.TokenQueryParam))
		case op.Access == AccessRequired:
			mws = append(mws, auth.JWTAuth(verifier))
		}

		if op.AdminOnly {
			mws = append(mws, auth.RequireRole(auth.RoleAdmin))
		}

		result[op.ID] = append(mws, validateRequest(spec, op))
	}

	return result, nil
}

// accessOf reads an operation's security requirements. Each requirement is an
// alternative; an empty one means "no token". Only single-scheme requirements
// are supported: HTTP bearer (the Authorization header) or an apiKey in the query.
func accessOf(spec *openapi3.T, op *openapi3.Operation) (Access, string, error) {
	requirements := spec.Security
	if op.Security != nil {
		requirements = *op.Security
	}

	rules, err := tokenLocations(spec, requirements)
	if err != nil {
		return 0, "", err
	}

	anonymous, locations := rules.anonymous, rules.locations

	if len(locations) > 1 {
		return 0, "", fmt.Errorf("%w: tokens accepted in more than one place", ErrUnsupportedSecurity)
	}

	if len(locations) == 0 {
		return AccessPublic, "", nil
	}

	var param string
	for location := range locations {
		param = location
	}

	switch {
	case anonymous && param != "":
		return 0, "", fmt.Errorf("%w: an optional query token", ErrUnsupportedSecurity)
	case anonymous:
		return AccessOptional, "", nil
	default:
		return AccessRequired, param, nil
	}
}

// tokenRules says whether anonymous calls are allowed and where a token is
// accepted ("" for the Authorization header).
type tokenRules struct {
	anonymous bool
	locations map[string]struct{}
}

func tokenLocations(spec *openapi3.T, requirements openapi3.SecurityRequirements) (tokenRules, error) {
	anonymous := false
	locations := make(map[string]struct{})

	for _, requirement := range requirements {
		switch len(requirement) {
		case 0:
			anonymous = true
		case 1:
			for name := range requirement {
				location, err := tokenLocation(spec, name)
				if err != nil {
					return tokenRules{}, err
				}

				locations[location] = struct{}{}
			}
		default:
			return tokenRules{}, fmt.Errorf("%w: several schemes required together", ErrUnsupportedSecurity)
		}
	}

	return tokenRules{anonymous: anonymous, locations: locations}, nil
}

// tokenLocation returns "" for a bearer scheme and the query parameter's name
// for an apiKey-in-query scheme.
func tokenLocation(spec *openapi3.T, name string) (string, error) {
	ref, ok := spec.Components.SecuritySchemes[name]
	if !ok || ref.Value == nil {
		return "", fmt.Errorf("%w: unknown security scheme %q", ErrUnsupportedSecurity, name)
	}

	scheme := ref.Value

	switch {
	case scheme.Type == "http" && strings.EqualFold(scheme.Scheme, "bearer"):
		return "", nil
	case scheme.Type == "apiKey" && scheme.In == "query" && scheme.Name != "":
		return scheme.Name, nil
	default:
		return "", fmt.Errorf("%w: scheme %q (%s)", ErrUnsupportedSecurity, name, scheme.Type)
	}
}

// validateRequest checks the request's parameters and JSON body against the
// operation's spec, fills in the defaults the spec declares (so the generated
// binder sees them), and leaves the validated body for the generated binder
// to reuse. Non-JSON bodies (multipart uploads) are not validated here: the
// handler checks them. Failures reach ErrorHandler, which answers 400.
func validateRequest(spec *openapi3.T, op Operation) echo.MiddlewareFunc {
	route := &routers.Route{
		Spec:      spec,
		Server:    nil,
		Path:      op.Path,
		PathItem:  op.pathItem,
		Method:    op.Method,
		Operation: op.operation,
	}

	options := &openapi3filter.Options{ //nolint:exhaustruct // the rest keeps its zero value on purpose
		ExcludeRequestBody: !hasJSONBody(op.operation),
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		KeepValidatedValue: true,
		// kin-openapi checks only the formats OpenAPI itself defines; the specs also use these.
		SchemaValidationOptions: []openapi3.SchemaValidationOption{
			openapi3.WithStringFormatValidators(map[string]openapi3.StringFormatValidator{
				"uuid":  openapi3.NewCallbackValidator(validateUUID),
				"email": openapi3.NewCallbackValidator(validateEmail),
			}),
		},
	}
	options.WithCustomSchemaErrorFunc(schemaErrorMessage)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			names, values := c.ParamNames(), c.ParamValues()

			pathParams := make(map[string]string, len(names))
			for i, name := range names {
				if i < len(values) {
					pathParams[name] = values[i]
				}
			}

			input := &openapi3filter.RequestValidationInput{
				Request:      c.Request(),
				PathParams:   pathParams,
				QueryParams:  nil,
				Route:        route,
				Options:      options,
				ParamDecoder: nil,
			}

			if err := openapi3filter.ValidateRequest(c.Request().Context(), input); err != nil {
				return err //nolint:wrapcheck // ErrorHandler matches the validator's own error types
			}

			return next(c)
		}
	}
}

func hasJSONBody(op *openapi3.Operation) bool {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return false
	}

	for mediaType := range op.RequestBody.Value.Content {
		if mediaType == echo.MIMEApplicationJSON || strings.HasSuffix(mediaType, "+json") {
			return true
		}
	}

	return false
}

// schemaErrorMessage keeps schema errors short and free of the schema dump and
// the sent value that kin-openapi includes by default.
func schemaErrorMessage(err *openapi3.SchemaError) string {
	if pointer := err.JSONPointer(); len(pointer) > 0 {
		return "/" + strings.Join(pointer, "/") + ": " + err.Reason
	}

	return err.Reason
}

// validateUUID accepts what the generated binder (google/uuid) accepts.
func validateUUID(value string) error {
	if _, err := uuid.Parse(value); err != nil || len(value) != uuidLength {
		return errNotUUID
	}

	return nil
}

func validateEmail(value string) error {
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return errNotEmail
	}

	return nil
}
