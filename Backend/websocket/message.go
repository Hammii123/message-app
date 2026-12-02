
package websocket

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ChatMessage struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ConversationID bson.ObjectID `bson:"conversationId" json:"conversationId"`
	SenderID       string        `bson:"senderId" json:"senderId"`
	ReceiverID     string        `bson:"receiverId,omitempty" json:"receiverId,omitempty"`
	Content        string        `bson:"content" json:"content"`
	MessageType    string        `bson:"messageType" json:"messageType"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
}
