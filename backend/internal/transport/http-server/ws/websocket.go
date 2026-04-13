package ws

import (
	"golang.org/x/net/websocket"
	"sync"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*websocket.Conn
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*websocket.Conn),
	}
}

// Add User when they open the app
func (h *Hub) Connect(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[userID] = conn
}

// Remove User when they close the app
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, userID)
}

func (h *Hub) GetClient(userID string) (*websocket.Conn, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	conn, exists := h.clients[userID]
	return conn, exists
}

func (h *Hub) SendMessage(userID string, message []byte) error {
	conn, exists := h.GetClient(userID)
	if !exists {
		return nil
	}
	return websocket.Message.Send(conn, message)
}
