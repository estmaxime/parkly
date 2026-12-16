package session

import (
	"encoding/json"
	"sync"

	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

const outboundBufSize = 64

// Hub owns active WebSocket connections for one feature protocol.
// It keeps at most one active connection per user and serializes all writes
// through a per-connection outbound channel.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Connection
	l       *zap.Logger
	name    string
}

type Connection struct {
	userID string
	conn   *websocket.Conn
	ch     chan []byte
	once   sync.Once
}

func NewHub(l *zap.Logger, name string) *Hub {
	if l == nil {
		l = zap.NewNop()
	}
	return &Hub{
		clients: make(map[string]*Connection),
		l:       l,
		name:    name,
	}
}

func (h *Hub) Connect(userID string, conn *websocket.Conn) *Connection {
	client := &Connection{
		userID: userID,
		conn:   conn,
		ch:     make(chan []byte, outboundBufSize),
	}

	var old *Connection
	h.mu.Lock()
	old = h.clients[userID]
	h.clients[userID] = client
	h.mu.Unlock()
	if old != nil {
		old.close()
	}

	go func() {
		for data := range client.ch {
			if err := websocket.Message.Send(conn, string(data)); err != nil {
				h.l.Warn("ws write error",
					zap.String("ws_domain", h.name),
					zap.String("user_id", userID),
					zap.Error(err),
				)
				return
			}
		}
	}()

	return client
}

func (h *Hub) Disconnect(client *Connection) bool {
	if client == nil {
		return false
	}

	h.mu.Lock()
	current, exists := h.clients[client.userID]
	if exists && current == client {
		delete(h.clients, client.userID)
	} else {
		exists = false
	}
	h.mu.Unlock()

	if exists {
		client.close()
	}
	return exists
}

func (h *Hub) SendToUser(userID string, event any) {
	h.mu.RLock()
	client, exists := h.clients[userID]
	h.mu.RUnlock()
	if !exists {
		return
	}

	data, err := json.Marshal(event)
	if err != nil {
		h.l.Error("hub: marshal server event",
			zap.String("ws_domain", h.name),
			zap.Error(err),
		)
		return
	}
	safeSend(client.ch, data)
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	_, exists := h.clients[userID]
	h.mu.RUnlock()
	return exists
}

func (h *Hub) DisconnectAll() {
	clients := make([]*Connection, 0)

	h.mu.Lock()
	for userID, client := range h.clients {
		delete(h.clients, userID)
		clients = append(clients, client)
	}
	h.mu.Unlock()

	for _, client := range clients {
		client.close()
	}
}

func (c *Connection) close() {
	c.once.Do(func() {
		close(c.ch)
		_ = c.conn.Close()
	})
}

func safeSend(ch chan<- []byte, data []byte) {
	defer func() { recover() }() //nolint:errcheck
	select {
	case ch <- data:
	default:
	}
}
