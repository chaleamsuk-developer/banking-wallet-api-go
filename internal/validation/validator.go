package validation

import "github.com/go-playground/validator/v10"

var validate = validator.New()

func Struct(value any) error {
	// Validate DTO tags before business logic reaches the service layer.
	return validate.Struct(value)
}
