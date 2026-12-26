// Package validator turns struct tags into readable field errors.
package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator checks structs against their `validate` tags.
type Validator struct {
	validate *validator.Validate
}

// New creates a Validator that reports failures using the JSON name of each
// field, so the client sees the same names it sent.
func New() *Validator {
	validate := validator.New(validator.WithRequiredStructEnabled())

	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}

		return name
	})

	return &Validator{validate: validate}
}

// Validate returns one message per field that failed, or nil when the payload
// is valid.
func (v *Validator) Validate(payload any) map[string]string {
	err := v.validate.Struct(payload)
	if err == nil {
		return nil
	}

	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return map[string]string{"_": err.Error()}
	}

	fields := make(map[string]string, len(invalid))
	for _, fieldErr := range invalid {
		fields[fieldErr.Field()] = message(fieldErr)
	}

	return fields
}

func message(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters long", fieldErr.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters long", fieldErr.Param())
	default:
		return fmt.Sprintf("failed the %q rule", fieldErr.Tag())
	}
}
