// Package validator v10
package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the third-party validator
type Validator struct {
	validate *validator.Validate
}

// New Validator constructor
func New() *Validator {
	return &Validator{
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// ValidationError struct for validation errors
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validate validates a struct according to its tags and returns translated, readable errors
func (v *Validator) Validate(s interface{}) []ValidationError {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	var errors []ValidationError

	ValidationErrors, ok := err.(validator.ValidationErrors)

	if !ok {
		return nil
	}

	for _, e := range ValidationErrors {
		errors = append(errors, ValidationError{
			Field:   strings.ToLower(e.Field()),
			Message: translateTag(e),
		})
	}

	return errors
}

func translateTag(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "este campo es obligatorio"
	case "email":
		return "debe ser un correo válido"
	case "min":
		return fmt.Sprintf("debe tener mínimo %s carácteres", e.Param())
	case "max":
		return fmt.Sprintf("debe tener máximo %s carácteres", e.Param())
	default:
		return "valor inválido"
	}
}
