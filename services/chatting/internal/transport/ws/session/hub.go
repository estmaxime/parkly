// Package session runs the WebSocket connections of one socket protocol: the
// upgrade, at most one socket per user, a single writer per socket, keepalive
// pings, and closing every socket on shutdown. The chat and call servers
// supply what happens with the frames.
package session

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver/httperror"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
)

const (
	// outboundBuffer is how many frames may wait for a slow socket before new ones are dropped.
	outboundBuffer = 64
	// writeWait bounds each write to a socket.
	writeWait = 10 * time.Second
	// pongWait is how long a socket may stay silent; pings every pingPeriod keep a live one talking.
	pongWait   = 60 * time.Second
	pingPeriod = pongWait * 9 / 10
	// maxFrameSize caps a client frame; SDP offers are the largest, at a few KiB.
	maxFrameSize = 64 << 10
	// bufferSize is the read and write buffer of each socket.
	bufferSize = 4 << 10
	// callbackTimeout bounds a written callback, which runs after the request ended.
	callbackTimeout = 10 * time.Second

	// closeReplaced closes a socket the same user replaced with a newer one.
	closeReplaced = 4000
)

// errShuttingDown answers handshakes that arrive while the hub shuts down.
var errShuttingDown = echo.NewHTTPError(http.StatusServiceUnavailable, "The server is shutting down. Try again later.")

// Handlers is what a protocol does with its sockets. Every callback runs in
// the socket's own goroutine, with the handshake request's context.
type Handlers struct {
	// Opened runs once the socket is registered, replacing any older one of the user.
	Opened func(ctx context.Context, userID uuid.UUID)
	// Received runs for each text frame, one at a time.
	Received func(ctx context.Context, userID uuid.UUID, data []byte)
	// Closed runs after the socket closed, unless a newer socket of the user replaced it.
	Closed func(ctx context.Context, userID uuid.UUID)
}

// Hub holds the open sockets of one protocol, at most one per user: a new
// socket replaces the user's older one. Connections live in this process's
// memory only, so a user connected to another replica can't be reached.
type Hub struct {
	name      string
	l         *zap.Logger
	telemetry *observability.WebSocket
	upgrader  websocket.Upgrader

	mu      sync.Mutex
	clients map[uuid.UUID]*conn
	closed  bool
	// serving counts the sockets still in Serve, for Shutdown to wait on.
	serving sync.WaitGroup
}

// NewHub returns an empty Hub; name tags its log lines, traces and metrics.
func NewHub(name string, l *zap.Logger) *Hub {
	return &Hub{
		name:      name,
		l:         l.With(zap.String("socket", name)),
		telemetry: observability.NewWebSocket(name),
		upgrader: websocket.Upgrader{ //nolint:exhaustruct // the rest keeps gorilla's defaults
			ReadBufferSize:  bufferSize,
			WriteBufferSize: bufferSize,
			// The token travels in the URL, not in a cookie, so a page on another
			// origin can't open a socket as the user: any origin may connect.
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
		mu:      sync.Mutex{},
		clients: make(map[uuid.UUID]*conn),
		closed:  false,
		serving: sync.WaitGroup{},
	}
}

// Serve upgrades the request to a socket for userID and runs it until it
// closes. Handshake failures are answered as Problems.
func (h *Hub) Serve(c echo.Context, userID uuid.UUID, handlers Handlers) error {
	if !websocket.IsWebSocketUpgrade(c.Request()) {
		return echo.NewHTTPError(http.StatusBadRequest, "Expected a WebSocket upgrade request.")
	}

	if !h.track() {
		return errShuttingDown
	}
	defer h.serving.Done()

	upgrader := h.upgrader
	upgrader.Error = func(_ http.ResponseWriter, r *http.Request, status int, reason error) {
		if err := httperror.Write(c, status, reason.Error()); err != nil {
			h.log(r.Context()).Info("write failed handshake answer", zap.Error(err))
		}
	}

	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		// The Error hook above already answered the handshake.
		return nil
	}

	ctx := c.Request().Context()

	client := h.connect(userID, ws)
	if client == nil {
		_ = ws.Close()

		return nil
	}

	h.telemetry.Opened(ctx)
	defer h.telemetry.Closed(ctx)

	h.log(ctx).Info("socket opened", zap.String("user_id", userID.String()))
	handlers.Opened(ctx, userID)

	client.readLoop(ctx, handlers.Received)

	if h.disconnect(client) {
		handlers.Closed(ctx, userID)
	}

	h.log(ctx).Info("socket closed", zap.String("user_id", userID.String()))

	return nil
}

// StartFrame begins handling a client frame of a type the validator let through: a trace of
// its own, linked to the handshake's, and a measurement. Call the EndFunc with the error when it
// is this service's fault, and with nil otherwise.
func (h *Hub) StartFrame(ctx context.Context, frameType string) (context.Context, observability.EndFunc) {
	return h.telemetry.StartFrame(ctx, frameType)
}

// Send queues frame, as JSON, for the user's socket and reports whether it was
// queued: false if they aren't connected or their socket is too far behind.
// written, if not nil, runs in its own goroutine once the frame reached the
// socket.
func (h *Hub) Send(userID uuid.UUID, frame any, written func(ctx context.Context)) bool {
	data, err := json.Marshal(frame)
	if err != nil {
		h.l.Error("marshal frame", zap.Error(err))

		return false
	}

	h.mu.Lock()
	client := h.clients[userID]
	h.mu.Unlock()

	if client == nil {
		return false
	}

	if !client.enqueue(outbound{data: data, written: written}) {
		h.telemetry.Dropped()
		h.l.Warn("frame dropped: the socket is closed or too far behind", zap.String("user_id", userID.String()))

		return false
	}

	return true
}

