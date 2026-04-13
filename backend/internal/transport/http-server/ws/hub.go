package ws

import (
	"encoding/json"
	"sync"

	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

const outboundBufSize = 64

// hub maintains the set of active WebSocket connections.
// It is an internal implementation detail of Server; nothing outside this
// package should interact with it directly.
type hub struct {
	mu      sync.RWMutex
	clients map[string]chan []byte
	l       *zap.Logger
}

func newHub(l *zap.Logger) *hub {
	return &hub{
		clients: make(map[string]chan []byte),
		l:       l,
	}
}

// connect registers the client and starts a dedicated writer goroutine.
// All outbound writes for this client are serialised through the channel —
// callers must never write to conn directly after calling connect.
func (h *hub) connect(userID string, conn *websocket.Conn) {
	ch := make(chan []byte, outboundBufSize)

	h.mu.Lock()
	if old, exists := h.clients[userID]; exists {
		close(old) // evict stale connection
	}
	h.clients[userID] = ch
	h.mu.Unlock()

	go func() {
		for data := range ch {
			if err := websocket.Message.Send(conn, string(data)); err != nil {
				h.l.Warn("ws write error", zap.String("user_id", userID), zap.Error(err))
				return
			}
		}
	}()
}

// disconnect removes the client and closes their outbound channel,
// which causes the writer goroutine to exit cleanly.
func (h *hub) disconnect(userID string) {
	h.mu.Lock()
	ch, exists := h.clients[userID]
	if exists {
		delete(h.clients, userID)
	}
	h.mu.Unlock()
	if exists {
		close(ch)
	}
}

// sendToUser enqueues a ServerEvent for delivery to userID.
// Drops silently if the user is offline or the outbound buffer is full.
func (h *hub) sendToUser(userID string, event ServerEvent) {
	h.mu.RLock()
	ch, exists := h.clients[userID]
	h.mu.RUnlock()
	if !exists {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		h.l.Error("hub: marshal server event", zap.Error(err))
		return
	}
	safeSend(ch, data)
}

// disconnectAll closes every active connection, used on server shutdown.
func (h *hub) disconnectAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, ch := range h.clients {
		delete(h.clients, id)
		close(ch)
	}
}

// safeSend delivers data to ch non-blocking.
// Recovers from send-on-closed-channel panics that can occur in the
// tiny window between a RLock lookup and a concurrent disconnect.
func safeSend(ch chan<- []byte, data []byte) {
	defer func() { recover() }() //nolint:errcheck
	select {
	case ch <- data:
	default:
	}
}
