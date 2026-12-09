
package services

import (
	"context"
	"fmt"
	"time"

	"chat-app/database"
	"chat-app/models"



	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Find an existing private conversation or create a new one.
func GetOrCreatePrivateConversation(
	ctx context.Context,
	userID string,
	recipientID string,
) (*models.Conversation, error) {

	senderObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid sender ID")
	}

	recipientObjectID, err := bson.ObjectIDFromHex(recipientID)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient ID")
	}

	if senderObjectID == recipientObjectID {
		return nil, fmt.Errorf("cannot create a conversation with yourself")
	}

	participants := []bson.ObjectID{
		senderObjectID,
		recipientObjectID,
	}

	// Check whether conversation already exists.
	var conversation models.Conversation

	err = database.ConversationsCollection.FindOne(
		ctx,
		bson.M{
			"type":         "private",
			"participants": bson.M{"$all": participants, "$size": 2},
		},
	).Decode(&conversation)

	if err == nil {
		return &conversation, nil
	}

	if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to find conversation")
	}

	// Create a new conversation.
	now := time.Now().UTC()

	conversation = models.Conversation{
		ID:           bson.NewObjectID(),
		Type:         "private",
		Participants: participants,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	_, err = database.ConversationsCollection.InsertOne(
		ctx,
		conversation,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create conversation")
	}

	return &conversation, nil
}


// Get conversation and verify that the user is a participant.
func GetConversation(
    ctx context.Context,
    conversationID string,
    userID string,
) (*models.Conversation, error) {

    // Convert IDs into MongoDB ObjectIDs.
    conversationObjectID, err := bson.ObjectIDFromHex(conversationID)
    if err != nil {
        return nil, fmt.Errorf("invalid conversation ID")
    }

    userObjectID, err := bson.ObjectIDFromHex(userID)
    if err != nil {
        return nil, fmt.Errorf("invalid user ID")
    }

    // Find conversation where this user is a participant.
    var conversation models.Conversation

    err = database.ConversationsCollection.FindOne(
        ctx,
        bson.M{
            "_id":          conversationObjectID,
            "participants": userObjectID,
        },
    ).Decode(&conversation)

    if err != nil {
        return nil, fmt.Errorf("conversation not found or access denied")
    }

    return &conversation, nil
}


func SaveMessage(
	ctx context.Context,
	conversationID string,
	senderID string,
	content string,
	messageType string,
	fileName string,
) (*models.Message, error) {

	conversationObjectID, err := bson.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, fmt.Errorf("invalid conversation ID")
	}

	senderObjectID, err := bson.ObjectIDFromHex(senderID)
	if err != nil {
		return nil, fmt.Errorf("invalid sender ID")
	}

	var conversation models.Conversation

	err = database.ConversationsCollection.FindOne(
		ctx,
		bson.M{
			"_id":          conversationObjectID,
			"participants": senderObjectID,
		},
	).Decode(&conversation)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("conversation not found or access denied")
		}
		return nil, fmt.Errorf("failed to verify conversation")
	}

	if content == "" {
		return nil, fmt.Errorf("message content is required")
	}

	if messageType == "" {
		messageType = "text"
	}

	now := time.Now().UTC()

	message := models.Message{
		ID:             bson.NewObjectID(),
		ConversationID: conversationObjectID,
		SenderID:       senderObjectID,
		Content:        content,
FileName:       fileName,
MessageType:    messageType,
		UpdatedAt:      now,
	}

	// Save message
	_, err = database.MessagesCollection.InsertOne(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("failed to save message")
	}

	// Create sent status
	messageStatus := models.MessageStatus{
		ID:        bson.NewObjectID(),
		MessageID: message.ID,
		UserID:    senderObjectID,
		Status:    "sent",
		UpdatedAt: now,
	}

	_, err = database.MessageStatusCollection.InsertOne(
		ctx,
		messageStatus,
	)

	if err != nil {
		return nil, fmt.Errorf("message saved but status creation failed")
	}

	// Update conversation activity
	_, err = database.ConversationsCollection.UpdateOne(
		ctx,
		bson.M{"_id": conversationObjectID},
		bson.M{"$set": bson.M{"updatedAt": now}},
	)

	if err != nil {
		return nil, fmt.Errorf("message saved but conversation update failed")
	}

	return &message, nil
}



