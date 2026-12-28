package validation

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"simple-project/internal/validators"
)

// Error contains a validation failure suitable for an API response.
type Error struct {
	Message string
	Details any
}

// BindJSON validates JSON field types and binding rules, then binds the result
// into target. It returns a response-ready validation error when validation
// fails.
func Validate(context *gin.Context, request any) *Error {
	body, err := io.ReadAll(context.Request.Body)
	if err != nil {
		return &Error{Message: "Invalid request body", Details: gin.H{"body": err.Error()}}
	}

	typeErrors, err := validateTypes(body, request)
	if err != nil {
		return &Error{Message: "Invalid request body", Details: gin.H{"body": "Invalid JSON format"}}
	}
	if len(typeErrors) > 0 {
		return &Error{Message: "Invalid request body", Details: typeErrors}
	}

	context.Request.Body = io.NopCloser(bytes.NewReader(body))
	if err := context.ShouldBindJSON(request); err != nil {
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			return &Error{
				Message: "Validation Error",
				Details: validators.FormatValidationErrors(validationErrors),
			}
		}
		return &Error{Message: "Validation failed", Details: err.Error()}
	}

	return nil
}

func validateTypes(body []byte, model any) (map[string]string, error) {
	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(body, &rawFields); err != nil {
		return nil, err
	}

	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}
	if modelType.Kind() != reflect.Struct {
		return nil, fmt.Errorf("validation model must be a struct")
	}

	typeErrors := make(map[string]string)
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		jsonName := strings.Split(field.Tag.Get("json"), ",")[0]
		if jsonName == "" || jsonName == "-" {
			continue
		}

		raw, ok := rawFields[jsonName]
		if !ok {
			continue
		}

		var typeErr *json.UnmarshalTypeError
		if err := json.Unmarshal(raw, reflect.New(field.Type).Interface()); err != nil {
			if !errors.As(err, &typeErr) {
				return nil, err
			}
			typeErrors[jsonName] = fmt.Sprintf(
				"Expected %s but received %s",
				typeErr.Type,
				typeErr.Value,
			)
		}
	}

	return typeErrors, nil
}
