package validation

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

type Validator interface {
	Validate(s any) error
}

type Validation struct {
	v *validator.Validate
}

func NewValidator(tags ...TagOption) (*Validation, error) {
	const op = "NewValidator"
	v := &Validation{v: validator.New()}

	for _, tag := range tags {
		if err := tag(v); err != nil {
			return nil, fmt.Errorf("%s: failed to apply options for Validator: %w", op, err)
		}
	}

	return v, nil
}

func (v *Validation) Validate(s any) error {
	if err := v.v.Struct(s); err != nil {
		var validationErr *validator.InvalidValidationError
		if errors.As(err, &validationErr) {
			return fmt.Errorf("validator failed: %w", validationErr)
		}

		var errs validator.ValidationErrors
		if errors.As(err, &errs) {
			return fmt.Errorf("validation failed: %w", errs)
		}
	}

	return nil
}
