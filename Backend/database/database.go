
package database

import (
	"context"
	"fmt"
	"time"

	"chat-app/config"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	DB                   *mongo.Database
	UsersCollection      *mongo.Collection
	ConversationsCollection *mongo.Collection
	MessagesCollection   *mongo.Collection
	MessageStatusCollection *mongo.Collection
)

func InitDatabase() error {

	if config.MongoClient == nil {
		return fmt.Errorf("MongoDB client is not initialized")
	}

	DB = config.MongoClient.Database("chat_app")

	UsersCollection = DB.Collection("users")
	ConversationsCollection = DB.Collection("conversations")
	MessagesCollection = DB.Collection("messages")
	MessageStatusCollection = DB.Collection("message_status")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := DB.RunCommand(ctx, map[string]interface{}{
		"ping": 1,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create a unique index on the email field.
_, err = UsersCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
    Keys: bson.D{
        {Key: "email", Value: 1},
    },
    Options: options.Index().SetUnique(true),
})

if err != nil {
    return fmt.Errorf("failed to create unique email index: %w", err)
}

	fmt.Println("MongoDB database initialized successfully!")

	return nil
}
