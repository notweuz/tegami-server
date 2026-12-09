package validator

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/notweuz/tegami-server/internal/errs"

	"github.com/go-playground/validator/v10"
)

var (
	ErrValidationFailed = errs.New(errs.BadRequest, "VALIDATION_FAILED", "Input validation failed", nil)
)

func FromBindError(err error) *errs.AppError {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		violation := make([]errs.FieldError, len(ve))
		for i, fe := range ve {
			violation[i] = errs.FieldError{
				Field:   fieldPath(fe),
				Message: fieldMessage(fe),
			}
		}
		return ErrValidationFailed.WithErr(err).WithFields(violation...)
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return ErrValidationFailed.
			WithErr(err).
			WithFields([]errs.FieldError{{Field: typeErr.Field, Message: typeErr.Type.String()}}...)
	}

	return ErrValidationFailed.WithErr(err)
}

func fieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if _, rest, ok := strings.Cut(ns, "."); ok {
		return rest
	}
	return fe.Field()
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Field is required"
	case "min":
		return "Minimum allowed value: " + fe.Param()
	case "max":
		return "Maximum allowed value: " + fe.Param()
	case "email":
		return "Invalid email address"
	case "alphanum":
		return "Only alphanumeric characters are allowed"
	case "oneof":
		return "Allowed values: " + fe.Param()
	default:
		return "Invalid field value"
	}
}
