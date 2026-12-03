
package services

import (
	"context"
	"fmt"
	"time"

	"chat-app/database"
	"chat-app/models"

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
func SaveMessage(
	ctx context.Context,
	conversationID string,
	senderID string,
	content string,
	messageType string,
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
		MessageType:    messageType,
		CreatedAt:      now,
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
