
package controllers

import (
	"context"
	"net/http"
	"time"

	"chat-app/database"
	"chat-app/middleware"
	"chat-app/models"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func GetMyConversations(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := database.ConversationsCollection.Find(
		ctx,
		bson.M{"participants": objectID},
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to fetch conversations", nil)
		return
	}
	defer cursor.Close(ctx)

	var conversations []models.Conversation

	if err := cursor.All(ctx, &conversations); err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to read conversations", nil)
		return
	}

	if conversations == nil {
		conversations = []models.Conversation{}
	}

	sendResponse(w, http.StatusOK, true, "Conversations fetched successfully", conversations)
}




func GetConversationMessages(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	conversationID := r.URL.Query().Get("conversationId")

	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	conversationObjectID, err := bson.ObjectIDFromHex(conversationID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid conversation ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check whether the user belongs to this conversation
	err = database.ConversationsCollection.FindOne(
		ctx,
		bson.M{
			"_id": conversationObjectID,
			"participants": userObjectID,
		},
	).Err()

	if err != nil {
		sendResponse(w, http.StatusNotFound, false, "Conversation not found or access denied", nil)
		return
	}

	// Fetch conversation messages
	cursor, err := database.MessagesCollection.Find(
		ctx,
		bson.M{"conversationId": conversationObjectID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}),
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to fetch messages", nil)
		return
	}
	defer cursor.Close(ctx)

	var messages []models.Message

	if err := cursor.All(ctx, &messages); err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to read messages", nil)
		return
	}

	if messages == nil {
		messages = []models.Message{}
	}

	sendResponse(w, http.StatusOK, true, "Messages fetched successfully", messages)
}




