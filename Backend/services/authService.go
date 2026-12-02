package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"chat-app/database"
	"chat-app/models"
	"chat-app/utils"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Name validation
var nameRegex = regexp.MustCompile(`^[A-Za-z]+(?: [A-Za-z]+)*$`)

func ValidateName(name string) error {
	name = strings.TrimSpace(name)

	if name == "" {
		return fmt.Errorf("name is required")
	}

	if !nameRegex.MatchString(name) {
		return fmt.Errorf("name must contain letters only, with spaces allowed between names")
	}

	return nil
}

// Email validation
var emailRegex = regexp.MustCompile(
	`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`,
)

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return fmt.Errorf("email is required")
	}

	if !emailRegex.MatchString(email) {
		return fmt.Errorf("please enter a valid email address")
	}

	return nil
}

// Password validation
var (
	uppercaseRegex = regexp.MustCompile(`[A-Z]`)
	lowercaseRegex = regexp.MustCompile(`[a-z]`)
	numberRegex    = regexp.MustCompile(`[0-9]`)
	specialRegex   = regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>_\-+=\[\]\\/~;']`)
)

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	if !uppercaseRegex.MatchString(password) {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}

	if !lowercaseRegex.MatchString(password) {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}

	if !numberRegex.MatchString(password) {
		return fmt.Errorf("password must contain at least one number")
	}

	if !specialRegex.MatchString(password) {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// User registration
func RegisterUser(ctx context.Context, name, email, password string) (*models.User, error) {

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if err := ValidateName(name); err != nil {
		return nil, err
	}

	if err := ValidateEmail(email); err != nil {
		return nil, err
	}

	if err := ValidatePassword(password); err != nil {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to secure password")
	}

	now := time.Now().UTC()

	user := models.User{
		ID:             bson.NewObjectID(),
		Name:           name,
		Email:          email,
		Password:       hashedPassword,
		ProfilePicture: "",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	_, err = database.UsersCollection.InsertOne(ctx, user)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, fmt.Errorf("this email is already registered")
		}

		return nil, fmt.Errorf("failed to register user")
	}

	return &user, nil
}

// User login
func LoginUser(ctx context.Context, email, password string) (*models.User, error) {

	// Normalize email
	email = strings.ToLower(strings.TrimSpace(email))

	// Validate email
	if err := ValidateEmail(email); err != nil {
		return nil, err
	}

	// Find user in MongoDB
	var user models.User

	err := database.UsersCollection.FindOne(
		ctx,
		bson.M{"email": email},
	).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("invalid email or password")
		}

		return nil, fmt.Errorf("failed to find user")
	}

	// Verify password
	err = utils.CheckPassword(password, user.Password)

	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Login successful
	return &user, nil
}
