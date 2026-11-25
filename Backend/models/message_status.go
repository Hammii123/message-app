
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MessageStatus struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	MessageID bson.ObjectID `bson:"messageId" json:"messageId"`
	UserID    bson.ObjectID `bson:"userId" json:"userId"`
	Status    string        `bson:"status" json:"status"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}
