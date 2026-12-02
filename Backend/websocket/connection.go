
package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"chat-app/services"

	gorilla "github.com/gorilla/websocket"
)

var upgrader = gorilla.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type IncomingMessage struct {
	ReceiverID string `json:"receiverId"`
	Content    string `json:"content"`
}

func ServeWs(hub *Hub, userID string, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	hub.Register <- client

	go client.WritePump()
	go client.ReadPump(hub)
}

func (client *Client) ReadPump(hub *Hub) {
	defer func() {
		hub.Unregister <- client
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))

	client.Conn.SetPongHandler(func(string) error {
		return client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}

		var incoming IncomingMessage

		if err := json.Unmarshal(data, &incoming); err != nil {
			continue
		}

		if incoming.ReceiverID == "" || incoming.Content == "" {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		// Find or create private conversation.
		conversation, err := services.GetOrCreatePrivateConversation(
			ctx,
			client.UserID,
			incoming.ReceiverID,
		)

		if err != nil {
			cancel()
			log.Println("Conversation error:", err)
			continue
		}

		// Save message in MongoDB.
		message, err := services.SaveMessage(
			ctx,
			conversation.ID.Hex(),
			client.UserID,
			incoming.Content,
			"text",
		)

		cancel()

		if err != nil {
			log.Println("Message error:", err)
			continue
		}

		// Convert saved message into JSON.
		response, err := json.Marshal(message)
		if err != nil {
			log.Println("Message encoding error:", err)
			continue
		}

		// Deliver only to sender and intended recipient.
		hub.SendToUser(client.UserID, response)
		hub.SendToUser(incoming.ReceiverID, response)
	}
}

func (client *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				_ = client.Conn.WriteMessage(gorilla.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteMessage(gorilla.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if err := client.Conn.WriteMessage(gorilla.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
