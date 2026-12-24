package validators

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

func FormatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)
	if validationError, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationError {
			fields := strings.ToLower(fieldErr.Field())

			switch fieldErr.Tag() {
			case "required":
				errors[fields] = fieldErr.Field() + " is required"
			case "min":
				errors[fields] = fieldErr.Field() + " must be at least " + fieldErr.Param() + " characters"
			case "max":
				errors[fields] = fieldErr.Field() + " must be at most " + fieldErr.Param() + " characters"
			case "email":
				errors[fields] = fieldErr.Field() + " must be a valid email address"
			case "url":
				errors[fields] = fieldErr.Field() + " must be a valid URL"
			case "gt":
				errors[fields] = fieldErr.Field() + " must be greater than " + fieldErr.Param()
			case "gte":
				errors[fields] = fieldErr.Field() + " must be greater than or equal to " + fieldErr.Param()
			case "lt":
				errors[fields] = fieldErr.Field() + " must be less than " + fieldErr.Param()
			case "lte":
				errors[fields] = fieldErr.Field() + " must be less than or equal to " + fieldErr.Param()
			default:
				errors[fields] = fieldErr.Field() + " is invalid"
			}
		}
	}
	return errors
}
