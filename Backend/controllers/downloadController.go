
package controllers

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"chat-app/database"
	"chat-app/middleware"
	"chat-app/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func DownloadFile(w http.ResponseWriter, r *http.Request) {

	// Only GET requests are allowed.
	if r.Method != http.MethodGet {
		uploadError(w, http.StatusMethodNotAllowed, "Only GET requests are allowed")
		return
	}

	// Get the filename from the URL.
	filename := strings.TrimPrefix(r.URL.Path, "/api/files/")
	filename = filepath.Base(filename)

	if filename == "" || filename == "." {
		uploadError(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	// Get the logged-in user's ID.
	userID := middleware.GetUserID(r)

	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		uploadError(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Find the file message in MongoDB.
	var message models.Message

	err = database.MessagesCollection.FindOne(ctx, bson.M{
		"content":     filename,
		"messageType": "file",
	}).Decode(&message)

	if err != nil {
		uploadError(w, http.StatusNotFound, "File message not found")
		return
	}

	// Check whether the user belongs to the conversation.
	err = database.ConversationsCollection.FindOne(ctx, bson.M{
		"_id":          message.ConversationID,
		"participants": userObjectID,
	}).Err()

	if err != nil {
		uploadError(w, http.StatusForbidden, "You are not allowed to download this file")
		return
	}

	// Get the file path.
	filePath := filepath.Join("uploads", filename)

	// Check whether the file exists.
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		uploadError(w, http.StatusNotFound, "File does not exist on the server")
		return
	} else if err != nil {
		uploadError(w, http.StatusInternalServerError, "Unable to access the file")
		return
	}

	// Send the file as a download.
	downloadName := message.FileName

if downloadName == "" {
    downloadName = filename
}

w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(downloadName)+"\"")
	http.ServeFile(w, r, filePath)
}
