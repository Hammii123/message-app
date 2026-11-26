package services

import "testing"

func TestValidateName(t *testing.T) {

    testCases := []struct {
        name  string
        input string
        wantError bool
    }{
        {"Simple name", "Hammad", false},
        {"Full name", "Hammad Ur Rehman", false},
        {"Empty name", "", true},
        {"Name with numbers", "Hammad123", true},
        {"Name with special character", "Hammad@", true},
    }

    for _, test := range testCases {
        t.Run(test.name, func(t *testing.T) {

            err := ValidateName(test.input)

            if test.wantError && err == nil {
                t.Errorf("Expected error but got nil")
            }

            if !test.wantError && err != nil {
                t.Errorf("Unexpected error: %v", err)
            }
        })
    }
}

func TestValidateEmail(t *testing.T) {

    testCases := []struct {
        name      string
        input     string
        wantError bool
    }{
        {"Gmail", "hamza@gmail.com", false},
        {"Business email", "user@company.com", false},
        {"Email with numbers", "user123@example.com", false},
        {"Empty email", "", true},
        {"Missing @", "userexample.com", true},
        {"Missing domain", "user@", true},
        {"Multiple @", "user@@gmail.com", true},
        {"Missing username", "@gmail.com", true},
    }

    for _, test := range testCases {
        t.Run(test.name, func(t *testing.T) {

            err := ValidateEmail(test.input)

            if test.wantError && err == nil {
                t.Errorf("Expected error but got nil")
            }

            if !test.wantError && err != nil {
                t.Errorf("Unexpected error: %v", err)
            }
        })
    }
}

func TestValidatePassword(t *testing.T) {

    testCases := []struct {
        name      string
        input     string
        wantError bool
    }{
        {"Valid password", "Hamza@123", false},
        {"Too short", "Ha@123", true},
        {"Missing uppercase", "hamza@123", true},
        {"Missing lowercase", "HAMZA@123", true},
        {"Missing number", "Hamza@abc", true},
        {"Missing special character", "Hamza123", true},
        {"Empty password", "", true},
    }

    for _, test := range testCases {
        t.Run(test.name, func(t *testing.T) {

            err := ValidatePassword(test.input)

            if test.wantError && err == nil {
                t.Errorf("Expected error but got nil")
            }

            if !test.wantError && err != nil {
                t.Errorf("Unexpected error: %v", err)
            }
        })
    }
}