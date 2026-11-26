package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"chat-app/services"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Register(w http.ResponseWriter, r *http.Request) {

	// Allow only POST requests
	if r.Method != http.MethodPost {
		sendResponse(w, http.StatusMethodNotAllowed, false,
			"Method not allowed", nil)
		return
	}

	// Decode JSON request
	var request RegisterRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&request)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, false,
			"Invalid JSON request", nil)
		return
	}

	// Register user with a timeout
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

	// Return successful response
	sendResponse(w, http.StatusCreated, true,
		"User registered successfully", user)
}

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
