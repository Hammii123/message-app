package utils

import (
	"fmt"

	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`

	jwt.RegisteredClaims
}

func GenerateJWT(userID string, email string) (string, error) {

	// GET JWT secret from environment
	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return "", fmt.Errorf("JWT_SECRET is not set")
	}

	// Create token claims
	claims := JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	//Create JWT token
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	//Sign token using Secret
	tokenString, err := token.SignedString([]byte(secret))

	if err != nil {
		return "", fmt.Errorf("failed to generate JWT token")
	}
	return tokenString, nil
}
