
package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"chat-app/utils"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Get token from Authorization header
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			http.Error(w, "Authorization token is required", http.StatusUnauthorized)
			return
		}

		// Check Bearer format
		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// Get JWT secret
		secret := os.Getenv("JWT_SECRET")

		if secret == "" {
			http.Error(w, "Server authentication configuration error", http.StatusInternalServerError)
			return
		}

		// Parse and validate JWT
		token, err := jwt.ParseWithClaims(
			tokenString,
			&utils.JWTClaims{},
			func(token *jwt.Token) (interface{}, error) {

				// Ensure token uses HS256
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return []byte(secret), nil
			},
		)

		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Extract JWT claims
		claims, ok := token.Claims.(*utils.JWTClaims)

		if !ok || claims.UserID == "" {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		// Store user ID in request context
		ctx := context.WithValue(r.Context(), "userID", claims.UserID)

		// Continue to next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Get authenticated user ID from request context
func GetUserID(r *http.Request) string {
	userID, ok := r.Context().Value("userID").(string)

	if !ok {
		return ""
	}

	return userID
}

// JSON error response helper
func sendAuthError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": message,
	})
}