// IsOnline reports whether the user has an open socket.
func (h *Hub) IsOnline(userID uuid.UUID) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	_, ok := h.clients[userID]

	return ok
}

// Shutdown refuses new sockets, closes every open one, and waits until their
// Serve calls returned or ctx ends. Closed handlers don't run for them.
func (h *Hub) Shutdown(ctx context.Context) error {
	h.mu.Lock()
	h.closed = true
	clients := make([]*conn, 0, len(h.clients))

	for userID, client := range h.clients {
		clients = append(clients, client)
		delete(h.clients, userID)
	}
	h.mu.Unlock()

	for _, client := range clients {
		client.close(websocket.CloseGoingAway, "server shutting down")
	}

	done := make(chan struct{})

	go func() {
		h.serving.Wait()
		close(done)
	}()

	select {
	case <-done:
		h.l.Info("sockets closed", zap.Int("count", len(clients)))

		return nil
	case <-ctx.Done():
		return ctx.Err() //nolint:wrapcheck // the closer logs which step timed out
	}
}

// track counts a new socket unless the hub is shutting down.
func (h *Hub) track() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return false
	}

	h.serving.Add(1)

	return true
}

// connect registers the socket as the user's, closing their older one, and
// starts its writer. It returns nil when the hub is shutting down.
func (h *Hub) connect(userID uuid.UUID, ws *websocket.Conn) *conn {
	client := &conn{
		hub:       h,
		userID:    userID,
		ws:        ws,
		out:       make(chan outbound, outboundBuffer),
		done:      make(chan struct{}),
		closeOnce: sync.Once{},
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()

		return nil
	}

	old := h.clients[userID]
	h.clients[userID] = client
	h.mu.Unlock()

	if old != nil {
		old.close(closeReplaced, "replaced by a newer socket")
	}

	go client.writeLoop()

	return client
}

// disconnect closes the socket and unregisters it, and reports whether it was
// still the user's current one.
func (h *Hub) disconnect(client *conn) bool {
	h.mu.Lock()
	current := h.clients[client.userID] == client

	if current {
		delete(h.clients, client.userID)
	}
	h.mu.Unlock()

	client.close(websocket.CloseNormalClosure, "")

	return current
}

func (h *Hub) log(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l.With(zap.String("socket", h.name))
	}

	return h.l
}

// outbound is a frame waiting for the writer.
type outbound struct {
	data    []byte
	written func(ctx context.Context)
}

// conn is one user's socket. Only its writeLoop writes data frames; close may
// run from any goroutine (gorilla allows WriteControl and Close concurrently).
type conn struct {
	hub       *Hub
	userID    uuid.UUID
	ws        *websocket.Conn
	out       chan outbound
	done      chan struct{}
	closeOnce sync.Once
}

// enqueue queues a frame without blocking; false if the socket is closed or its buffer is full.
func (c *conn) enqueue(frame outbound) bool {
	select {
	case <-c.done:
		return false
	default:
	}

	select {
	case c.out <- frame:
		return true
	default:
		return false
	}
}

// readLoop hands every text frame to received until the socket fails or closes.
func (c *conn) readLoop(ctx context.Context, received func(ctx context.Context, userID uuid.UUID, data []byte)) {
	c.ws.SetReadLimit(maxFrameSize)

	if err := c.ws.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}

	c.ws.SetPongHandler(func(string) error {
		return c.ws.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		kind, data, err := c.ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway,
				websocket.CloseNoStatusReceived, closeReplaced) {
				c.hub.log(ctx).Info("socket read failed", zap.String("user_id", c.userID.String()), zap.Error(err))
			}

			return
		}

		if err = c.ws.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
			return
		}

		if kind == websocket.TextMessage {
			received(ctx, c.userID, data)
		}
	}
}

// writeLoop writes queued frames and keepalive pings until the socket closes.
func (c *conn) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case frame := <-c.out:
			if err := c.write(websocket.TextMessage, frame.data); err != nil {
				c.close(websocket.CloseAbnormalClosure, "")

				return
			}

			if frame.written != nil {
				go runWritten(frame.written)
			}
		case <-ticker.C:
			if err := c.write(websocket.PingMessage, nil); err != nil {
				c.close(websocket.CloseAbnormalClosure, "")

				return
			}
		}
	}
}

func (c *conn) write(kind int, data []byte) error {
	if err := c.ws.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
		return err //nolint:wrapcheck // only tells the writer to stop
	}

	return c.ws.WriteMessage(kind, data) //nolint:wrapcheck // only tells the writer to stop
}

// close sends a close frame, when the socket can still take one, and closes it.
func (c *conn) close(code int, text string) {
	c.closeOnce.Do(func() {
		close(c.done)

		if code != websocket.CloseAbnormalClosure {
			err := c.ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, text),
				time.Now().Add(writeWait))
			if err != nil {
				c.hub.l.Debug("send close frame", zap.String("user_id", c.userID.String()), zap.Error(err))
			}
		}

		_ = c.ws.Close()
	})
}

// runWritten runs a written callback with its own deadline: the handshake
// request may be long gone.
func runWritten(written func(ctx context.Context)) {
	ctx, cancel := context.WithTimeout(context.Background(), callbackTimeout)
	defer cancel()

	written(ctx)
}
