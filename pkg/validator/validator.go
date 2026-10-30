package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// ValidateStruct validates the given struct based on 'validate' tags.
// It returns a formatted string of errors if validation fails.
func ValidateStruct(s interface{}) error {
	err := validate.Struct(s)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			return err
		}

		var errMsgs []string
		for _, err := range err.(validator.ValidationErrors) {
			// Customize error messages based on the failed tag
			switch err.Tag() {
			case "required":
				errMsgs = append(errMsgs, fmt.Sprintf("%s is required", err.Field()))
			case "email":
				errMsgs = append(errMsgs, fmt.Sprintf("%s must be a valid email address", err.Field()))
			case "min":
				errMsgs = append(errMsgs, fmt.Sprintf("%s must be at least %s characters", err.Field(), err.Param()))
			case "max":
				errMsgs = append(errMsgs, fmt.Sprintf("%s must be at most %s characters", err.Field(), err.Param()))
			default:
				errMsgs = append(errMsgs, fmt.Sprintf("%s failed validation on '%s'", err.Field(), err.Tag()))
			}
		}
		return fmt.Errorf(strings.Join(errMsgs, ", "))
	}
	return nil
}
