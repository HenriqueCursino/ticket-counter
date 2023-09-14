package validator

import (
	"fmt"
	"reflect"
	"sync"
	"ticket-counter/app/handlers/xerrors"

	validator "github.com/go-playground/validator/v10"
)

var v *validator.Validate

func init() {
	var once sync.Once
	once.Do(func() {
		v = validator.New()
	})
}

func Validate(value any) error {

	err := v.Struct(value)
	if err == nil {
		return nil
	}

	code := fmt.Sprintf("Invalid%s", getTypeName(value))

	validationError := xerrors.New(xerrors.Code(code), xerrors.Validation, xerrors.Reason("found invalid fields in struct"))

	validatorValidationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		validationError.Reason = err.Error()
		return validationError
	}

	for _, err := range validatorValidationErrors {
		validationError = validationError.Append(err)
	}

	return validationError
}

func getTypeName(v any) string {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		return t.Elem().Name()
	}

	return t.Name()
}
