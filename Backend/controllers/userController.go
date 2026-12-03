
package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"chat-app/models"
	"chat-app/database"
	"chat-app/middleware"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	var input struct {
		Name           *string `json:"name"`
		ProfilePicture *string `json:"profilePicture"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	updates := bson.M{}

	if input.Name != nil {
		updates["name"] = *input.Name
	}

	if input.ProfilePicture != nil {
		updates["profilePicture"] = *input.ProfilePicture
	}

	if len(updates) == 0 {
		sendResponse(w, http.StatusBadRequest, false, "No fields provided to update", nil)
		return
	}

	updates["updatedAt"] = time.Now().UTC()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := database.UsersCollection.UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": updates},
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to update user", nil)
		return
	}

	if result.MatchedCount == 0 {
		sendResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	sendResponse(w, http.StatusOK, true, "User updated successfully", updates)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := database.UsersCollection.DeleteOne(
		ctx,
		bson.M{"_id": objectID},
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to delete user", nil)
		return
	}

	if result.DeletedCount == 0 {
		sendResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	sendResponse(w, http.StatusOK, true, "Account deleted successfully. Chat history is preserved.", nil)
}



func ReplaceUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	var input struct {
		Name           string `json:"name"`
		ProfilePicture string `json:"profilePicture"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	if input.Name == "" {
		sendResponse(w, http.StatusBadRequest, false, "Name is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	updates := bson.M{
		"name":           input.Name,
		"profilePicture": input.ProfilePicture,
		"updatedAt":      time.Now().UTC(),
	}

	result, err := database.UsersCollection.UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": updates},
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to replace user profile", nil)
		return
	}

	if result.MatchedCount == 0 {
		sendResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	sendResponse(w, http.StatusOK, true, "User profile replaced successfully", updates)
}



func GetUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid user ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User

	err = database.UsersCollection.FindOne(
		ctx,
		bson.M{"_id": objectID},
	).Decode(&user)

	if err != nil {
		sendResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	sendResponse(w, http.StatusOK, true, "User fetched successfully", user)
}



func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	currentUserID := middleware.GetUserID(r)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := database.UsersCollection.Find(
		ctx,
		bson.M{"_id": bson.M{"$ne": mustObjectID(currentUserID)}},
	)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to fetch users", nil)
		return
	}
	defer cursor.Close(ctx)

	var users []models.User

	if err := cursor.All(ctx, &users); err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to read users", nil)
		return
	}

	if users == nil {
		users = []models.User{}
	}

	sendResponse(w, http.StatusOK, true, "Users fetched successfully", users)
}

func mustObjectID(id string) bson.ObjectID {
	objectID, _ := bson.ObjectIDFromHex(id)
	return objectID
}