func MarkMessageDelivered(
	ctx context.Context,
	messageID string,
	recipientID string,
) error {

	messageObjectID, err := bson.ObjectIDFromHex(messageID)
	if err != nil {
		return fmt.Errorf("invalid message ID")
	}

	recipientObjectID, err := bson.ObjectIDFromHex(recipientID)
	if err != nil {
		return fmt.Errorf("invalid recipient ID")
	}

	// Find the message.
	var message models.Message

	err = database.MessagesCollection.FindOne(
		ctx,
		bson.M{"_id": messageObjectID},
	).Decode(&message)

	if err != nil {
		return fmt.Errorf("message not found")
	}

	// Verify that recipient belongs to this conversation.
	var conversation models.Conversation

	err = database.ConversationsCollection.FindOne(
		ctx,
		bson.M{
			"_id":          message.ConversationID,
			"participants": recipientObjectID,
		},
	).Decode(&conversation)

	if err != nil {
		return fmt.Errorf("recipient is not a conversation participant")
	}

	// Sender cannot mark their own message as delivered.
	if message.SenderID == recipientObjectID {
		return fmt.Errorf("sender cannot acknowledge their own message")
	}

// Check existing message status.
var existingStatus models.MessageStatus

err = database.MessageStatusCollection.FindOne(
    ctx,
    bson.M{
        "messageId": messageObjectID,
        "userId":    recipientObjectID,
    },
).Decode(&existingStatus)

now := time.Now().UTC()

if err == nil {

    // Never downgrade read to delivered.
    if existingStatus.Status == "read" {
        return nil
    }

    // Update existing status.
    _, err = database.MessageStatusCollection.UpdateOne(
        ctx,
        bson.M{"_id": existingStatus.ID},
        bson.M{
            "$set": bson.M{
                "status":    "delivered",
                "updatedAt": now,
            },
        },
    )

} else if err == mongo.ErrNoDocuments {

    // Create delivered status only if no record exists.
    _, err = database.MessageStatusCollection.InsertOne(
        ctx,
        models.MessageStatus{
            ID:        bson.NewObjectID(),
            MessageID: messageObjectID,
            UserID:    recipientObjectID,
            Status:    "delivered",
            UpdatedAt: now,
        },
    )
}

if err != nil {
    return fmt.Errorf("failed to update delivered status")
}

return nil

	if err != nil {
		return fmt.Errorf("failed to update delivered status")
	}

	return nil
}


func GetMessageSenderID(
	ctx context.Context,
	messageID string,
) (string, error) {

	messageObjectID, err := bson.ObjectIDFromHex(messageID)
	if err != nil {
		return "", fmt.Errorf("invalid message ID")
	}

	var message models.Message

	err = database.MessagesCollection.FindOne(
		ctx,
		bson.M{"_id": messageObjectID},
	).Decode(&message)

	if err != nil {
		return "", fmt.Errorf("message not found")
	}

	return message.SenderID.Hex(), nil
}

func MarkMessagesAsRead(
	ctx context.Context,
	conversationID string,
	userID string,
) ([]string, error) {

	conversationObjectID, err := bson.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, fmt.Errorf("invalid conversation ID")
	}

	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	var conversation models.Conversation

	err = database.ConversationsCollection.FindOne(
		ctx,
		bson.M{
			"_id":          conversationObjectID,
			"participants": userObjectID,
		},
	).Decode(&conversation)

	if err != nil {
		return nil, fmt.Errorf("conversation not found or access denied")
	}

	cursor, err := database.MessagesCollection.Find(
		ctx,
		bson.M{
			"conversationId": conversationObjectID,
			"senderId":       bson.M{"$ne": userObjectID},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to find messages")
	}
	defer cursor.Close(ctx)

	senderIDs := make(map[string]bool)

	for cursor.Next(ctx) {
		var message models.Message

		if err := cursor.Decode(&message); err != nil {
			return nil, fmt.Errorf("failed to decode message")
		}

		_, err = database.MessageStatusCollection.UpdateOne(
			ctx,
			bson.M{
				"messageId": message.ID,
				"userId":    userObjectID,
			},
			bson.M{
				"$set": bson.M{
					"status":    "read",
					"updatedAt": time.Now().UTC(),
				},
				"$setOnInsert": bson.M{
					"_id": bson.NewObjectID(),
				},
			},
			options.UpdateOne().SetUpsert(true),
		)

		if err != nil {
			return nil, fmt.Errorf("failed to update read status")
		}

		senderIDs[message.SenderID.Hex()] = true
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("failed to read messages")
	}

	var result []string

	for senderID := range senderIDs {
		result = append(result, senderID)
	}

	return result, nil
}