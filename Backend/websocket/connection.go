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
	Type           string `json:"type"`
	ReceiverID     string `json:"receiverId"`
	Content        string `json:"content"`
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId"`
	MessageType    string `json:"messageType"` // text or file
	FileName string `json:"fileName"`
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

		// Handle typing indicator
		if incoming.Type == "typing" {

			// Check that the user belongs to this conversation
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

			conversation, err := services.GetConversation(ctx, incoming.ConversationID, client.UserID)
			cancel()

			if err != nil {
				log.Println("Conversation not found:", err)
				continue
			}

			// Send typing notification to the other participant(s)
			typingMessage, err := json.Marshal(map[string]string{
				"type":           "typing",
				"userId":         client.UserID,
				"conversationId": incoming.ConversationID,
			})

			if err != nil {
				log.Println("Typing message error:", err)
				continue
			}

			for _, participantID := range conversation.Participants {
				if participantID.Hex() != client.UserID {
					hub.SendToUser(participantID.Hex(), typingMessage)
				}
			}

			continue
		}

		// Handle typing indicator
		if incoming.Type == "typing" {

			// Check conversation and user access
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

			conversation, err := services.GetConversation(
				ctx,
				incoming.ConversationID,
				client.UserID,
			)

			cancel()

			if err != nil {
				log.Println("Typing error:", err)
				continue
			}

			// Prepare typing notification
			typingMessage, _ := json.Marshal(map[string]string{
				"type":           "typing",
				"userId":         client.UserID,
				"conversationId": incoming.ConversationID,
			})

			// Notify other participants, not the sender
			for _, participantID := range conversation.Participants {
				if participantID.Hex() != client.UserID {
					hub.SendToUser(participantID.Hex(), typingMessage)
				}
			}

			continue
		}

		if incoming.Type == "messages_read" {

			ctx, cancel := context.WithTimeout(
				context.Background(),
				10*time.Second,
			)

			senderIDs, err := services.MarkMessagesAsRead(
				ctx,
				incoming.ConversationID,
				client.UserID,
			)

			cancel()

			if err != nil {
				log.Println("Read receipt error:", err)
				continue
			}

			log.Println("Messages marked as read")
			log.Println("Conversation ID:", incoming.ConversationID)
			log.Println("Reader ID:", client.UserID)

			// Send confirmation to the user who read the messages.
			confirmation, err := json.Marshal(map[string]string{
				"type":           "messages_read",
				"conversationId": incoming.ConversationID,
				"status":         "read",
			})

			if err != nil {
				log.Println("Read confirmation encoding error:", err)
				continue
			}
			// Send confirmation to the user who read the messages.
			hub.SendToUser(client.UserID, confirmation)

			// Notify original senders.
			for _, senderID := range senderIDs {
				hub.SendToUser(senderID, confirmation)
			}

			continue
		}

		if incoming.Type == "message_delivered" {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

			err := services.MarkMessageDelivered(
				ctx,
				incoming.MessageID,
				client.UserID,
			)

			if err != nil {
				log.Println("Delivery acknowledgement error:", err)
				cancel()
				continue
			}

			senderID, err := services.GetMessageSenderID(
				ctx,
				incoming.MessageID,
			)

			cancel()

			if err != nil {
				log.Println("Sender lookup error:", err)
				continue
			}

			log.Println("Delivery acknowledgement received")
			log.Println("Message ID:", incoming.MessageID)
			log.Println("Recipient ID:", client.UserID)

			notification, err := json.Marshal(map[string]string{
				"type":      "message_delivered",
				"messageId": incoming.MessageID,
				"status":    "delivered",
			})

			if err != nil {
				log.Println("Notification encoding error:", err)
			} else {

				// Send notification to original sender (User 1)
				senderSent := hub.SendToUser(senderID, notification)

				// Send confirmation to recipient (User 2)
				recipientSent := hub.SendToUser(client.UserID, notification)

				log.Println("Notification sent to sender:", senderSent)
				log.Println("Confirmation sent to recipient:", recipientSent)
			}

			continue
		}

		if incoming.ReceiverID == "" || incoming.Content == "" {
			continue
		}

		// Default to text messages.
		messageType := incoming.MessageType

		if messageType == "" {
			messageType = "text"
		}

		// Allow only text and file messages.
		if messageType != "text" && messageType != "file" {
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
    messageType,
    incoming.FileName,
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
