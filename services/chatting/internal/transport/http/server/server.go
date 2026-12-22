// Package server puts the generated chatting API and the two hand-written
// WebSocket handshakes on the shared Echo server.
package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/chatting/api"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

const (
	// ChatSocketPath is openChatSocket's path in api/openapi.yaml.
	ChatSocketPath = "/v1/chat/ws"
	// CallSocketPath is openCallSocket's path in api/openapi.yaml.
	CallSocketPath = "/v1/calls/ws"
)

// errSocketNotSecured means the spec lost the queryToken security of a socket operation.
var errSocketNotSecured = errors.New("socket operation has no middlewares in the spec")

// Sockets are the WebSocket handshakes oapi-codegen leaves out (see api/oapi-codegen.yaml).
type Sockets struct {
	Chat  echo.HandlerFunc
	Calls echo.HandlerFunc
}

// New returns the Echo instance serving every operation of api/openapi.yaml:
// the generated ones through h and the two sockets through sockets, each with
// the auth and request validation taken from the spec (api.Spec, since the
// generated embedded spec lacks the sockets). That spec, at httpserver.SpecPath, and
// the health endpoints are there too; checks say when it is ready.
func New(
	cfg httpserver.Config, l *zap.Logger, verifier *auth.Verifier, h oapi.StrictServerInterface, sockets Sockets,
	checks ...httpserver.Check,
) (*echo.Echo, error) {
	spec, err := api.Spec()
	if err != nil {
		return nil, fmt.Errorf("load spec: %w", err)
	}

	middlewares, err := httpserver.OperationMiddlewares(spec, verifier)
	if err != nil {
		return nil, fmt.Errorf("derive operation middlewares: %w", err)
	}

	e := httpserver.New(cfg, l, handler.MapError)
	httpserver.RegisterHealth(e, l, checks...)

	err = httpserver.RegisterSpec(e, spec)
	if err != nil {
		return nil, fmt.Errorf("serve spec: %w", err)
	}

	oapi.RegisterHandlersWithOptions(e, oapi.NewStrictHandler(h, nil), oapi.RegisterHandlersOptions{
		BaseURL:              "",
		OperationMiddlewares: middlewares,
	})

	for _, socket := range []struct {
		operationID string
		path        string
		handle      echo.HandlerFunc
	}{
		{operationID: "openChatSocket", path: ChatSocketPath, handle: sockets.Chat},
		{operationID: "openCallSocket", path: CallSocketPath, handle: sockets.Calls},
	} {
		mws := middlewares[socket.operationID]
		if len(mws) == 0 {
			return nil, fmt.Errorf("%w: %s", errSocketNotSecured, socket.operationID)
		}

		e.Add(http.MethodGet, socket.path, socket.handle, mws...)
	}

	return e, nil
}
