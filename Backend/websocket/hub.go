
package websocket

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	Clients    map[string]*Client
	Register   chan *Client
	Unregister chan *Client
	Mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mu.Lock()
			h.Clients[client.UserID] = client
			h.Mu.Unlock()

		case client := <-h.Unregister:
			h.Mu.Lock()

			if existing, exists := h.Clients[client.UserID]; exists && existing == client {
				delete(h.Clients, client.UserID)
				close(client.Send)
			}

			h.Mu.Unlock()
		}
	}
}

func (h *Hub) SendToUser(userID string, message []byte) bool {
	h.Mu.RLock()
	defer h.Mu.RUnlock()

	client, exists := h.Clients[userID]
	if !exists {
		return false
	}

	select {
	case client.Send <- message:
		return true
	default:
		return false
	}
}
