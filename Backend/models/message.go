
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Message struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ConversationID bson.ObjectID `bson:"conversationId" json:"conversationId"`
	SenderID       bson.ObjectID `bson:"senderId" json:"senderId"`
	Content        string        `bson:"content" json:"content"`
	FileName       string        `bson:"fileName,omitempty" json:"fileName,omitempty"`
	MessageType    string        `bson:"messageType" json:"messageType"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt" json:"updatedAt"`
}
