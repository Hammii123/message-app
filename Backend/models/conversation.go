
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Conversation struct {
	ID           bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Type         string           `bson:"type" json:"type"`
	Name         string           `bson:"name,omitempty" json:"name,omitempty"`
	Participants []bson.ObjectID  `bson:"participants" json:"participants"`
	CreatedAt    time.Time        `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time        `bson:"updatedAt" json:"updatedAt"`
}
