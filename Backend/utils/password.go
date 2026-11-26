
package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword generates a secure password hash.
func HashPassword(password string) (string, error) {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// CheckPassword verifies the entered password.
func CheckPassword(password string, hashedPassword string) error {

	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)

	return err
}
