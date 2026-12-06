package validation

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type ValidationError struct {
    Message string
}

func (e ValidationError) Error() string {
    return e.Message
}


func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return ValidationError{"email is Required"}
	}

	if len(email) > 254 {
		return ValidationError{"email cannot exceed 254 character"}
	}

	address, err := mail.ParseAddress(email)

	if err != nil || address.Address != email {
		return ValidationError{"Invalid email format"}
	}

	return nil
}

func ValidateLength(field, value string, min, max int) error {
	length := utf8.RuneCountInString(strings.TrimSpace(value))

	if length < min {
		return ValidationError{fmt.Errorf("%s must contain at least %d characters", field, min).Error()}
	}

	if length > max {
		return ValidationError{fmt.Errorf("%s cannot exceed %d characters", field, max).Error()}
	}

	return nil
}

func ValidateTimestamp(remainder *time.Time) error{
	if remainder == nil {
		return nil
	}

	if remainder.IsZero() {
		return ValidationError{Message: "Invalid TimeStamp"}
	}

	if remainder.Before(time.Now()) {
		return ValidationError{Message: "Timestamp should be in Future"}
	}
	return nil
}
