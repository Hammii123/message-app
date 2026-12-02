
package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"chat-app/database"
	"chat-app/middleware"
	"chat-app/models"
	"chat-app/services"
	"chat-app/utils"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Register Controller
func Register(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil)
		return
	}

	var request RegisterRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	user, err := services.RegisterUser(
		ctx,
		request.Name,
		request.Email,
		request.Password,
	)

	if err != nil {
		message := err.Error()
		statusCode := http.StatusBadRequest

		if strings.Contains(message, "already registered") {
			statusCode = http.StatusConflict
		}

		sendResponse(w, statusCode, false, message, nil)
		return
	}

	sendResponse(w, http.StatusCreated, true, "User registered successfully", user)
}

// Login Controller
func Login(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil)
		return
	}

	var request LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		sendResponse(w, http.StatusBadRequest, false, "Invalid JSON request", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	user, err := services.LoginUser(
		ctx,
		request.Email,
		request.Password,
	)

	if err != nil {
		statusCode := http.StatusBadRequest

		if strings.Contains(err.Error(), "invalid email or password") {
			statusCode = http.StatusUnauthorized
		}

		sendResponse(w, statusCode, false, err.Error(), nil)
		return
	}

	token, err := utils.GenerateJWT(user.ID.Hex(), user.Email)

	if err != nil {
		sendResponse(w, http.StatusInternalServerError, false, "Failed to generate authentication token", nil)
		return
	}

	data := map[string]interface{}{
		"token": token,
		"user":  user,
	}

	sendResponse(w, http.StatusOK, true, "Login successful", data)
}

// Get Current Authenticated User
func Me(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		sendResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil)
		return
	}

	// Get user ID from JWT middleware context
	userID := middleware.GetUserID(r)

	if userID == "" {
		sendResponse(w, http.StatusUnauthorized, false, "Authentication required", nil)
		return
	}

	// Convert string ID into MongoDB ObjectID
	objectID, err := bson.ObjectIDFromHex(userID)

	if err != nil {
		sendResponse(w, http.StatusUnauthorized, false, "Invalid user ID", nil)
		return
	}

	// Find user in MongoDB
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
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

	sendResponse(w, http.StatusOK, true, "User retrieved successfully", user)
}

// JSON Response Helper
func sendResponse(
	w http.ResponseWriter,
	statusCode int,
	success bool,
	message string,
	data interface{},
) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Success: success,
		Message: message,
		Data:    data,
	}

	_ = json.NewEncoder(w).Encode(response)
}
