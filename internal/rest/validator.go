package rest

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/market-viewer/api-go/internal/apperr"
)

type requestValidator struct{ v *validator.Validate }

func newRequestValidator() *requestValidator {
	v := validator.New()

	// use the json name instead of the go name
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})

	return &requestValidator{v: v}
}

func (r *requestValidator) Validate(i any) error {
	err := r.v.Struct(i)

	var verrs validator.ValidationErrors

	// if not a validation error but some other errror
	if !errors.As(err, &verrs) {
		return err
	}

	msgs := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		msgs = append(msgs, fieldMessage(fe))
	}

	return apperr.BadRequest(strings.Join(msgs, "; "))

}

// convert the validaton field error to human readable output
func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "requiered":
		return fe.Field() + " is requiered"
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + " characters"
	case "max":
		return fe.Field() + " must be at most " + fe.Param() + " characters"
	case "eqfield":
		return fe.Field() + " must match " + fe.Param()
	default:
		return fe.Field() + " is invalid"
	}
}
